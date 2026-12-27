package player_test

import (
	"bytes"
	"os"
	"reflect"
	"slices"
	"testing"

	"knifedrop/headless"
	"knifedrop/player"
	"knifedrop/sim"
)

// Two fights indistinguishable to the player must yield identical views,
// including card previews, the searchable deck and non-JSON choice fields.
func TestDrawOrderIsPrivate(t *testing.T) {
	f, err := headless.StartFight(headless.Setup{
		Seed: 7, Hand: []sim.CardID{"debug_chain_hit", "debug_well_rested"},
		Draw:    []sim.CardID{"debug_hit", "debug_block", "debug_far_hit"},
		Enemies: []headless.EnemySetup{{ID: "debug_skeleton"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	r := sim.SingleFight(f)
	before := player.Look(r)
	if len(before.Draw) != 3 || len(before.Search) != 3 {
		t.Fatal("the player should see the contents of the pile")
	}
	slices.Reverse(f.Draw)
	if !reflect.DeepEqual(before, player.Look(r)) {
		t.Fatal("changing only the draw order changed the view")
	}
}

// The same fork doubles as the starting position for both clients. Inspect
// every alternative before each pick and compare with an unobserved run.
func TestScoutingDoesNotPlay(t *testing.T) {
	data, err := os.ReadFile("../scenarios/stair-start.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	replay := func() *sim.Run {
		r, err := headless.Run("fork", bytes.NewReader(data))
		if err != nil {
			t.Fatal(err)
		}
		return r
	}
	seen, control := replay(), replay()
	for _, slot := range []int{2, 9, 12, 20, 22} {
		v := player.Look(seen)
		for _, action := range v.Row.Stair.Actions {
			player.Scout(seen, action)
		}
		compareMove(t, seen, control, sim.Command{Kind: sim.SelectSlot, Place: slot})
	}
	compareMove(t, seen, control, sim.Command{Kind: sim.CommitLine})
}

// Comparing events as well as the screen catches extra rolls and duplicate
// messages even when neither changes the player's current choices.
func compareMove(t *testing.T, a, b *sim.Run, c sim.Command) {
	t.Helper()
	x, err := a.Apply(c)
	if err != nil {
		t.Fatal(err)
	}
	y, err := b.Apply(c)
	if err != nil {
		t.Fatal(err)
	}
	if a.Delve.Rolled != b.Delve.Rolled || !reflect.DeepEqual(x, y) || !reflect.DeepEqual(player.Look(a), player.Look(b)) {
		t.Fatalf("scouting changed play at %+v", c)
	}
}
