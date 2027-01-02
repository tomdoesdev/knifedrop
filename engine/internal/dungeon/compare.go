package dungeon

import (
	"fmt"
	core "knifedrop/content"
	"knifedrop/engine/internal/luck"
	"maps"
	"slices"
)

// Assessment is for authors only. It may refer to options the player has
// never seen, so it never enters a command, a public step or a forecast.
type Assessment struct {
	Score     int
	Routes    []Route
	Rejection string
	Opening   [3]string
	Selected  bool
}

// Compare always evaluates a bounded set. Ties keep the first valid deal.
// A small set may have none, so look further, and then build one. Otherwise the
// player could never leave the phase before. The loader refuses a phase that
// has no valid deal at all.
func Compare(p *core.Pack, ph core.Phase, rng *luck.Stream) ([3][]string, []Assessment, error) {
	var best [3][]string
	winner := -1
	var rows []Assessment
	for i := 0; i < p.Rules.Deals || winner < 0 && i < core.MaxDeals; i++ {
		piles := candidate(p, ph, rng, i)
		row := assess(p, ph, piles)
		rows = append(rows, row)
		if row.beats(rows, winner) {
			winner, best = i, piles
		}
	}
	if winner < 0 {
		return construct(p, ph, rng, rows)
	}
	rows[winner].Selected = true
	return best, rows, nil
}

func construct(p *core.Pack, ph core.Phase, rng *luck.Stream, rows []Assessment) ([3][]string, []Assessment, error) {
	piles, ok := build(p, ph, rng)
	if !ok {
		return piles, rows, fmt.Errorf("no valid deal in %d attempts: %s", len(rows), rows[0].Rejection)
	}
	row := assess(p, ph, piles)
	row.Selected = true
	return piles, append(rows, row), nil
}

func (a Assessment) beats(rows []Assessment, winner int) bool {
	if a.Rejection != "" {
		return false
	}
	return winner < 0 || a.Score > rows[winner].Score
}

func assess(p *core.Pack, ph core.Phase, piles [3][]string) Assessment {
	row := Assessment{}
	counts := map[string]int{}
	for i, pile := range piles {
		row.Opening[i] = p.Rooms[pile[0]].Kind
		counts[row.Opening[i]]++
	}
	for _, kind := range slices.Sorted(maps.Keys(ph.Limits)) {
		if counts[kind] > ph.Limits[kind] {
			row.Rejection = fmt.Sprintf("opening has %d %s, limit %d", counts[kind], kind, ph.Limits[kind])
			return row
		}
	}
	row.Score = max(1, ph.Variety) * variety(p, piles, "", 3)
	row.Routes = sampleRoutes(p, piles)
	for _, route := range row.Routes {
		row.Score += ph.Spacing * route.Spaced
	}
	if ph.Swaps > 0 {
		row.Score += ph.Swaps * afterSwap(p, piles)
	}
	return row
}

// Also sample paths starting with each possible Hook. A sampled score
// never proves reachability. That follows from the exit and pass rules.
func afterSwap(p *core.Pack, piles [3][]string) int {
	sum := 0
	for i, pile := range piles {
		if len(pile) < 2 {
			continue
		}
		next := piles
		a := slices.Clone(pile)
		a[0], a[1] = a[1], a[0]
		next[i] = a
		sum += variety(p, next, "", 3)
	}
	return sum
}
