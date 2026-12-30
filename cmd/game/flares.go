package main

import (
	"cmp"
	"fmt"
	"io/fs"
	"math"

	"github.com/hajimehoshi/ebiten/v2"

	"knifedrop/look"
	"knifedrop/sim"
)

// A flare is an effect that's being shown. Its shader draws in a box that goes from one point to
// another, so a bolt can join two people. Anything else gets a square box around one place.
//
// assets/look/moves/effects.lua says what each looks like. Whatever uses one says so in the other files
// there.

type flare struct {
	look.Effect
	from, to look.Point
	path     *spellPath // only while tied to two moving actors
	since    float64    // it can be later than now
	seed     float64    // so no two are the same
	sparks   []drop
	flip     bool        // it's the other way round
	on       sim.Subject // whoever it's on, if it's on someone
	stood    float64     // where they were when it started
}

// readShaders compiles every shader that's named, so a mistake in one shows up at the start.
func readShaders(files fs.FS, names []string) (map[string]*ebiten.Shader, error) {
	all := map[string]*ebiten.Shader{}
	for _, name := range names {
		text, err := fs.ReadFile(files, "shaders/"+name+".kage")
		if err != nil {
			return nil, err
		}
		if all[name], err = ebiten.NewShader(text); err != nil {
			return nil, fmt.Errorf("shaders/%s.kage: %w", name, err)
		}
	}
	return all, nil
}

// flareBetween starts an effect that goes from one place to another. Its sparks fly off where it ends.
func (a *app) flareBetween(e look.Effect, from, to look.Point) {
	f := flare{Effect: e, from: from, to: to, since: a.now + e.After, seed: anywhere(0, 100)}
	if !a.prefs.Still {
		f.spark(to)
	}
	a.flares = append(a.flares, f)
}

// flareAt starts one around a place.
func (a *app) flareAt(e look.Effect, at look.Point) {
	half := e.Size / 2
	a.flareBetween(e, look.Point{at[0] - half, at[1]}, look.Point{at[0] + half, at[1]})
	last := &a.flares[len(a.flares)-1]
	for i := range last.sparks {
		last.sparks[i].from = at
	}
}

func (f *flare) spark(from look.Point) {
	for range f.Sparks.Count {
		sin, cos := math.Sincos(anywhere(0, 2*math.Pi))
		fast := f.Sparks.Speed * anywhere(.25, 1)
		f.sparks = append(f.sparks, drop{
			falling{from: from, speed: look.Point{cos * fast, sin*fast - f.Sparks.Speed*.3}, ground: floor + anywhere(-4, 40), since: f.since},
			f.Sparks.Size * anywhere(.5, 1),
		})
	}
}

// over is whether there's nothing left of it to see.
func (f flare) over(now float64) bool { return now-f.since > max(f.Takes, f.Sparks.Takes) }

// flaring is every effect there is now, in front of everyone.
func (a *playfield) flaring(p pen) {
	for _, f := range a.flares {
		if since := a.now - f.since; since >= 0 {
			if !f.Skin {
				a.following(p, f).flare(f, since/f.Takes, a.prefs.Still)
			}
			p.sparks(f, a.now)
		}
	}
}

// following moves a picture along with whoever it's on. They could be on their way back from hitting someone.
func (a *playfield) following(p pen, f flare) pen {
	on := a.people[f.on]
	if f.Overhead && on != nil {
		at := a.overheadFlare(on, f.on, f.Size)
		return p.to(at[0]-(f.from[0]+f.to[0])/2, at[1]-f.from[1])
	}
	if f.Picture != "" && on != nil {
		return p.to(on.x+on.lunge-f.stood, 0)
	}
	return p
}

// flare draws the shader's part of one. t is how far through it is. With less movement on, it
// stays as it is at its brightest, and fades.
func (p pen) flare(f flare, t float64, still bool) {
	if t > 1 {
		return
	}
	p, t = p.stilled(t, still)
	if f.Picture != "" {
		p.appearing(f, t)
		return
	}
	if f.path != nil {
		f.from, f.to = f.path.ends(f.Effect, p.kit.bones)
	}
	p.cast(f.Effect, beam{from: f.from, to: f.to, t: t, seed: f.seed, much: 1, part: whole, flip: f.flip})
}

// appears is how a picture comes and goes. It starts small, and grows as it fades in. Then it fades out.
func appears(t float64) (size, seen float64) {
	const starts, grown, clear, fades = .35, .5, .28, .6
	left := 1 - min(1, t/grown)
	return starts + (1-starts)*(1-left*left), min(1, t/clear, (1-t)/(1-fades))
}

func (p pen) appearing(f flare, t float64) {
	lower := pick(f.Overhead, 0., .12) // only chest pictures need lowering to leave the face clear
	img := p.kit.picture("effects/" + f.Picture)
	if img == nil {
		return
	}
	size, seen := appears(t)
	tall, of := f.Size*size, img.Bounds().Size()
	across := tall * float64(of.X) / float64(of.Y)
	p.faded(seen).picture(img, (f.from[0]+f.to[0]-across)/2, f.from[1]+f.Size*lower-tall/2, across, tall)
}

func (p pen) stilled(t float64, still bool) (pen, float64) {
	const brightest = .3
	if still {
		return p.faded(1 - t), brightest
	}
	return p, t
}

// beam is where a shader draws, and everything it's told.
type beam struct {
	from, to look.Point // the middle of the left and right of its box
	t        float64    // how far through it is, or how many steps it's gone if it lasts
	seed     float64
	much     float64 // how strong it is, from 0 to 1
	part     part
	flip     bool // it's the other way round
}

// part is which half of an effect to draw, because someone could be in the middle of it.
type part float32

const (
	behind part = iota
	before
	whole
)

func (p pen) cast(e look.Effect, b beam) {
	dx, dy := b.to[0]-b.from[0], b.to[1]-b.from[1]
	long := math.Hypot(dx, dy)
	if long == 0 || p.alpha <= 0 {
		return
	}
	up := math.Copysign(e.Size/2/long, dx) // so that up is always up, whichever way it goes
	side := look.Point{-dy * up, dx * up}
	tint := p.scale(hex(e.Colour))
	corner := func(u, v float64) ebiten.Vertex {
		x, y := p.m.Apply(b.from[0]+dx*u+side[0]*v, b.from[1]+dy*u+side[1]*v)
		return ebiten.Vertex{
			DstX: float32(x), DstY: float32(y), ColorR: tint.R(), ColorG: tint.G(), ColorB: tint.B(), ColorA: tint.A(),
			Custom0: float32(pick(b.flip, 1-u, u)), Custom1: float32(v), Custom2: float32(b.t), Custom3: float32(b.seed),
		}
	}
	box := []ebiten.Vertex{corner(0, -1), corner(1, -1), corner(1, 1), corner(0, 1)}
	bright := hex(cmp.Or(e.Bright, e.Colour))
	p.on.DrawTrianglesShader32(box, []uint32{0, 1, 2, 0, 2, 3}, p.kit.shaders[e.Shader], &ebiten.DrawTrianglesShaderOptions{
		Uniforms: map[string]any{"Long": float32(long / e.Size), "Much": float32(b.much), "Front": float32(b.part), "Bright": []float32{float32(bright.R) / 255, float32(bright.G) / 255, float32(bright.B) / 255}, "Lands": float32(e.Lands / e.Takes)},
		Blend:    pick(e.Solid, ebiten.BlendSourceOver, ebiten.BlendLighter), // light only makes things brighter
	})
}

func (p pen) sparks(f flare, now float64) {
	q := p.faded(1 - (now-f.since)/f.Sparks.Takes)
	for _, s := range f.sparks {
		if !s.down(now) {
			if f.Sparks.Edged {
				edge := s
				edge.size += 2.7 * bigger
				q.drop(edge, ink, now)
			}
			q.drop(s, hex(f.Colour), now)
		}
	}
}

// jumping gets ready to show how something looks as it hurts an enemy. That's up to the fragment or
// aura that did it, or the card. It has to know who it came from now, because they could be gone by
// the time it's shown.
func (a *app) jumping(e sim.Event) (show func()) {
	effect, ok := a.kit.look.Hurts(e.Cause.ID)
	if !ok {
		target := a.struckBy(e)
		return func() { a.flareOn(target, e.Who) }
	}
	to, from := a.people[e.Who], a.people[e.Cause.About]
	if to == nil || from == nil || from == to || !effect.Goes {
		return func() { a.flareOn(effect.ID, e.Who) }
	}
	return func() {
		a.hearEffect(effect)
		a.sendBetween(grown(effect), from, to, foeTall, foeTall)
	}
}

// struckBy is how a card looks on whoever it hits.
func (a *app) struckBy(e sim.Event) string {
	if e.Card.ID == "" {
		return ""
	}
	return a.kit.look.Shown(a.playing(e.Card), max(0, e.Swing-1)).Target
}

func reactionOf(action sim.Action) uint32 {
	if action.Stage == sim.Blow && action.Trigger != "" {
		return action.Parent
	}
	return action.ID
}

// untilNext is how long to wait after a hit. What jumps from it follows quickly, and everything that
// jumps from the same hit goes at once.
func (p *planner) untilNext(hit sim.Event) float64 {
	a := p.app
	if p.next == nil || p.next.Kind != sim.EnemyHurt {
		return 170
	}
	next := p.next.Cause
	if _, ok := a.kit.look.Hurts(next.ID); !ok {
		return 170
	}
	// Two copies can react to the same blow. Group contacts by the
	// invocation that produced them, even when their Lua names match.
	same := reactionOf(hit.Action) == reactionOf(p.next.Action)
	return pick(same, 0.0, 60)
}
