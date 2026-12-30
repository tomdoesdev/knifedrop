package sim

import (
	"slices"
	"testing"

	"knifedrop/internal/check"
)

// looting is someone who's just found some equipment, with a few pieces of their own.
func looting(t *testing.T, seed uint64, deck ...CardID) *delver {
	t.Helper()
	r, _ := testCatalog().NewRun(seed, RunSetup{Setup: Setup{Deck: append([]CardID{"debug_hit"}, deck...), Health: StartingHealth}, Delve: DelveStart{ID: "debug_dungeon"}})
	return newDelver(r.Person, r.Delve, seed)
}

func TestHowOftenAFindHasACopy(t *testing.T) {
	const tries = 2000
	for _, owned := range []int{0, 50, 100} {
		v, copies := looting(t, 1, "debug_shield", "debug_hook"), 0
		for range tries {
			copies += copiesIn(t, v, v.pieces(3, owned))
		}
		if percent := 100 * copies / tries; percent < owned-4 || percent > owned+4 {
			t.Errorf("a copy turned up in %d%% of finds, not %d%%", percent, owned)
		}
	}
}

func copiesIn(t *testing.T, v *delver, found []CardID) int {
	t.Helper()
	mine := countWhere(found, func(id CardID) bool { return v.piece(id) >= 0 })
	if different := slices.Compact(slices.Sorted(slices.Values(found))); mine > 1 || len(different) != 3 {
		t.Fatalf("want 3 different pieces, and at most 1 copy: %v", found)
	}
	return mine
}

// Nothing offers you a copy that you couldn't use. If you got one anyway, it still wouldn't be wasted.
func TestACopyYouCantUseIsWorthMemories(t *testing.T) {
	v := looting(t, 1, slices.Repeat([]CardID{"debug_shield"}, 6)...)
	loot := v.Delve.Plan().Loot
	if v.keep("debug_shield"); v.Memories != loot.Salvage || v.SparesOf("debug_shield") != 5 {
		t.Errorf("got %d memories and %d spares", v.Memories, v.SparesOf("debug_shield"))
	}
}

func TestBrokenSpares(t *testing.T) {
	for name, you := range map[string]Person{
		"2 copies in your deck":     {Cards: []Card{{ID: "debug_shield", Num: 1}, {ID: "debug_shield", Num: 2}}},
		"a spare without its piece": {Spares: []CardID{"debug_shield"}},
		"a spare that isn't real":   {Spares: []CardID{"patio"}},
	} {
		you.Catalog = testCatalog()
		check.ErrorIf(t, you.checkSpares() == nil, "a save with %s should be refused", name)
	}
}
