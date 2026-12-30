package main

import (
	"math"
	"testing"
)

// Reuse one window across scale changes to catch a cached monitor density.
// The same point on a card must remain clickable at every resolution.
func TestStageResolution(t *testing.T) {
	var a app
	for _, tc := range []struct {
		w, h         int
		density      float64
		wantW, wantH int
	}{
		{1280, 720, 1, 1280, 720},
		{1280, 720, 2, 2560, 1440},
		{1440, 900, 2, 2880, 1620},
		{1600, 720, 2, 2560, 1440},
		{1280, 720, 1.25, 1600, 900},
		{1280, 719, 2, 2556, 1438},
		{1280, 720, 1, 1280, 720},
	} {
		w, h := a.resolution(tc.w, tc.h, tc.density)
		if w != tc.wantW || h != tc.wantH {
			t.Fatalf("%+v rendered at %dx%d", tc, w, h)
		}
		x, y := a.stagePoint(w/4, 3*h/4)
		if math.Abs(x-wide/4) > 1 || math.Abs(y-3*high/4) > 1 {
			t.Fatalf("%+v mapped to (%g,%g)", tc, x, y)
		}
	}
}
