package main

import (
	"testing"

	"knifedrop/internal/check"
)

// mostUber is 4 seconds, without the pause that a run has at the end of a fight.
const mostUber = 4000 - 620

func TestOnlyKeepersAreTornApart(t *testing.T) {
	const (
		flurry = `{"play":"debug_three_hits","at":"r1"}`
		sweep  = `{"play":"debug_sweep","at":"r1"}`
	)
	for name, c := range map[string]struct {
		setup, does string
		still       bool
		want        int
	}{
		"a Keeper":                 {`"hand":["debug_three_hits"],"enemies":[{"id":"abbess","at":"r1","health":3}]`, flurry, false, 1},
		"with others left":         {`"hand":["debug_three_hits"],"enemies":[{"id":"abbess","at":"r1","health":3},{"id":"drowned","at":"r2"}]`, flurry, false, 1},
		"in the same sweep":        {`"hand":["debug_sweep"],"enemies":[{"id":"cinder","at":"r1","health":1},{"id":"furnace","at":"r2","health":1}]`, sweep, false, 1},
		"by burning":               {`"hand":[],"enemies":[{"id":"bone_king","at":"r1","health":1,"auras":{"burning":2}}]`, `{"end":true}`, false, 1},
		"someone ordinary":         {`"hand":["debug_three_hits"],"enemies":[{"id":"ogre","at":"r1","health":3}]`, flurry, false, 0},
		"less movement":            {`"hand":["debug_three_hits"],"enemies":[{"id":"abbess","at":"r1","health":3}]`, flurry, true, 0},
		"a Keeper who's all right": {`"hand":["debug_three_hits"],"enemies":[{"id":"abbess","at":"r1","health":30}]`, flurry, false, 0},
	} {
		t.Run(name, func(t *testing.T) {
			a := fighting(t, c.setup)
			a.prefs.Still = c.still
			if w := a.watch(t, c.does); len(a.remains) != c.want || w.took > mostUber {
				t.Errorf("%d were torn apart, and it should be %d. It took %.0f", len(a.remains), c.want, w.took)
			}
		})
	}
}

func TestEverythingComesDown(t *testing.T) {
	a := fighting(t, `"hand":["debug_hit"],"enemies":[{"id":"furnace","at":"r1","health":1}]`)
	a.watch(t, `{"play":"debug_hit"}`)
	check.FatalIf(t, len(a.remains) != 1 || len(a.remains[0].chunks) < 10, "it should be in lots of pieces")
	for _, c := range a.remains[0].chunks {
		at, _ := c.at(a.now + 5000)
		if at[1] < floor-10 || at[1] > high {
			t.Errorf("a piece stopped at %.0f, and the floor's at %.0f", at[1], floor)
		}
	}
}
