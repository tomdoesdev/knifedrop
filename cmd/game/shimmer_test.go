package main

import (
	"testing"

	"knifedrop/internal/check"
)

func TestGoingAroundTheEdge(t *testing.T) {
	for round, want := range map[float64][2]float64{0: {0, 0}, .125: {.5, 0}, .25: {1, 0}, .5: {1, 1}, .75: {0, 1}, .875: {0, .5}} {
		if u, v := edgeAt(round); u != want[0] || v != want[1] {
			t.Errorf("%v of the way: got %v, %v, want %v", round, u, v, want)
		}
	}
}

func TestBlendingColours(t *testing.T) {
	check.ErrorIf(t, blend(lamp, white, 0) != lamp || blend(lamp, white, 1) != white, "it should go all the way from one to the other")
}
