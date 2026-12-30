package sim

import (
	"cmp"
	"math/rand/v2"
	"slices"
	"testing"

	"knifedrop/internal/check"
)

// Paths only go to a neighbouring column and never cross, so you can follow them by eye. How many
// ways there are to start is one setting.
func TestPaths(t *testing.T) {
	for _, b := range []Board{{1, 1}, {2, 3}, {5, 5}, {7, 7}, {5, 7}, {6, 4}} {
		for seed := range uint64(40) {
			places, links := b.paths(3, 5, rand.New(rand.NewPCG(seed, 7)))
			places = slices.DeleteFunc(places, func(i int) bool { return i >= b.Wide })
			check.FatalIf(t, len(places) != min(3, b.Wide), "%v / %d: %d ways to start", b, seed, len(places))
			checkPaths(t, b, links)
		}
	}
}

func checkPaths(t *testing.T, b Board, links [][]int) {
	t.Helper()
	for i, link := range links {
		col := i % b.Wide
		for _, to := range link {
			check.FatalIf(t, to < col-1 || to > col+1, "%v: a path from %d jumps to column %d", b, i, to)
			check.FatalIf(t, to > col && slices.Contains(links[i+1], col), "%v: paths cross after %d", b, i)
		}
	}
}

// The first row is only ordinary fights, and a card's from_row keeps it out of the rows below that.
func TestRowsForCards(t *testing.T) {
	cat := testCatalog()
	lowest, most := map[DelveCardID]int{}, 0
	for seed := range uint64(60) {
		d := cat.startOn(seed, DelveStart{ID: "debug_hidden"}).Delve
		most = max(most, len(dealt(d.Row)))
		for i, c := range d.Row {
			if c != nil {
				row := d.Stair.Shape.floorOf(i) + 1
				lowest[c.ID] = min(row, cmp.Or(lowest[c.ID], row))
			}
		}
	}
	check.FatalIf(t, most >= DefaultBoard.Places(), "a grid had no empty squares")
	for id, row := range map[DelveCardID]int{"debug_fight": 1, "debug_market": 2, "debug_elite": 3, "debug_corner": 3} {
		check.ErrorIf(t, lowest[id] != row, "%s starts on row %d, want %d", id, lowest[id], row)
	}
}

// A level that could never fill its first row is refused as the game loads.
func TestFirstRowNeedsAFight(t *testing.T) {
	cat := testCatalog()
	for _, deck := range [][]DelveCardID{{"debug_elite", "debug_passage"}, {"debug_pack"}, {"debug_passage"}} {
		check.FatalIf(t, cat.checkStairDeck(deck) == nil, "accepted %v", deck)
	}
	check.NoError(t, cat.checkStairDeck([]DelveCardID{"debug_pack", "debug_passage"}))
}
