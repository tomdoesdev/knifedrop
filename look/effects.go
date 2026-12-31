package look

import (
	"cmp"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"

	"knifedrop/internal/luafile"
)

// Effect is something that's there for a moment, such as a slash, or for as long as someone has an
// aura, such as fire. A shader or a picture draws it, or it drips. It doesn't say what it's for. That's for
// whatever uses it to say, so that anything can use any of them.
type Effect struct {
	ID      string   `json:"id"`
	Name    string   `json:"name"`
	Says    string   `json:"says"`    // what it looks like, in words
	Shader  string   `json:"shader"`  // a file in assets/look/shaders
	Picture string   `json:"picture"` // a file in assets/look/effects. It grows and fades, or it's behind their head if it lasts
	Colour  string   `json:"colour"`
	Bright  string   `json:"bright"` // its brightest part, for a shader that has one. It's the same colour if this is left out
	Takes   float64  `json:"takes"`  // milliseconds. If it lasts, this is how long it takes to move on by one step
	Size    float64  `json:"size"`   // how wide a bolt's path is, the most a halo can be, or how big anything else is
	After   float64  `json:"after"`  // how long it waits, so that it's there when a blow lands
	With    string   `json:"with"`   // another effect on the same person, timed from the same event
	Goes    bool     `json:"goes"`   // from one person to another
	From    string   `json:"from"`   // starts at this joint, or at the chest if they haven't got it
	Tied    bool     `json:"tied"`   // both ends follow the people while it lasts
	Lands   float64  `json:"lands"`  // if it goes, how long it takes to get there
	Falls   float64  `json:"falls"`  // how far above someone it starts, if it comes down on them
	Low     bool     `json:"low"`    // it's around their feet, and not their chest
	High    bool     `json:"high"`   // it's around their head, however tall they are
	Back    bool     `json:"back"`   // it goes the other way, such as for a pull
	Sound   string   `json:"sound"`  // a file in assets/sound, or nothing
	Sparks  Sparks   `json:"sparks"`
	Drips   Drips    `json:"drips"`
	Solid   bool     `json:"solid"`   // it covers what's behind it, instead of lighting it up
	Skin    bool     `json:"skin"`    // it's on their own picture, so it never goes past their edge
	Hovers  Hover    `json:"hovers"`  // where its picture floats, if it lasts. It's a halo if this is left out
	Colours []string `json:"colours"` // for a picture that hovers, its colour for each stack. After the last, it stays the same
	Crosses float64  `json:"crosses"` // how long that picture takes to come from whoever's just lost it. It appears by itself if this is left out
	Link    Link     `json:"link"`
	Full    int      `json:"full"` // for one that lasts, how many stacks of an aura it takes to look its strongest

	Overhead bool   `json:"overhead"` // upright above their posed head, clear of their face
	Split    string `json:"split"`    // shader that cuts an overhead picture into two moving plates
}

// Hover is where a picture floats. It's always behind someone, so it's never in the way of a fight.
type Hover string

const (
	HoversHigh   Hover = "high"   // at their shoulder
	HoversMiddle Hover = "middle" // at their elbow, and further back
	HoversLow    Hover = "low"    // at their hip
	HoversOver   Hover = "over"   // over their head, looking down on them
)

// Reach is where an effect can be used.
type Reach string

// Every effect is one of these.
const (
	AroundOne Reach = "around one person"
	FromTo    Reach = "from one person to another"
	Lasting   Reach = "for as long as an aura lasts"
)

// Reach is where this one can be.
func (e Effect) Reach() Reach {
	switch {
	case e.Full > 0:
		return Lasting
	case e.Goes:
		return FromTo
	}
	return AroundOne
}

// Link joins someone with an aura to the enemy who gave it to them.
type Link struct {
	Shader string  `json:"shader"`
	Colour string  `json:"colour"`
	Size   float64 `json:"size"`  // how wide its path is
	Takes  float64 `json:"takes"` // how long it takes to move on by one step
}

// Drips run down someone, and fall off.
type Drips struct {
	Count int     `json:"count"` // the most there are at once
	Size  float64 `json:"size"`
}

// Sparks are thrown out in every direction, and fall.
type Sparks struct {
	Count int     `json:"count"`
	Speed float64 `json:"speed"` // in steps for each millisecond, for the fastest
	Size  float64 `json:"size"`
	Takes float64 `json:"takes"` // until they've gone out
	Edged bool    `json:"edged"` // each one has a black edge
}

func (m *moving) effect(b []byte) error {
	var e Effect
	if err := luafile.Strictly(b, &e); err != nil {
		return err
	}
	if err := errors.Join(e.check(), once(m.named, e.ID, e)); err != nil {
		return fmt.Errorf("%q: %w", e.ID, err)
	}
	return nil
}

func (e Effect) check() error {
	for _, colour := range append([]string{e.Colour, cmp.Or(e.Bright, e.Colour)}, e.Colours...) {
		if _, err := Hex(colour); err != nil {
			return fmt.Errorf("colour: %w", err)
		}
	}
	if e.Takes <= 0 || e.Size <= 0 {
		return errors.New("takes and size have to be more than 0")
	}
	if e.With != "" && e.Reach() != AroundOne {
		return errors.New("only an effect around one person can use with")
	}
	return errors.Join(e.checkParts(), e.checkTravel(), e.checkPicture(), e.checkSkin(), e.checkHovers(), e.checkOverhead(), e.checkLasting(), e.checkLink())
}

// An overhead effect has a single moving anchor. Reject competing positions
// here so a misspecified effect never silently lands back on the torso.
func (e Effect) checkOverhead() error {
	if e.Split != "" && (!e.Overhead || e.Picture == "" || e.Shader != "" || e.Reach() != Lasting) {
		return errors.New("split needs a lasting overhead picture without a second shader")
	}
	if !e.Overhead {
		return nil
	}
	if e.Goes || e.Falls > 0 || e.High || e.Low || e.Skin || e.Hovers != "" || e.Drips.Count > 0 {
		return errors.New("overhead needs a single target without another position, skin or drips")
	}
	return nil
}

// checkLayers follows each chain after all files have loaded. Catch a loop here
// so the renderer can play the layers in order without tracking visited names.
func (m *moving) checkLayers(e Effect) error {
	seen := map[string]bool{}
	for e.With != "" && e.With != None {
		if seen[e.ID] {
			return fmt.Errorf("moves: effect %q forms a loop with %q", e.ID, e.With)
		}
		seen[e.ID] = true
		if err := m.hasEffect(e.ID, e.With, AroundOne); err != nil {
			return err
		}
		e = m.named[e.With]
	}
	return nil
}

// A joint or a tether needs both actors, which only a travelling effect receives.
func (e Effect) checkTravel() error {
	if !e.Goes && (e.From != "" || e.Tied) {
		return errors.New("only an effect that goes from one person to another can have from or tied")
	}
	return nil
}

func (e Effect) checkParts() error {
	if e.Shader == "" && e.Picture == "" && e.Drips.Count == 0 {
		return errors.New("it needs a shader, a picture or drips")
	}
	if e.Drips.Count > 0 && e.Drips.Size <= 0 {
		return errors.New("drips need a size")
	}
	if e.Sparks.Count > 0 && min(e.Sparks.Speed, e.Sparks.Size, e.Sparks.Takes) <= 0 {
		return errors.New("sparks need a speed, a size, and how long they take")
	}
	return nil
}

func (e Effect) checkPicture() error {
	if e.Picture != "" && (e.Goes || e.Falls > 0) {
		return errors.New("an effect with a picture can't fall or go anywhere")
	}
	if e.Picture != "" && e.Shader != "" && e.Reach() != Lasting {
		return errors.New("only an effect with full can have a shader and a picture")
	}
	return nil
}

func (e Effect) checkHovers() error {
	if e.Hovers == "" && len(e.Colours) == 0 && e.Crosses == 0 {
		return nil
	}
	if !slices.Contains([]Hover{HoversHigh, HoversMiddle, HoversLow, HoversOver}, e.Hovers) {
		return fmt.Errorf("hovers should be %q, %q, %q or %q", HoversHigh, HoversMiddle, HoversLow, HoversOver)
	}
	if e.Picture == "" || e.Reach() != Lasting {
		return errors.New("only an effect with full and a picture can hover")
	}
	return nil
}

func (e Effect) checkSkin() error {
	if e.Skin && (e.Shader == "" || e.Goes || e.Falls > 0) {
		return errors.New("an effect with skin needs a shader. It can't fall or go anywhere")
	}
	return nil
}

// checkLasting is for what only makes sense on an effect that lasts as long as an aura does.
func (e Effect) checkLasting() error {
	lasts := e.Reach() == Lasting
	if !lasts && e.Drips.Count > 0 {
		return errors.New("only an effect with full can drip")
	}
	if lasts && (e.Goes || e.Falls > 0) {
		return errors.New("an effect with full stays where it is, so it can't go anywhere")
	}
	return nil
}

func (e Effect) checkLink() error {
	if e.Link == (Link{}) {
		return nil
	}
	if e.Reach() != Lasting {
		return errors.New("only an effect with full can have a link")
	}
	if e.Link.Shader == "" || min(e.Link.Size, e.Link.Takes) <= 0 {
		return errors.New("a link needs a shader, a size, and how long it takes")
	}
	_, err := Hex(e.Link.Colour)
	return err
}

// Effect is one of them, if there's one with that ID.
func (m *moving) Effect(id string) (Effect, bool) { e, ok := m.named[id]; return e, ok }

// Effects is every effect, in order of ID.
func (m *moving) Effects() []Effect {
	return slices.SortedFunc(maps.Values(m.named), func(a, b Effect) int { return strings.Compare(a.ID, b.ID) })
}

// EffectPictures is every picture that an effect uses.
func (m *moving) EffectPictures() []string {
	var names []string
	for _, e := range m.Effects() {
		if name := "effects/" + e.Picture; e.Picture != "" && !slices.Contains(names, name) {
			names = append(names, name)
		}
	}
	return names
}

// Shaders is the name of every shader that an effect uses.
func (m *moving) Shaders() []string {
	var names []string
	for _, e := range m.Effects() {
		for _, name := range []string{e.Shader, e.Link.Shader, e.Split} {
			if name != "" && !slices.Contains(names, name) {
				names = append(names, name)
			}
		}
	}
	return names
}
