package look

import (
	"fmt"
	"maps"
	"math"
)

// Puppet is someone cut into parts, with each part pinned to a bone. Everything's measured
// in the drawing they were cut from, where their feet are at Feet.
type Puppet struct {
	ID    string           `json:"-"`
	Faces string           `json:"faces"` // "right", or left if it doesn't say
	Like  string           `json:"like"`  // "you" to move like you do, or like everyone else
	Lean  float64          `json:"lean"`  // how far their body follows a pose, or all the way if it doesn't say
	Scale float64          `json:"scale"` // how many dots of a picture are one step in the drawing
	Bones map[string]Bone  `json:"bones"`
	Parts []Part           `json:"parts"` // from the back
	Poses map[string]Turns `json:"poses"` // of their own, instead of everyone's

	Moves Moves `json:"-"`
}

// Feet is where everyone stands in their drawing, and Tall is how high they usually are.
var Feet = Point{150, 350}

// Tall is about how high someone your size is, in their drawing.
const Tall = 350.0

// Point is a place in a drawing, or how far something moves.
type Point [2]float64

// Bone is something that turns.
type Bone struct {
	On     string `json:"on"`     // the bone it hangs from
	At     Point  `json:"at"`     // where it turns
	Closed *Point `json:"closed"` // position on the alternate drawing when the hand closes
}

// Pin locates a joint on the active cutout, so both the drawing and anything
// attached to it use the same pivot when the hand changes shape.
func (b Bone) Pin(turns Turns) Point {
	if !turns.Open && b.Closed != nil {
		return *b.Closed
	}
	return b.At
}

// Part is one picture, and where its top left corner goes.
type Part struct {
	Bone string  `json:"bone"`
	File string  `json:"file"`
	X    float64 `json:"x"`
	Y    float64 `json:"y"`
	Hand string  `json:"hand"` // "open" or "closed" for alternate drawings of the casting hand
}

// Visible selects exactly one hand drawing. Parts without alternatives are always present.
func (p Part) Visible(pose Turns) bool {
	return p.Hand == "" || (p.Hand == "open") == pose.Open
}

// Moves is how a kind of person moves.
type Moves struct {
	Poses map[string]Turns `json:"poses"`
	Clips map[string]Clip  `json:"clips"`
}

// Turns is a pose: how far each bone has turned from how it was drawn, in degrees, and how
// far the whole of them has moved. Anything left out is as it was drawn.
type Turns struct {
	Hips Point
	By   map[string]float64
	Open bool // fingers spread, if the puppet has a second drawing
}

// High is how far up someone reaches in their drawing, with anything they're holding.
func (p *Puppet) High() float64 {
	high := Tall
	for _, part := range p.Parts {
		high = max(high, Feet[1]-part.Y)
	}
	return high
}

// Head is how far up the top of their head is in their drawing, whatever they're holding.
func (p *Puppet) Head() float64 {
	top := 0.0
	for _, part := range p.Parts {
		if part.Bone == "head" || part.Bone == "chest" {
			top = max(top, Feet[1]-part.Y)
		}
	}
	return top
}

// Puppet reads someone. It fails if there's nobody drawn with that name.
func (l *Look) Puppet(id string) (*Puppet, error) {
	p := &Puppet{ID: id, Moves: l.Foe}
	if err := l.read("people/"+id+"/puppet.json", p); err != nil {
		return nil, err
	}
	if p.Like == "you" {
		p.Moves = l.You
	}
	if own := l.poses[id]; len(p.Poses)+len(own) > 0 {
		poses := maps.Clone(p.Moves.Poses)
		if poses == nil {
			poses = map[string]Turns{}
		}
		maps.Copy(poses, p.Poses)
		maps.Copy(poses, own)
		p.Moves.Poses = poses
	}
	if p.Lean == 0 {
		p.Lean = 1
	}
	return p, p.check()
}

// group is everyone who moves like them.
func (p *Puppet) group() string {
	if p.Like == "you" {
		return "you"
	}
	return "foe"
}

func (p *Puppet) check() error {
	if p.Scale <= 0 || math.IsNaN(p.Scale) || math.IsInf(p.Scale, 0) {
		return fmt.Errorf("%s: scale must be finite and positive", p.ID)
	}
	if err := p.checkBones(); err != nil {
		return err
	}
	return p.checkParts()
}

// Check the alternate cutouts as well, even when the starting pose hides them.
func (p *Puppet) checkParts() error {
	for _, part := range p.Parts {
		if part.Hand != "" && part.Hand != "open" && part.Hand != "closed" {
			return fmt.Errorf("%s: %s needs an open or closed hand", p.ID, part.File)
		}
		if _, ok := p.Bones[part.Bone]; !ok {
			return fmt.Errorf("%s: %s is pinned to %s, which it hasn't got", p.ID, part.File, part.Bone)
		}
	}
	return nil
}

// StandInto follows parents recursively every frame. Validate each
// parent chain once, before an invalid rig can reach the renderer.
func (p *Puppet) checkBones() error {
	done := map[string]bool{}
	for name := range p.Bones {
		if name == "" {
			return fmt.Errorf("%s: an empty bone name is reserved for the root", p.ID)
		}
		if err := p.checkParents(name, done); err != nil {
			return err
		}
	}
	return nil
}

// A visited but incomplete parent is a cycle in this chain.
func (p *Puppet) checkParents(start string, done map[string]bool) error {
	var chain []string
	for bone := start; bone != "" && !done[bone]; {
		parent, ok := p.Bones[bone]
		if !ok {
			return fmt.Errorf("%s: %s has missing parent %s", p.ID, start, bone)
		}
		if _, seen := done[bone]; seen {
			return fmt.Errorf("%s: bone cycle through %s", p.ID, bone)
		}
		done[bone] = false
		chain = append(chain, bone)
		bone = parent.On
	}
	for _, bone := range chain {
		done[bone] = true
	}
	return nil
}

// Pose is one of their poses, by name.
func (p *Puppet) Pose(name string) Turns { return p.Moves.Poses[name] }

// Between is part of the way from one pose to another.
func Between(a, b Turns, t float64) Turns {
	mix := func(x, y float64) float64 { return x + (y-x)*t }
	turns := Turns{Hips: Point{mix(a.Hips[0], b.Hips[0]), mix(a.Hips[1], b.Hips[1])}, By: map[string]float64{}}
	// Swap at the fastest part of the gesture so there are never two translucent hands.
	turns.Open = a.Open
	if t >= .5 {
		turns.Open = b.Open
	}
	for bone := range maps.Keys(a.By) {
		turns.By[bone] = mix(a.By[bone], b.By[bone])
	}
	for bone := range maps.Keys(b.By) {
		turns.By[bone] = mix(a.By[bone], b.By[bone])
	}
	return turns
}

// Stand is where every bone ends up in a pose.
func (p *Puppet) Stand(turns Turns) map[string]Place {
	at := make(map[string]Place, len(p.Bones))
	p.StandInto(at, turns)
	return at
}

// StandInto reuses the renderer's scratch space. Every bone is resolved
// anew because two puppets can give the same name to different joints.
func (p *Puppet) StandInto(at map[string]Place, turns Turns) {
	clear(at)
	for bone := range p.Bones {
		p.place(bone, turns, at)
	}
}

func (p *Puppet) place(id string, turns Turns, at map[string]Place) Place {
	if done, ok := at[id]; ok {
		return done
	}
	bone, place := p.Bones[id], Place{A: 1, D: 1, X: turns.Hips[0], Y: turns.Hips[1]}
	if bone.On != "" {
		by := turns.By[id]
		if id == "chest" {
			by *= p.Lean
		}
		place = p.place(bone.On, turns, at).turned(by, bone.Pin(turns))
	}
	at[id] = place
	return place
}

// Place is how something's been moved and turned. A point at x, y ends up at
// A*x + C*y + X, B*x + D*y + Y.
type Place struct{ A, B, C, D, X, Y float64 }

// turned is this, after first turning around a point.
func (m Place) turned(degrees float64, at Point) Place {
	sin, cos := math.Sincos(degrees * math.Pi / 180)
	x, y := at[0]-cos*at[0]+sin*at[1], at[1]-sin*at[0]-cos*at[1]
	return Place{
		A: m.A*cos + m.C*sin, B: m.B*cos + m.D*sin,
		C: m.C*cos - m.A*sin, D: m.D*cos - m.B*sin,
		X: m.A*x + m.C*y + m.X, Y: m.B*x + m.D*y + m.Y,
	}
}

// Move is where a point ends up.
func (m Place) Move(p Point) Point {
	return Point{m.A*p[0] + m.C*p[1] + m.X, m.B*p[0] + m.D*p[1] + m.Y}
}
