package main

import (
	"github.com/hajimehoshi/ebiten/v2"
	"knifedrop/engine"
	"slices"
)

// Each drawn control carries an object ID. A command is always taken from
// the decision that produced those controls, never rebuilt from the label.
type zone struct {
	kind       string
	id         engine.ID
	x, y, w, h float64
}

func (a *app) area(kind string, id engine.ID, x, y, w, h float64) {
	a.zones = append(a.zones, zone{kind, id, x, y, w, h})
}
func (a *app) under() zone {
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
	if a.in.cancel || slices.Contains(a.in.keys, ebiten.KeyEscape) {
		a.cancel()
		return
	}
	for _, k := range a.in.keys {
		a.key(k)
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
	if from.kind == "die" || from.kind == "card" {
		a.click(from)
		a.click(to)
	}
}
func (a *app) act(action string, id engine.ID) {
	if c, ok := a.action(action, id); ok {
		a.commit(c)
	}
}

// action looks up a ready command. Never rely on the order of choices.
func (a *app) action(action string, id engine.ID) (engine.Command, bool) {
	for _, c := range a.choices {
		if c.Action == action && c.Source == id {
			return c, true
		}
	}
	return engine.Command{}, false
}
func (a *app) proposed(target engine.ID) (engine.Command, bool) {
	for _, c := range a.choices {
		if c.Action == "play" && c.Source == a.aim.card && c.Roll == a.aim.roll && c.Target == target {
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
	a.run, a.err = a.content.New(a.content.First(a.seed))
	if a.err != nil {
		return
	}
	a.seed++
	a.err = a.slot.store(a.run, true)
	a.refresh()
}
func (a *app) refresh() {
	a.since = a.now
	previous := a.view.Decision
	a.view = a.run.View()
	if previous != a.view.Decision {
		a.changed = a.now
		a.leaveSounds("scene")
	}
	a.forecasts = make(map[engine.Command]engine.Forecast)
	a.choices = a.run.Choices()
	a.zones = nil
}
func (a *app) commit(c engine.Command) {
	a.steps, a.err = a.run.Play(c)
	if a.err != nil {
		return
	}
	a.hear(map[string]string{"claim": "earned", "peek": "lantern", "swap": "slide", "upgrade": "remembered", "rest": "rested", "enter": "open", "forget": "discard"}[c.Action])
	a.err = a.slot.store(a.run, false)
	a.choices = nil
	a.clear()
	a.advance()
}
