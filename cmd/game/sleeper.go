package main

import (
	"math"
	"slices"

	"github.com/hajimehoshi/ebiten/v2"

	"knifedrop/cmd/game/internal/binding"
)

// A sleeper is a pointer that only counts while you're using it. Otherwise
// cards would lift while you work in another program in front of the window.
type sleeper struct {
	asleep  bool
	waking  bool // its first click isn't over yet
	x, y    float64
	real    input // the last frame, before any of this
	settles int   // ticks until a move counts, because the click that brings the window forward can come late
}

const nowhere = -10000. // a pointer that can't touch anything

// Noticed is what this window makes of the mouse and keys.
func (a *app) noticed(in input, focused bool) input {
	s := &a.remote.sleeper
	s.real = in
	if a.remote.line != nil {
		s.sleep(in)
		if !a.skippable() {
			in.keys = nil
		}
		in.keys = slices.DeleteFunc(in.keys, func(k ebiten.Key) bool { return a.binds.At(binding.Playback, k) != binding.Skip })
	}
	if !focused {
		s.sleep(in)
		s.settles = 6
		a.letGo()
	}
	if s.still(in) {
		in.x, in.y, in.pressed, in.released, in.scroll = nowhere, nowhere, false, false, 0
		in.keys = slices.DeleteFunc(in.keys, func(k ebiten.Key) bool { return k == binding.MouseRight || k == binding.MouseMiddle })
	}
	return in
}

// Doze puts the pointer to sleep where it is, before a line is played. With
// -fast, that line is done before the next frame comes in.
func (a *app) doze() {
	a.remote.sleep(a.remote.real)
	a.in.x, a.in.y = nowhere, nowhere
}

// Skippable is what a key can hurry along now, as it can after a click.
func (a *app) skippable() bool {
	return a.until > a.now || a.motion != nil || a.panel == "below" && !a.peek.returning
}

func (s *sleeper) sleep(in input) { s.asleep, s.x, s.y = true, in.x, in.y }

// Still says if the pointer doesn't count in this frame. It wakes when it's
// moved, or after a whole click.
func (s *sleeper) still(in input) bool {
	if !s.asleep {
		return false
	}
	s.waking = s.waking || in.pressed
	s.settles = max(0, s.settles-1)
	switch {
	case s.waking:
		s.asleep = !in.released
		s.waking = s.asleep
		return true
	case s.settles > 0:
		s.x, s.y = in.x, in.y
		return true
	}
	s.asleep = math.Hypot(in.x-s.x, in.y-s.y) < 3
	return s.asleep
}
