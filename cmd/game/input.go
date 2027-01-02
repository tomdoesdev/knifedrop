package main

import (
	"math"
	"slices"

	"knifedrop/engine"
	"knifedrop/session"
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
	}
	// Simultaneous shortcuts must never choose twice across a transition.
	if act := a.wanted(a.where()); act != "" {
		a.do(act)
		return
	}
	if a.bagPointer() {
		return
	}
	if a.in.pressed {
		a.held = a.under()
		a.hear(pick(a.held.kind == "die" || a.held.kind == "card", "lift", "press"))
	}
	if a.in.released {
		// Keep the press alive through socket selection. An empty origin
		// is still an explicit endpoint, even when the cursor is over a card.
		a.release(a.held, a.under())
		a.held = zone{}
	}
}

// The second click of a double-click must not choose anything on a screen that
// the first one opened, or went back to. It could turn down a carving that you
// paid for. A deliberate move, keyboard confirmation or pause is safe.
type pointerGuard struct{ x, y, until float64 }

func (a *app) pointerClick(z zone) {
	if a.now < a.opener.until && math.Hypot(a.in.x-a.opener.x, a.in.y-a.opener.y) <= 12 {
		return
	}
	decision, panel := a.view.Decision, a.panel
	a.click(z)
	if a.inspect.kind != "" || a.panel != panel || a.view.Decision != decision {
		a.opener = pointerGuard{a.in.x, a.in.y, a.now + 450}
	}
}

// Clicks still pass through the double-click guard. A drag has two
// explicit endpoints, so it can only act on that pair of controls.
func (a *app) release(from, to zone) {
	if from.same(to) {
		a.pointerClick(to)
		return
	}
	a.applyCombat(a.interaction(from, to))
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

// About looks up a move about one roll. No other kind of move has just that.
func (a combatInput) about(roll engine.ID, actions ...string) (engine.Command, bool) {
	for _, c := range a.choices {
		if c.Roll == roll && slices.Contains(actions, c.Action) {
			return c, true
		}
	}
	return engine.Command{}, false
}

func (a *app) newRun() {
	if err := a.fresh(); err != nil {
		a.failure = err
		return
	}
	a.clear()
	a.seed++
	a.run = a.slot.Run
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
	a.movesOf = a.run.Moves
	a.zones = nil
}

// Commit and checkpoint the complete decision first. Playback is disposable.
func (a *app) commit(c engine.Command) {
	if a.remote != nil {
		a.clicked(c)
		return
	}
	steps, err := a.slot.Decide(c)
	a.failure = err
	a.retryMove = engine.Command{}
	if err != nil {
		// Only a rolled-back move can ever become a retry action.
		if session.Busy(err) {
			a.retryMove = c
		}
		return
	}
	a.show(c, steps)
}

// Show plays back a move that has been made, whoever made it.
func (a *app) show(c engine.Command, steps []engine.Step) {
	if c.Action == "ability" {
		a.beginFlight(c.Roll)
	}
	a.settled = false // also if nothing in it moves
	a.steps = steps
	a.hear(commands[c.Action])
	a.choices = nil
	if a.keepsPlace(c) {
		a.held, a.carry = zone{}, bagHand{}
		if c.Action == "hold" {
			a.aim = a.aim.without(c.Roll)
		}
	} else {
		a.clear()
	}
	a.advance()
	switch {
	case c.Action == "peek":
		a.showBelow(c.Target)
	case a.panel == "gear":
		a.showBackpack(c.Source)
	}
}

// KeepsPlace says if you carry on from where you were. Any other move closes
// the panel, and drops the card and dice you picked.
func (a *screens) keepsPlace(c engine.Command) bool {
	switch c.Action {
	case "stow", "unequip":
		return a.panel == "gear"
	case "hold", "release":
		return a.panel == ""
	}
	return false
}
