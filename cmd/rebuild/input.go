package main

import (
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
}

func (a *screens) area(kind string, id engine.ID, x, y, w, h float64) {
	a.zones = append(a.zones, zone{kind, id, x, y, w, h})
}

func (a *screens) under() zone {
	if a.motion != nil {
		return zone{}
	}
	x, y := a.in.x, a.in.y
	for _, z := range slices.Backward(a.zones) {
		if x >= z.x && y >= z.y && x < z.x+z.w && y < z.y+z.h {
			return z
		}
	}
	return zone{}
}

type selection struct{ card, roll engine.ID }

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

// Both drag directions and two clicks land on the same selection.
func (a *app) release(from, to zone) {
	if from.kind == to.kind && from.id == to.id {
		a.click(to)
		return
	}
	switch {
	case from.kind == "die" && to.kind == "ability":
		a.aim = selection{roll: from.id}
		a.useAbility()
	case from.kind == "card" && to.kind == "foe":
		a.aim.card = from.id
		a.try(to.id)
	case from.kind == "die" && to.kind == "card":
		a.pay(to.id, from.id)
	case from.kind == "card" && to.kind == "die":
		a.pay(from.id, to.id)
	}
}

// Dragging identifies both copies at once. Do not execute a previous
// partial selection or a button the player happens to drag across.
func (a *app) pay(card, roll engine.ID) {
	a.tool = ""
	a.aim = selection{card, roll}
	if !a.canAim() {
		a.aim = selection{}
		a.hear("bad_card")
		return
	}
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

func (a *screens) proposed(target engine.ID) (engine.Command, bool) {
	return a.payment(a.aim, target)
}

func (a *screens) payment(s selection, target engine.ID) (engine.Command, bool) {
	for _, c := range a.choices {
		if simple(c, s, target) {
			return c, true
		}
	}
	return engine.Command{}, false
}

func (a *app) try(target engine.ID) {
	if a.needsChoice() {
		a.panel = "payments"
		a.page = 0
		return
	}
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
		a.showBelow(c.Source)
	}
}
