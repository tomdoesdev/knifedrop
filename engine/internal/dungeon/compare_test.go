package dungeon

import (
	"fmt"
	core "knifedrop/content"
	"knifedrop/engine/internal/luck"
	"knifedrop/internal/check"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"
)

func TestMysteryCountsAsShop(t *testing.T) {
	p, err := core.Load(os.DirFS("../../../testdata/core"))
	check.NoError(t, err)
	ph := p.Chapters["vault"].Phases[1]
	s := luck.Stream(7)
	_, rows, err := Compare(p, ph, &s)
	check.NoError(t, err)
	rejected, selected, best := 0, -1, -1
	for _, r := range rows {
		if r.Selected {
			selected = r.Score
		}
		if r.Rejection != "" {
			rejected++
			continue
		}
		best = max(best, r.Score)
	}
	check.ErrorIf(t, selected != best || selected < 0 || rejected == 0, "wrong deal %+v", rows)
	p.Rooms["unknown"] = core.Room{Kind: "mystery", Outcomes: []string{"wares"}}
	_, _, err = Compare(p, ph, &s)
	check.ErrorIf(t, err == nil || !strings.Contains(err.Error(), "2 shop"), "missing diagnostic %v", err)
}

// Only the order beyond the three-pick sample differs. A repeat separated
// by another encounter should score differently from immediate repetition.
func TestLaterChoices(t *testing.T) {
	p, err := core.Load(os.DirFS("../../../testdata/core"))
	check.NoError(t, err)
	a := [3][]string{{"sentries", "hoard", "spark", "line", "sentries", "gate"}, {"wares"}, {"smith"}}
	b := a
	b[0] = []string{"sentries", "hoard", "spark", "sentries", "line", "gate"}
	ph := core.Phase{Spacing: 1}
	first, second := assess(p, ph, a), assess(p, ph, b)
	if first.Score <= second.Score {
		t.Fatalf("ignored spacing: %+v and %+v", first, second)
	}
	for _, route := range first.Routes {
		if route.Picks[len(route.Picks)-1] != "1 gate" {
			t.Fatal("missed portal", route)
		}
	}
}

// The setting says how many deals to compare. Too few never leaves the player
// without a table, because the search goes on until one is valid.
func TestHowManyDeals(t *testing.T) {
	p, err := core.Load(os.DirFS("../../../testdata/core"))
	check.NoError(t, err)
	p.Rules.Deals = 3
	s := luck.Stream(7)
	_, rows, err := Compare(p, p.Chapters["vault"].Phases[0], &s)
	check.NoError(t, err)
	check.ErrorIf(t, len(rows) != 3, "compared %d", len(rows))
	p.Rules.Deals = 1
	further := 0
	for seed := range uint64(60) {
		s := luck.Stream(seed)
		_, rows, err := Compare(p, p.Chapters["vault"].Phases[1], &s)
		check.NoError(t, err)
		check.ErrorIf(t, !rows[len(rows)-1].Selected, "kept looking after a valid deal")
		further += len(rows) - 1
	}
	check.ErrorIf(t, further == 0, "no seed needed another deal")
}

// Only one outcome in 51 fits, so most seeds never meet it by chance. Each one
// still gets a table, with every card, and the Unknown isn't a shop.
func TestRareDeals(t *testing.T) {
	p, err := core.Load(os.DirFS("../../../testdata/core"))
	check.NoError(t, err)
	p.Rooms["unknown"] = core.Room{Kind: "mystery", Outcomes: append(slices.Repeat([]string{"wares"}, 50), "line")}
	ph := p.Chapters["vault"].Phases[1]
	built, orders := 0, map[string]bool{}
	for seed := range uint64(200) {
		s, again := luck.Stream(seed), luck.Stream(seed)
		piles, rows, err := Compare(p, ph, &s)
		check.FatalIf(t, err != nil, "seed %d: %v", seed, err)
		twin, _, err := Compare(p, ph, &again)
		check.NoError(t, err)
		check.ErrorIf(t, !reflect.DeepEqual(piles, twin) || s != again, "seed %d: not the same twice", seed)
		check.ErrorIf(t, assess(p, ph, piles).Rejection != "", "seed %d: %v", seed, piles)
		check.ErrorIf(t, len(slices.Concat(piles[:]...)) != len(ph.Cards), "seed %d: lost a card in %v", seed, piles)
		if len(rows) > core.MaxDeals {
			check.ErrorIf(t, !rows[len(rows)-1].Selected, "seed %d: built a deal and left it", seed)
			built++
			orders[fmt.Sprint(piles)] = true
		}
	}
	// Three cards on top and three below can only go 36 ways.
	check.ErrorIf(t, built < 20 || len(orders) < 20, "built %d deals, %d of them different", built, len(orders))
}
