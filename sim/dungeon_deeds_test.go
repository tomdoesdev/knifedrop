package sim

import (
	"testing"

	"knifedrop/internal/check"
)

// A card can do as many things as it likes, and says all of them.
func TestARowCardCanDoSeveralThings(t *testing.T) {
	lib := withContent(t, `aura { id = "shaky", name = "Shaky", text = "?", on_turn = { mend(1) }, max_stacks = 5, ends = "level" }
		delve_card { id = "pit", name = "Pit", kind = "event", on_reach = { hurt { 2, 3, 4 }, threat { 0, 1, 1 }, gain("shaky", 2) }, on_past = { heal(1) } }`)
	want := "Lose 2 health. You get Shaky 2: ?, until you go down a level. Heal 1 health"
	if got := placed("pit").Text(lib); got != want {
		t.Errorf("it says %q, want %q", got, want)
	}
	r, _ := lib.NewRun(1, RunSetup{Setup: Setup{Health: 20, MaxHealth: 50, Deck: testDeck()}, Delve: DelveStart{ID: "debug_short", Piles: [3][]*DelveCard{{placed("pit"), placed("debug_pack")}}}})
	mustDo(t, r, stackMove(r, 1, UseStack))
	check.ErrorIf(t, r.Health != 19, "you have %d health, want 1 less", r.Health)
	mustDo(t, r, stackMove(r, 1, UseStack))
	if n := r.Fight.Stacks(You, "shaky"); n != 2 {
		t.Errorf("you're shaky %d times, want 2", n)
	}
	r.winFight()
	if mustDo(t, r, Command{Kind: LeaveStop}); r.Delve.Level != 2 || len(r.Lasting) != 0 {
		t.Errorf("going down a level should end it: %+v", r.Lasting)
	}
}
