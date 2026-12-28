package sim

import (
	"testing"

	"knifedrop/internal/check"
)

func placed(id DelveCardID) *DelveCard { return &DelveCard{ID: id, Level: 1} }

// A card can do as many things as it likes, and says all of them.
func TestARowCardCanDoSeveralThings(t *testing.T) {
	lib := withContent(t, `aura { id = "shaky", name = "Shaky", text = "?", on_turn = { mend(1) }, max_stacks = 5, ends = "level" }
		delve_card { id = "pit", name = "Pit", kind = "event", on_reach = { hurt { 2, 3, 4 }, strain { 0, 1, 1 }, gain("shaky", 2) }, on_past = { heal(1) } }`)
	want := "Lose 2 health. You get Shaky 2: ?, until you go down a level. Heal 1 health"
	if got := placed("pit").Text(lib); got != want {
		t.Errorf("it says %q, want %q", got, want)
	}
	r := lib.singleFile(t, "pit", "rats")
	ahead := r.Ahead()
	check.FatalIf(t, ahead.Health != -1 || ahead.Strain != 0 || len(ahead.Clashes) != 1, "got %+v, want 1 less health and a fight", ahead)
	mustDo(t, r, Command{Kind: CommitLine})
	mustDo(t, r, Command{Kind: WalkOn})
	if n := r.Fight.Stacks(You, "shaky"); n != 2 {
		t.Errorf("you're shaky %d times, want 2", n)
	}
	r.winFight()
	if r.delve((*delver).descend); len(r.Lasting) != 0 {
		t.Errorf("going down a level should end it: %+v", r.Lasting)
	}
}
