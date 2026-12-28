package main

import (
	"image/color"
	"testing"
)

// Some colours have a meaning too. If one changes, the other has to.
func TestColoursAgreeWithTheirMeaning(t *testing.T) {
	l := newTestApp(t).kit.look
	for means, c := range map[string]color.RGBA{"hurt": red, "block": blue, "heal": green, "threat": violet, "exertion": amber, "delay": aqua, "plain": bone} {
		if want := l.Tone(means).Dark; c != want {
			t.Errorf("%s is %v in palette.go, and %v in look.json", means, c, want)
		}
	}
}
