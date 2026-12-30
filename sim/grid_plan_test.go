package sim

import (
	"slices"
	"testing"

	"knifedrop/internal/check"
)

// Whatever number a dungeon has in Lua, that's how many grids there are, and the last has what ends the level.
func TestAnyNumberOfGrids(t *testing.T) {
	cat := withContent(t, "")
	i := slices.IndexFunc(cat.delves, func(p DelvePlan) bool { return p.ID == "debug_dungeon" })
	cat.delves[i].Levels = slices.Clone(cat.delves[i].Levels)
	p := &cat.delves[i].Levels[0].Grids
	for p.Count = 1; p.Count <= 6; p.Count++ {
		grids := cat.startOn(1, DelveStart{ID: "debug_dungeon"}).Delve.Grids
		if len(grids) != p.Count || !slices.Equal(grids[p.Count-1].Ends, []DelveCardID{p.End}) {
			t.Errorf("%d grids gave %+v", p.Count, grids)
		}
	}
}

// You're told that there's someone, and how dangerous they are. Looking ahead can't give them away,
// and neither can a save.
func TestHiddenFightsStayHidden(t *testing.T) {
	r := testCatalog().hidden(t, "debug_fight", "debug_fight")
	a := r.Ahead()
	check.FatalIf(t, len(a.Clashes) != 2 || !a.Clashes[0].Hidden || len(a.Clashes[0].Enemies) != 0 || a.Clashes[0].Danger != 3, "looking ahead: %+v", a.Clashes)
	mustDo(t, r, Command{Kind: CommitLine})
	check.ErrorIf(t, r.Between() || r.Delve.Row[0].ID != "debug_pack" || r.Delve.Row[2].ID != "debug_elite", "met %v", r.Delve.Row)
	r = comeBack(t, mustSave(t, r))
	r.winFight()
	mustDo(t, r, Command{Kind: WalkOn})
	check.ErrorIf(t, r.Delve.Row[2].ID != "debug_second_elite" || r.Delve.Fought != 1, "met %v after %d fights", r.Delve.Row[2], r.Delve.Fought)
}

// The first fights are easy ones, and an elite isn't one of them.
func TestEarlyFightsAreEasy(t *testing.T) {
	r := testCatalog().hidden(t, "debug_fight")
	for i, want := range []DelveCardID{"debug_pack", "debug_pack", "debug_crowd"} {
		mustDo(t, r, Command{Kind: Cheating, Cheat: &Cheat{Do: CheatMeet, ID: "debug_fight"}})
		tough := r.Fight.Enemies[0].MaxHealth() != r.Fight.Enemies[0].kind().health
		if got := r.Delve.Row[0].ID; got != want || tough && i < 2 {
			t.Errorf("fight %d was against %s, tough: %t", i+1, got, tough)
		}
		r.winFight()
		for r.Delve.Phase == Choosing {
			mustDo(t, r, Command{Kind: PickCard})
		}
	}
}

func (cat *Catalog) hidden(t *testing.T, ids ...DelveCardID) *Run {
	t.Helper()
	start := DelveStart{ID: "debug_hidden", Exact: true, Shape: Board{1, len(ids)}, Grids: []Grid{{Ends: []DelveCardID{"debug_elite"}}}}
	for i, id := range ids {
		start.Row = append(start.Row, placed(id))
		if i > 0 {
			start.Links = append(start.Links, []int{0})
		}
	}
	r := cat.startOn(1, start)
	for i := range ids {
		mustDo(t, r, Command{Kind: SelectSlot, Place: i + 1})
	}
	return r
}
