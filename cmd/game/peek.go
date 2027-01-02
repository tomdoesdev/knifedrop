package main

import (
	"knifedrop/cmd/game/internal/binding"
	"knifedrop/engine"
)

// A Lantern peek is disposable presentation. The run already knows the
// card below the top. Reopening or dismissing it never spends another tool.
type peekPanel struct {
	stack     int
	start     float64
	returning bool
}

const liftTime, returnTime = 560., 380.

// Turning is true on the way up and back, but not while you hold the card up.
func (w peekPanel) turning(now float64) bool {
	return now-w.start < pick(w.returning, returnTime, liftTime)
}

// Hide the Below reminder while the Lantern reveals the card itself.
func (a *screens) lifting(i int) bool {
	return a.panel == "below" && a.peek.stack == i
}

// Both the Lantern and the Below reminder name the exposed copy. The
// face behind it must have been disclosed by the engine before we draw it.
func (a *app) showBelow(top engine.ID) {
	for i, r := range a.view.Stacks {
		if r.ID == top && a.view.Below[i].ID != 0 {
			a.clear()
			a.panel = "below"
			a.peek = peekPanel{stack: i, start: a.now}
			return
		}
	}
}

// Hold the face up indefinitely. Consume the entire dismissing click and
// the return motion here, even if the pointer is over a live room or tool.
func (a *app) peekInput() {
	elapsed := a.now - a.peek.start
	if a.peek.returning {
		return
	}
	if a.asked(binding.Playback, binding.Skip) {
		a.peek.start = a.now - liftTime
		return
	}
	if a.in.released || a.asked(binding.Playback, binding.Confirm, binding.Back, binding.Cancel) {
		a.peek.returning = true
		a.peek.start = a.now - returnTime*(1-min(1, elapsed/liftTime))
		a.hear("slide")
	}
}

// The card slides sideways across an adjacent pile until it clears the
// original top, then comes back over that same stack. Reverse to put it back.
func (a *screens) review(p pen) {
	t := min(1, (a.now-a.peek.start)/liftTime)
	if a.peek.returning {
		t = max(0, 1-(a.now-a.peek.start)/returnTime)
	}
	i := a.peek.stack
	x := stackX(i)
	fade := min(1, t*2)
	a.veil(p, faint(ink, .76*fade))
	p = a.stacksPen(p)
	p.glow(x, 466, 495, 536, lamp, .38*t)
	title := p.faded(fade)
	title.notched(x-266, 68, 532, 54, 10, ink)
	title.fitted(label, 29, x, 95, 500, candle, middle, "Beneath "+a.view.Stacks[i].Name)
	q, angle := p.pull(i, t, t*t*(3-2*t))
	if t == 1 {
		a.room(q.to(-250, -333), a.view.Below[i], true)
		return
	}
	q.tiltCard(a.captureRoom(p, a.view.Below[i], true), angle)
}
