package dungeon

import (
	"errors"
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
// Failure is distinct from the impossible recipes rejected during validation.
func Compare(p *core.Pack, ph core.Phase, rng luck.Source) ([3][]string, []Assessment, error) {
	var best [3][]string
	winner := -1
	rows := make([]Assessment, 12)
	for i := range rows {
		piles := candidate(p, ph, rng, i)
		row := assess(p, ph, piles)
		rows[i] = row
		if row.Rejection != "" {
			continue
		}
		if winner < 0 || row.Score > rows[winner].Score {
			winner, best = i, piles
		}
	}
	if winner < 0 {
		return best, rows, errors.New("no valid deal in 12 attempts: " + rows[0].Rejection)
	}
	rows[winner].Selected = true
	return best, rows, nil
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
