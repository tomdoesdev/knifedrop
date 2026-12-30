package player_test

import (
	"reflect"
	"testing"

	"knifedrop/headless"
	"knifedrop/internal/check"
	"knifedrop/player"
	"knifedrop/sim"
)

// Two deals with different faces behind identical backs must be
// indistinguishable, even in legal target lists and detailed tooltips.
func TestConcealedStacks(t *testing.T) {
	cat := testCatalog(t)
	setup, err := headless.Choice{Delve: "crown"}.Setup(cat, 11)
	check.NoError(t, err)
	deal := func(second string) *sim.Run {
		setup.Delve.Stacks = [][]string{{"merchant", second}, {"rats", "chest"}, {"elite", "hound"}}
		return start(t, cat, setup)
	}
	r, other := deal("quiet_corner"), deal("chest")
	before, err := r.Save()
	check.NoError(t, err)
	view := player.Look(r)
	if !reflect.DeepEqual(view, player.Look(other)) || !reflect.DeepEqual(player.Frame(r), player.Frame(other)) {
		t.Error("a concealed card changed the public view")
	}
	after, err := r.Save()
	check.NoError(t, err)
	if !reflect.DeepEqual(before, after) {
		t.Error("looking at the table changed the run")
	}
	table := view.Row.Stacks
	_, err = r.Apply(*table.Tools[0].Targets[0])
	check.NoError(t, err)
	peeked := player.Frame(r).Row.Stacks
	if peeked.Piles[0].Below.ID != "quiet_corner" || !reflect.DeepEqual(table.Piles[1:], peeked.Piles[1:]) {
		t.Fatal("peeking revealed the wrong card or disturbed a neighbour")
	}
	_, err = r.Apply(*peeked.Tools[1].Targets[0])
	check.NoError(t, err)
	swapped := player.Look(r).Row.Stacks.Piles[0]
	if !reflect.DeepEqual(swapped.Top, peeked.Piles[0].Below) || !reflect.DeepEqual(swapped.Below, table.Piles[0].Top) {
		t.Error("the Hook failed to preserve both faces and their copy numbers")
	}
}
