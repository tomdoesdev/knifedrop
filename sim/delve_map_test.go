package sim

import (
	"slices"
	"testing"

	"knifedrop/internal/check"
)

// Every map can be crossed, whichever way you go. Whatever numbers a dungeon has in Lua, every way
// through passes as many elites and camps as they say.
func TestEveryMapWorks(t *testing.T) {
	cat := testCatalog()
	for _, plan := range cat.delves {
		for level := range plan.Levels {
			for seed := range uint64(300) {
				checkMap(t, seed, mapOfLevel(cat, plan.ID, level+1, seed))
			}
		}
	}
}

// The number of elites is there to be played with, so any number that fits has to work.
func TestAnyNumberOfElites(t *testing.T) {
	lib := withContent(t, "")
	plan, _ := lib.FindDelve("debug_dungeon")
	i := slices.IndexFunc(lib.delves, func(p DelvePlan) bool { return p.ID == plan.ID })
	was := lib.delves[i].Levels
	for elites := range was[0].Map.Steps - was[0].Map.Fights - was[0].Map.Camps + 1 {
		lib.delves[i].Levels = slices.Clone(was)
		lib.delves[i].Levels[0].Map.Elites = elites
		for seed := range uint64(50) {
			checkMap(t, seed, mapOfLevel(lib, plan.ID, 1, seed))
		}
	}
}

func mapOfLevel(cat *Catalog, id string, level int, seed uint64) *Delve {
	d := &Delve{Catalog: cat, ID: id, Level: level}
	newDelver(&Person{Catalog: cat, Class: "debug_first"}, d, seed).drawMap()
	return d
}

func checkMap(t *testing.T, seed uint64, d *Delve) {
	t.Helper()
	plan := d.Plan().Levels[d.Level-1].Map
	reached := map[int]bool{wayIn: true}
	for i, s := range d.Stops {
		check.FatalIf(t, !reached[i] || (len(s.Paths) == 0) != s.Kind(d.Catalog).Down, "seed %d: stop %d is a dead end, or can't be reached: %+v", seed, i, d.Stops)
		checkPaths(t, seed, d, s, reached)
	}
	check.FatalIf(t, d.checkMap() != nil || len(d.Stops[wayIn].Paths) < 2, "seed %d: a broken map, or no choice of where to start: %+v", seed, d.Stops)
	checkWays(t, seed, d, plan)
}

func checkWays(t *testing.T, seed uint64, d *Delve, plan MapPlan) {
	t.Helper()
	for _, way := range waysThrough(d, wayIn) {
		elites := countWhere(way, func(s Stop) bool { return s.Guard != "" })
		camps := countWhere(way, func(s Stop) bool { return s.ID == plan.Camp })
		if len(way) != plan.Steps+2 || elites != plan.Elites || camps < plan.Camps {
			t.Fatalf("seed %d: a way with %d stops, %d elites and %d camps: %+v", seed, len(way), elites, camps, way)
		}
	}
}

// checkPaths also notes where they go.
func checkPaths(t *testing.T, seed uint64, d *Delve, s Stop, reached map[int]bool) {
	t.Helper()
	for _, to := range s.Paths {
		reached[to] = true
		check.FatalIf(t, d.Stops[to].Column != s.Column+1, "seed %d: a path that shouldn't be there: to %d from %+v", seed, to, s)
	}
	for _, other := range d.Stops {
		if other.Column == s.Column && other.Lane > s.Lane && slices.Max(append(s.Paths, 0)) > slices.Min(append(slices.Clone(other.Paths), len(d.Stops))) {
			t.Fatalf("seed %d: paths from %+v and %+v cross", seed, s, other)
		}
	}
}

func waysThrough(d *Delve, from int) [][]Stop {
	s := d.Stops[from]
	if len(s.Paths) == 0 {
		return [][]Stop{{s}}
	}
	var all [][]Stop
	for _, to := range s.Paths {
		for _, rest := range waysThrough(d, to) {
			all = append(all, append([]Stop{s}, rest...))
		}
	}
	return all
}
