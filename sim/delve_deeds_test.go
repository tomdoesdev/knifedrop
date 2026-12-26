package sim

import (
	"slices"
	"strings"
	"testing"
)

// inARow sets out a board that you can walk straight away.
func inARow(row ...*DelveCard) *Run {
	r, _ := NewRun(1, RunSetup{Setup: Setup{Health: 30, Deck: StartingDeck()}, Delve: DelveStart{ID: Delves()[0].ID, Exact: true, Row: row}})
	return r
}

func placed(id DelveCardID) *DelveCard { return &DelveCard{ID: id, Level: 1, Size: 1} }

// A card can do as many things as it likes, and says all of them.
func TestARowCardCanDoSeveralThings(t *testing.T) {
	withContent(t, `aura { id = "shaky", name = "Shaky", text = "?", on_turn = { mend(1) }, max_stacks = 5, ends = "level" }
		delve_card { id = "pit", name = "Pit", kind = "event", on_reach = { hurt { 2, 3, 4 }, strain { 0, 1, 1 }, gain("shaky", 2) }, on_past = { heal(1) },
			beside = { monster = { apply("shaky", 3) } } }`)
	want := "Lose 2 health. You get Shaky 2: ?, until you go down a level. Heal 1. Monsters beside it start with Shaky 3"
	if got := placed("pit").Text(); got != want {
		t.Errorf("it says %q, want %q", got, want)
	}
	r := inARow(placed("pit"), placed("rats"))
	ahead := r.Ahead()
	if ahead.Health != -1 || ahead.Strain != 0 || len(ahead.Clashes) != 1 {
		t.Fatalf("got %+v, want 1 less health and a fight", ahead)
	}
	if c := ahead.Clashes[0]; c.Auras[0][0] != (AuraStack{Aura: "shaky", Stacks: 3, From: "Pit"}) || !strings.Contains(strings.Join(c.Why, " "), "because of the Pit") {
		t.Errorf("got %+v, want the rats to be shaky", c)
	}
	mustDo(t, r, Command{Kind: WalkOn})
	mustDo(t, r, Command{Kind: WalkOn})
	if n := r.Fight.Stacks(You, "shaky"); n != 2 {
		t.Errorf("you're shaky %d times, want 2", n)
	}
	r.winFight()
	if r.delve((*delver).descend); len(r.Lasting) != 0 {
		t.Errorf("going down a level should end it: %+v", r.Lasting)
	}
}

// A lure can be worth more than one level, but nothing goes past the top.
func TestAStrongerLure(t *testing.T) {
	withContent(t, `delve_card { id = "bait", name = "Bait", kind = "tool", on = { "monster" }, while_on = { level { 1, 2, 2 } } }`)
	for level, want := range map[int]int{1: 2, 2: TopLevel, 3: TopLevel} {
		c := placed("rats")
		c.Own, c.Tools = c.Level, []*DelveCard{{ID: "bait", Level: level}}
		if c.relevel(); c.Level != want {
			t.Errorf("bait at level %d makes it level %d, want %d", level, c.Level, want)
		}
	}
	if got := (&DelveCard{ID: "bait", Level: 2}).Text(); got != "Makes a card 2 levels higher" {
		t.Errorf("it says %q", got)
	}
}

// A tool decides for itself how many of it fit, as long as there's room.
func TestHowManyFit(t *testing.T) {
	withContent(t, `delve_card { id = "pin", name = "Pin", kind = "tool", on = { "monster" }, on_past = { heal(1) }, fits = function(already) return already < 2 end }`)
	rats := &DelveCard{ID: "rats", Level: TopLevel}
	for already, want := range []bool{true, true, false} {
		if got := CanStack(placed("pin"), rats); got != want {
			t.Errorf("with %d on it, another fits: %v, want %v", already, got, want)
		}
		rats.Tools = append(rats.Tools, placed("pin"))
	}
	rats.Tools = []*DelveCard{placed("rope")}
	if CanStack(placed("rope"), rats) || !slices.Contains(rats.Kind().Tags, "undead") && CanStack(placed("holy"), rats) {
		t.Error("a second Rope fits, or a Holy Symbol on rats")
	}
}
