package main

import (
	"cmp"
	"fmt"
	"image/color"
	"slices"

	"knifedrop/engine"
)

// A spot is a place on your dice that a carving or a binding can go. Its control
// has the place of its exact move in the list of choices, so that every face of
// every die is a target of its own.

func (a *screens) spotOn(die engine.ID, face int) engine.ID {
	return engine.ID(slices.IndexFunc(a.choices, func(c engine.Command) bool {
		return (c.Action == "carve" || c.Action == "bind") && c.Source == die && c.Branch == face
	}))
}

func (a *screens) spot(z zone) (engine.Command, bool) {
	if z.kind != "spot" || z.id < 0 || int(z.id) >= len(a.choices) {
		return engine.Command{}, false
	}
	return a.choices[z.id], true
}

// AimedSpot is the one you point at, or else the one that you marked.
func (a *screens) aimedSpot() (engine.Command, bool) {
	if c, ok := a.spot(a.focused()); ok {
		return c, true
	}
	return a.spot(a.inspect)
}

// AimedOn is the one on this die, so that a die shows what you marked there even
// while you point at another.
func (a *screens) aimedOn(die engine.ID) (engine.Command, bool) {
	for _, z := range []zone{a.focused(), a.inspect} {
		if c, ok := a.spot(z); ok && c.Source == die {
			return c, true
		}
	}
	return engine.Command{}, false
}

// The first click only marks a spot, because nothing can undo a carving. Then
// the keyboard is on the button that commits.
func (a *app) markSpot(z zone) {
	if c, ok := a.spot(z); ok {
		a.inspect = zone{kind: z.kind, id: z.id}
		a.moveFocus(zone{kind: c.Action})
	}
}

// FaceAreas lets you point at each face that you can carve, if there are any.
func (a *screens) faceAreas(p pen, die engine.ID) (found bool) {
	for i := range 6 {
		if id := a.spotOn(die, i+1); id >= 0 {
			a.panelArea(p.toTile(i), "spot", id, -tilePitch/2, -tilePitch/2, tilePitch, tilePitch)
			found = true
		}
	}
	return found
}

// FaceLook is how to draw a face that you might carve, and the line around it.
func (a *screens) faceLook(p pen, die engine.ID, face int) (pen, color.RGBA) {
	id := a.spotOn(die, face)
	if id < 0 {
		return p.shaded(.55), ridge
	}
	marked := a.inspect.same(zone{kind: "spot", id: id})
	if marked {
		p.glow(0, 0, 60, 60, lamp, .6)
	}
	return p, pick(marked || a.highlighted("spot", id), candle, boneDark)
}

func (a *screens) carvingName() string {
	c := a.view.Active.Carving
	return cmp.Or(c.Mark, c.Enchant, c.Binding)
}

// CarvingHelp says what the spot would change, before and after.
func (a *screens) carvingHelp() string {
	c, ok := a.aimedSpot()
	if !ok {
		return pick(a.view.Active.NoSpot, engine.NoSpot, "")
	}
	i := slices.IndexFunc(a.view.Dice, func(d engine.Die) bool { return d.ID == c.Source })
	return fmt.Sprintf("Die %d · %s", i+1, engine.Labels(a.view, []engine.Command{c})[0])
}
