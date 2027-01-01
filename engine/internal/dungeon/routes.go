package dungeon

import (
	"fmt"

	core "knifedrop/content"
)

// Route is author evidence only. It includes concealed outcomes from a
// candidate deal. Paths consume rooms or pass services and assume victories.
// Each step shortens one pile, so even large authored phases terminate.
type Route struct {
	Policy string
	Picks  []string
	Spaced int
}

// Try holding each pair of piles, rotating across all three and keeping
// shops available. These samples inform a preference, never an exit guarantee.
func sampleRoutes(p *core.Pack, piles [3][]string) []Route {
	var routes []Route
	for i := range piles {
		routes = append(routes, walk(p, piles, fmt.Sprintf("Prefer stack %d", i+1), i, false, false))
	}
	return append(routes, walk(p, piles, "Rotate", 0, true, false), walk(p, piles, "Keep shops", 0, true, true))
}

func walk(p *core.Pack, piles [3][]string, policy string, first int, rotate, hold bool) Route {
	r := Route{Policy: policy}
	seen := map[string]bool{}
	previous := ""
	for {
		index := pickPile(p, piles, first, hold)
		if index < 0 {
			return r
		}
		key := piles[index][0]
		r.Picks = append(r.Picks, fmt.Sprintf("%d %s", index+1, key))
		room := p.Rooms[key]
		if core.KindOf(room.Kind).Exit {
			return r
		}
		previous = r.note(room, previous, seen)
		piles[index] = piles[index][1:]
		if rotate {
			first = (index + 1) % len(piles)
		}
	}
}

// Count a familiar fight only after a different opponent intervenes.
func (r *Route) note(room core.Room, previous string, seen map[string]bool) string {
	if room.Kind != "fight" {
		return previous
	}
	if seen[room.Encounter] && room.Encounter != previous {
		r.Spaced++
	}
	seen[room.Encounter] = true
	return room.Encounter
}

// Holding a service advances a different pile. Passing it is the fallback
// if there are no other options left.
func pickPile(p *core.Pack, piles [3][]string, first int, hold bool) int {
	fallback := -1
	for step := range piles {
		i := (first + step) % len(piles)
		if len(piles[i]) == 0 {
			continue
		}
		if hold && p.Rooms[piles[i][0]].Kind == "shop" {
			fallback = i
			continue
		}
		return i
	}
	return fallback
}
