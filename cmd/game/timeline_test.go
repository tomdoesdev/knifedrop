package main

import (
	"testing"

	"knifedrop/internal/check"
)

// An overlapping effect can land at the same instant as the next action.
// Both playback paths must apply all four beats exactly once, in order.
func TestTimeline(t *testing.T) {
	for _, skip := range []bool{false, true} {
		var order string
		var s sequence
		s.later(20, func() { order += "C" })
		s.then(func() { order += "A" })
		s.later(10, func() { order += "B" })
		s.wait(20)
		s.then(func() { order += "D" })
		s.wait(10)
		line := s.finish()
		check.FatalIf(t, line.advance(10) || order != "AB", "expected two beats at 10 ms, got %q", order)
		if skip {
			line.playOut()
			check.ErrorIf(t, line.clock != 10, "skipping advanced the clock to %.0f ms", line.clock)
		} else {
			check.ErrorIf(t, line.advance(10) || !line.advance(10), "lost the trailing pause")
		}
		check.ErrorIf(t, order != "ABCD", "skip %t played %q", skip, order)
	}
}
