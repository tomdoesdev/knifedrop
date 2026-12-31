package main

import (
	"math"
	"slices"

	"github.com/hajimehoshi/ebiten/v2"

	"knifedrop/engine"
)

// Each drawn control carries an object ID. A command is always taken from
// the decision that produced those controls, never rebuilt from the label.
type zone struct {
	kind       string
	id         engine.ID
	x, y, w, h float64
	focusable  bool
}

func (a *screens) area(kind string, id engine.ID, x, y, w, h float64) {
	a.zones = append(a.zones, zone{kind: kind, id: id, x: x, y: y, w: w, h: h})
}

// Map axis-aligned controls through the same pen that drew them. Remove
// only the display scale so the hit area stays in pointer coordinates.
func (a *screens) panelArea(p pen, kind string, id engine.ID, x, y, w, h float64) {
	left, top := p.m.Apply(x, y)
	right, bottom := p.m.Apply(x+w, y+h)
	unit := wide / float64(a.pixelWidth)
	a.area(kind, id, left*unit, top*unit, (right-left)*unit, (bottom-top)*unit)
}

func (a *screens) under() zone {
	if a.motion != nil {
		return zone{}
	}
	x, y := a.in.x, a.in.y
	for _, z := range slices.Backward(a.zones) {
		if a.hit(z, x, y) {
			return z
		}
	}
	return zone{}
}

// Only the combat hand rotates. All other controls use stage rectangles.
func (a *screens) hit(z zone, x, y float64) bool {
	if z.kind == "card" {
		return a.hitsCard(z.id, x, y)
	}
	return x >= z.x && y >= z.y && x < z.x+z.w && y < z.y+z.h
}

func (a *app) handle() {
	switch {
	case a.motion != nil:
		a.motionInput()
		return
	case a.panel == "below":
		a.peekInput()
		return
	case a.in.cancel || slices.Contains(a.in.keys, ebiten.KeyEscape):
		a.cancel()
		return
	}
	// Simultaneous shortcuts must never choose twice across a transition.
	if len(a.in.keys) > 0 {
		a.key(a.in.keys[0])
		return
	}
	if a.in.pressed {
		a.held = a.under()
		a.hear(pick(a.held.kind == "die" || a.held.kind == "card", "lift", "press"))
	}
	if a.in.released {
		down := a.held
		a.held = zone{}
		a.release(down, a.under())
	}
}

// Only a pointer-opened comparison can inherit the second click of a
// double-click. A deliberate move, keyboard confirmation or pause is safe.
type pointerGuard struct{ x, y, until float64 }

func (a *app) pointerClick(z zone) {
	if a.inspect.kind != "" {
		if a.now < a.opener.until && math.Hypot(a.in.x-a.opener.x, a.in.y-a.opener.y) <= 12 {
			return
		}
		a.click(z)
		return
	}
	a.click(z)
	if a.inspect.kind != "" {
		a.opener = pointerGuard{a.in.x, a.in.y, a.now + 450}
	}
}

// Both drag directions and two clicks land on the same selection.
func (a *app) release(from, to zone) {
	if from.kind == to.kind && from.id == to.id {
		a.pointerClick(to)
		return
	}
	switch {
	case from.kind == "die" && to.kind == "ability":
		a.aim = selection{loose: from.id}
		a.useAbility()
	case from.kind == "card" && to.kind == "foe":
		a.aim = a.quick(from.id)
		a.try(to.id)
	case from.kind == "die" && to.kind == "card":
		a.pay(to.id, from.id)
	case from.kind == "card" && to.kind == "die":
		a.pay(from.id, to.id)
	}
}

// A drag is an explicit choice. Leave the partial card intact when the
// dropped roll cannot be part of any legal payment.
func (a *app) pay(card, roll engine.ID) {
	a.aimAbility = false
	next, ok := a.place(card, roll, a.socketAt(card))
	if !ok {
		a.hear("bad_card")
		return
	}
	a.aim = next
	a.try(0)
}

func (a *app) act(action string, id engine.ID) {
	if c, ok := a.action(action, id); ok {
		a.commit(c)
	}
}

// action looks up a ready command. Never rely on the order of choices.
func (a *screens) action(action string, id engine.ID) (engine.Command, bool) {
	for _, c := range a.choices {
		if c.Action == action && c.Source == id {
			return c, true
		}
	}
	return engine.Command{}, false
}

func (a *app) try(target engine.ID) {
	if c, ok := a.proposed(target); ok {
		a.commit(c)
	}
}

func (a *app) newRun() {
	a.clear()
	if err := a.fresh(); err != nil {
		a.failure = err
		return
	}
	a.seed++
	a.run = a.slot.Run
	a.slot.warning = ""
	a.slot.remember()
	a.refresh()
}

func (a *app) refresh() {
	a.since = a.now
	previous := a.view
	a.view = a.run.View()
	a.motion = changedStack(previous, a.view, a.now)
	if previous.Decision != a.view.Decision {
		a.changed = a.now
		a.leaveSounds()
	}
	if a.run.Finished() {
		a.kit.finishRun()
	} else if a.view.Decision == engine.Table {
		a.kit.prepareTable(a.view)
	}
	a.preview = a.run.Forecast
	a.forecasts = make(map[engine.Command]engine.Forecast)
	a.choices = a.run.Choices()
	a.zones = nil
}

// Commit and checkpoint the complete decision first. Playback is disposable.
func (a *app) commit(c engine.Command) {
	if c.Action == "ability" {
		a.beginFlight(c.Roll)
	}
	a.steps, a.failure = a.slot.Decide(c)
	if a.failure != nil && !a.slot.Dirty() {
		return
	}
	a.hear(commands[c.Action])
	a.slot.remember()
	a.choices = nil
	a.clear()
	a.advance()
	if c.Action == "peek" {
		a.showBelow(c.Target)
	}
}
