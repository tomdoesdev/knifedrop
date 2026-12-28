package sim

import (
	"reflect"
	"slices"
	"testing"
)

// Drawing from a reshuffle is predictable if every remaining card is drawn.
// Looking must never shuffle the real discard or advance the real fight.
func TestKnownDrawFromDiscard(t *testing.T) {
	cat := testCatalog()
	f := cat.fightWith(cat.NewEnemy("debug_rat", 0))
	all := made("debug_draw", "debug_hit", "debug_unplayable")
	f.Hand, f.Draw, f.Discard = all[:1:1], all[1:2:2], all[2:]
	f.Exertion = 6
	cmd := Command{Kind: PlayCard, Num: all[0].Num}
	p := mustPredict(t, f, cmd).Then
	if p.Turn == nil || p.Next == nil || p.Uncertain || len(f.Discard) != 1 || len(f.Draw) != 1 {
		t.Fatalf("drawing the remaining two cards: %+v", p)
	}
	before := f.Health
	mustApply(t, f, cmd)
	mustApply(t, f, Command{Kind: EndTurn})
	if p.Turn.Loses != before-f.Health || p.Next.Used != f.Exertion {
		t.Fatalf("predicted loss %d, exertion %d; got %d and %d", p.Turn.Loses, p.Next.Used, before-f.Health, f.Exertion)
	}
}

// An unresolved draw must neither leak the top card nor invent an exact bar.
func TestHiddenDrawHasNoInventedOutcome(t *testing.T) {
	cat := testCatalog()
	f := cat.fightWith(cat.NewEnemy("debug_rat", 0))
	all := made("debug_draw", "debug_hit", "debug_block", "debug_unplayable")
	f.Hand, f.Draw = all[:1:1], all[1:]
	cmd := Command{Kind: PlayCard, Num: all[0].Num}
	p := mustPredict(t, f, cmd)
	slices.Reverse(f.Draw)
	q := mustPredict(t, f.Visible(), cmd)
	if !p.Then.Uncertain || p.Then.Turn != nil || p.Then.Next != nil || !reflect.DeepEqual(p, q) {
		t.Fatalf("partial draw depends on hidden order: %+v vs %+v", p, q)
	}
	// Different ordinary cards all give the same breath when discarded.
	f.Draw[0].ID = "debug_block"
	if got := mustPredict(t, f, cmd).Then; got.Uncertain || got.Next == nil {
		t.Fatalf("ordinary cards should have a known outcome: %+v", got)
	}
}

// Once a copy leaves the pile the repeated effect has no remaining target.
// Even an identical spare must be left alone.
func TestRepeatedFindKeepsItsOriginalTarget(t *testing.T) {
	cat := withContent(t, `card {id="debug_find_once",name="Test",cost=1,choose={find=1,heal=2}}`)
	f := cat.fightWith(cat.NewEnemy("debug_rat", 0))
	cards := made("debug_find_once", "debug_hit", "debug_hit")
	f.Hand, f.Draw = cards[:1:1], cards[1:]
	f.Exertion = 9
	cmd := Command{Kind: PlayCard, Num: cards[0].Num, Way: Find, Find: []int{cards[2].Num}}
	p := mustPredict(t, f, cmd)
	events := mustApply(t, f, cmd)
	if countWhere(events, func(e Event) bool { return e.Kind == CardFound }) != 1 || p.Then.Next == nil || p.Then.Next.Used != f.Exertion {
		t.Fatal("repeated find took a second card or disagreed with the preview")
	}
}

// Legal and the resolver must support the same Lua costs. Exercise every
// generated move, including the attacks-only payment, on an independent copy.
func TestLegalChoicesMatchLuaCosts(t *testing.T) {
	cat := withContent(t, `card {id="debug_clear_three",name="Clear",text="Discard three.",clear={attacks=3}}`)
	f, _ := cat.ogreFight()
	f.Hand = made("debug_clear_three", "debug_hit", "debug_hit", "debug_hit", "debug_block")
	var clears int
	for _, cmd := range f.Legal() {
		g := f.Copy(1)
		mustPredict(t, g, cmd)
		mustApply(t, g, cmd)
		if cmd.Kind != ClearCard {
			continue
		}
		clears++
		if len(g.Hand) != 1 || g.Hand[0].ID != "debug_block" {
			t.Fatalf("wrong payment: %+v", cmd)
		}
	}
	if clears != 1 {
		t.Fatalf("got %d payments, want exactly one", clears)
	}
}

// Check every choice at a decision point, including moves a random bot rarely
// takes. Play out the turn independently with a different shuffle stream.
func TestEveryLegalMoveKeepsItsForecast(t *testing.T) {
	for seed := range uint64(24) {
		f := anyFight(seed)
		for step := 0; step < 12 && f.Outcome == Ongoing; step++ {
			choices := f.Legal()
			for _, c := range choices {
				checkForecast(t, f, c, seed)
			}
			mustApply(t, f, choices[(int(seed)+step)%len(choices)])
		}
	}
}

// An exact prediction covers both the move and passing afterwards. If the
// move already ended the turn, there must be no second enemy response.
func checkForecast(t *testing.T, f *Fight, c Command, seed uint64) {
	t.Helper()
	g := f.Copy(seed + 1)
	then := mustPredict(t, f, c).Then
	mustApply(t, g, c)
	if g.Round == f.Round && g.Outcome == Ongoing {
		mustApply(t, g, Command{Kind: EndTurn})
	}
	if then.Uncertain {
		return
	}
	if then.Turn == nil || then.Turn.Dies != (g.Outcome == Lost) || then.Turn.Loses != max(0, f.Health-g.Health) || !reflect.DeepEqual(then.Next, g.barNow()) {
		t.Fatalf("seed %d round %d move %+v predicted %+v bar %+v, got %v loss %d bar %+v", seed, f.Round, c, then.Turn, then.Next, g.Outcome, f.Health-g.Health, g.barNow())
	}
}
