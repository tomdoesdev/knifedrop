package player

import (
	"errors"

	"knifedrop/sim"
)

// Guard keeps a broken rule from taking the whole view with it. Whatever it spoils is shown
// as unknown, and the rest still works. Without one, such as in a test, the rule still panics.
type Guard struct {
	Report func(why any) // told about each problem once, while the stack still shows it

	said map[any]bool
}

var errBroken = errors.New("the game can't work that out, because one of its rules is broken")

// Try says whether that broke. A preview only ever changes a copy, so the run is still sound.
func (g *Guard) Try(do func()) (broke bool) {
	if g == nil {
		do()
		return false
	}
	defer func() {
		if why := recover(); why != nil {
			broke = true
			g.report(why)
		}
	}()
	do()
	return false
}

// The same rule can spoil every card, each time you do something.
func (g *Guard) report(why any) {
	text := why
	if err, ok := why.(error); ok {
		text = err.Error()
	}
	if g.said[text] {
		return
	}
	if g.said == nil {
		g.said = map[any]bool{}
	}
	g.said[text] = true
	g.Report(why)
}

// predict leaves a play available when only its forecast is broken.
func (g *Guard) predict(f *sim.Fight, use sim.Command) (p sim.Prediction, err error) {
	if g.Try(func() { p, err = f.Predict(use) }) {
		p, err = sim.Prediction{Then: sim.Aftermath{Uncertain: true}}, errBroken
		g.Try(func() { err = f.Check(use) })
	}
	return p, err
}

// Look includes every forecast for consumers that print or serialize the whole hand.
func (g *Guard) Look(r *sim.Run) View { return project(r, g, false) }

// Frame computes all visible warnings but defers other targets until Inspect.
// Each projection owns its cache, so changing a fight cannot stale a preview.
func (g *Guard) Frame(r *sim.Run) View { return project(r, g, true) }

// Scout is deliberately outside the command stream. Only the focused fork
// needs an assumed-victory preview, even on a large board.
func (g *Guard) Scout(r *sim.Run, c sim.Command) (a Ahead) {
	if g.Try(func() { a = aheadOf(r.Delve, r.PreviewSlot(c)) }) {
		return Ahead{Unknown: true, Fights: []Clash{}, Prizes: []Prize{}}
	}
	return a
}
