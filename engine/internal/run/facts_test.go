package run

import (
	"knifedrop/engine/internal/luck"
	"reflect"
	"testing"
)

// Reconstruct every accepted decision in the scenarios without content,
// scripts or randomness. Include the invisible order and pending picks.
func checkFacts(t testing.TB, before state, r *Run) {
	t.Helper()
	for i, f := range r.last {
		if f.Cause.Parent > i || f.Command.Number != before.Number {
			t.Fatalf("invalid cause: %+v", f.Cause)
		}
		f.apply(&before)
	}
	if !reflect.DeepEqual(before, r.live) {
		t.Fatalf("facts missed part of decision %d", r.live.Number-1)
	}
}

func TestPrivateDrawsAndFacts(t *testing.T) {
	r := startFight(t)
	draws := 0
	for _, f := range r.last {
		draws += checkDraws(t, f.Random)
	}
	if draws != 4 {
		t.Fatalf("got %d roll records", draws)
	}
	old := r.live.clone()
	facts := r.last
	play(t, r, choice(t, r, "end"))
	var opening state
	for _, f := range facts {
		f.apply(&opening)
	}
	if !reflect.DeepEqual(old.Combat, opening.Combat) {
		t.Fatal("later turn mutated opening facts")
	}
}
func checkDraws(t *testing.T, trace luck.Tape) int {
	t.Helper()
	rolls := 0
	for _, d := range trace {
		if d.Result < 0 || d.Result >= d.Bound || d.Purpose == "" {
			t.Fatal(d)
		}
		if d.Purpose == "roll" {
			rolls++
		}
	}
	return rolls
}
