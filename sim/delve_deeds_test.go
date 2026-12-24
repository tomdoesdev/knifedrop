package sim

import (
	"slices"
	"strings"
	"testing"
)

// inARow sets out a row that you can walk straight away.
func inARow(row ...*DelveCard) *Run {
	r, _ := NewRun(1, RunSetup{Setup: Setup{Health: 30, Deck: StartingDeck()}, Delve: DelveStart{ID: Delves()[0].ID, Exact: true, Row: row}})
	return r
}

func placed(id DelveCardID) *DelveCard { return &DelveCard{ID: id, Level: 1, Size: 1} }

// A card can do as many things as it likes, and says all of them.
func TestARowCardCanDoSeveralThings(t *testing.T) {
	withContent(t, `aura { id = "shaky", name = "Shaky", text = "?", on_turn = { mend(1) }, max_stacks = 5 }
		delve_card { id = "pit", name = "Pit", kind = "obstacle", on_reach = { hurt { 2, 3, 4 }, strain { 0, 1, 1 }, gain("shaky", 2) }, on_past = { heal(1) },
			beside = { monster = { apply("shaky", 3), disturb() } } }`)
	want := "Lose 2 health. You start your next fight this round shaky (2). Heal 1. Monsters beside it start shaky (3). Monsters beside it are a level higher"
	if got := placed("pit").Text(); got != want {
		t.Errorf("it says %q, want %q", got, want)
	}
	r := inARow(placed("pit"), placed("rats"))
	ahead := r.Ahead()
	if ahead.Health != -1 || ahead.Strain != 0 || len(ahead.Clashes) != 1 {
		t.Fatalf("got %+v, want 1 less health and a fight", ahead)
	}
	c := ahead.Clashes[0]
	yours := []AuraStack{{"shaky", 1}, {"shaky", 1}}
	if !slices.Equal(c.Yours, yours) || c.Auras[0][0] != (AuraStack{"shaky", 3}) || !strings.Contains(strings.Join(c.Why, " "), "a level higher") {
		t.Errorf("got %+v, want everyone to be shaky, and the rats a level higher", c)
	}
	mustDo(t, r, Command{Kind: WalkOn})
	mustDo(t, r, Command{Kind: WalkOn})
	if n := r.Fight.Stacks(You, "shaky"); n != 2 {
		t.Errorf("you're shaky %d times, want 2", n)
	}
}

// A list can be about a kind, a tag, or one card, and counts everything that matches.
func TestForEachNeighbour(t *testing.T) {
	withContent(t, `delve_card { id = "nest", name = "Nest", kind = "event", for_each_beside = { nest = { heal(1) }, fire = { heal(2) }, obstacle = { heal(4) } } }`)
	if got, want := placed("nest").Text(), "2 more for each fire beside it. 1 more for each other Nest beside it. 4 more for each obstacle beside it"; got != want {
		t.Errorf("it says %q, want %q", got, want)
	}
	if got := healedBy(t, inARow(placed("nest"), placed("nest"), placed("firetrap"))); got != 1+7 {
		t.Errorf("healed %d, want 1 from the first, and 7 from the one beside a fire", got)
	}
}

// A Camping Kit counts every fire that's still lit, even from the far side of a map.
func TestAKitCountsFires(t *testing.T) {
	for name, test := range map[string]struct {
		row  []*DelveCard
		want int
	}{
		"none":        {[]*DelveCard{placed("kit")}, 4},
		"two":         {[]*DelveCard{placed("scorched"), placed("kit"), placed("firetrap")}, 16},
		"past a map":  {[]*DelveCard{placed("scorched"), placed("kit"), placed("map"), placed("firetrap")}, 16},
		"one put out": {[]*DelveCard{placed("flood"), placed("scorched"), placed("kit"), placed("firetrap")}, 10},
	} {
		if got := healedBy(t, inARow(test.row...)); got != test.want {
			t.Errorf("%s: healed %d, want %d", name, got, test.want)
		}
	}
}

// healedBy is how much you heal by walking the row.
func healedBy(t *testing.T, r *Run) int {
	t.Helper()
	r.Health = 15
	healed := 0
	for r.Delve.Round == 1 && r.Delve.Phase != Routing {
		healed += amountOf(Healed, mustDo(t, r, r.goOn()))
	}
	return healed
}

// goOn is the next step along the row, without taking any cards you're offered.
func (r *Run) goOn() Command {
	if r.Delve.Phase == Choosing {
		return Command{Kind: PickCard}
	}
	return Command{Kind: WalkOn}
}

func amountOf(kind EventKind, events []Event) int {
	n := 0
	for _, e := range events {
		if e.Kind == kind {
			n += e.Amount
		}
	}
	return n
}

// Being quiet, or being put out, matters just as much once you're past something.
func TestPassingQuietly(t *testing.T) {
	withContent(t, `delve_card { id = "alarm", name = "Alarm", kind = "obstacle", tags = { "lock" }, on_past = { threat(5) } }
		delve_card { id = "embers", name = "Embers", kind = "obstacle", tags = { "fire" }, on_past = { hurt(5) } }`)
	for name, test := range map[string]struct {
		row            []*DelveCard
		tools          []*DelveCard // on the first of them
		health, threat int
	}{
		"loud":    {[]*DelveCard{placed("alarm")}, nil, 0, 5},
		"quiet":   {[]*DelveCard{placed("alarm")}, []*DelveCard{placed("picks")}, 0, 0},
		"lit":     {[]*DelveCard{placed("embers")}, nil, -5, 0},
		"put out": {[]*DelveCard{placed("embers"), placed("flood")}, nil, 0, 0},
	} {
		r := inARow(test.row...)
		r.Delve.Row[0].Tools = test.tools
		if a := r.Ahead(); a.Health != test.health || a.Threat != test.threat {
			t.Errorf("%s: %d health and %d threat, want %d and %d", name, a.Health, a.Threat, test.health, test.threat)
		}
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
