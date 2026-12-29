package sim

import (
	"reflect"
	"slices"
	"testing"

	"knifedrop/internal/check"
)

// Every experiment uses isolated cards and effects. Neither the contents
// of a class's current deck nor the names of its attacks are fixtures.
func (cat *Catalog) workshopFight(auras ...AuraID) *Fight {
	f, _ := cat.NewFight(7, Setup{Health: 50, MaxHealth: 50, Deck: slices.Repeat([]CardID{"debug_tap"}, 5)}, []Enemy{cat.NewEnemy("debug_target", 0)})
	for _, a := range auras {
		f.SetAura(You, AuraStack{Aura: a, Stacks: 1})
	}
	return f
}

func TestRealPlayHistory(t *testing.T) {
	f := testCatalog().workshopFight("debug_crescendo", "debug_saving")
	f.startChains()
	f.Hand = made("debug_tap", "debug_tap", "debug_tap", "debug_volley", "debug_tap")
	for i, want := range []int{3, 4, 5, 3, 3} {
		checkNextPlay(t, f, want, []int{2, 1, 1, 2, 2}[i])
	}
	if f.Facts().Hits != 7 || f.Facts().Plays != 5 || f.history.plays.attacks != 5 {
		t.Fatal(f.Facts())
	}
}

func checkNextPlay(t *testing.T, f *Fight, damage, cost int) {
	t.Helper()
	c := f.Hand[0]
	before := f.history.copy()
	if _, err := f.Apply(Command{Kind: PlayCard, Num: -1}); err == nil {
		t.Fatal("invalid play accepted")
	}
	for range 2 {
		if f.Cost(c) != cost || f.forecastLosses(c, 0)[0] != damage {
			t.Fatalf("%s preview got cost %d damage %d", c, f.Cost(c), f.forecastLosses(c, 0)[0])
		}
	}
	check.FatalIf(t, !reflect.DeepEqual(f.history, before), "preview or rejected command changed history")
	hp := f.Enemies[0].Health
	mustApply(t, f, Command{Kind: PlayCard, Num: f.Hand[0].Num})
	check.FatalIf(t, hp-f.Enemies[0].Health != damage, "different result when played")
}

// Compare attack resolution against the existing hook rather than assuming
// repeats behave like additional plays or like individual hits.
func TestGuardParity(t *testing.T) {
	for _, start := range []int{0, 8} {
		for _, id := range []CardID{"debug_pause", "debug_volley", "debug_tap"} {
			old := guardResult(t, "debug_guard_control", id, start)
			now := guardResult(t, "debug_guard", id, start)
			check.ErrorIf(t, old != now, "%s at %d got %v want %v", id, start, now, old)
		}
	}
}

func guardResult(t *testing.T, a AuraID, id CardID, start int) [7]int {
	t.Helper()
	f := testCatalog().workshopFight(a)
	f.Hand = made(id)
	f.Exertion = start
	mustApply(t, f, Command{Kind: PlayCard, Num: f.Hand[0].Num})
	got := [7]int{f.Health, f.Enemies[0].Health, f.Exertion, f.Round, f.Stacks(You, "protection"), f.history.total.Hits}
	if f.Round == 1 {
		mustApply(t, f, Command{Kind: EndTurn})
		got[6] = f.Health
	}
	check.FatalIf(t, f.Stacks(You, "protection") != 0 || f.history.total.Plays != 1, "expired protection or repeat counted as a play")
	return got
}

func TestFirstHitAndActivation(t *testing.T) {
	cat := testCatalog()
	f := cat.workshopFight("debug_first_blow")
	f.Hand = made("debug_volley", "debug_volley")
	for range 2 {
		checkNextPlay(t, f, 4, 2)
	}
	s := Setup{Health: 50, MaxHealth: 50, Deck: testDeck(), Equipped: []CardID{"debug_sleeved", "debug_sleeved", "debug_jacket"}}
	f, _ = cat.NewFight(1, s, []Enemy{cat.NewEnemy("debug_target", 0)})
	mustApply(t, f, Command{Kind: Activate, Num: f.Equipped[0].Num})
	if f.Block != 3 || f.Facts().Plays != 0 {
		t.Fatal("activation triggered another copy", f.Block)
	}
	if _, err := f.Apply(Command{Kind: Activate, Num: f.Equipped[1].Num}); err == nil || f.Block != 3 {
		t.Fatal("a rejected activation changed the fight")
	}
}

func TestHealthFacts(t *testing.T) {
	cat := testCatalog()
	f := cat.workshopFight()
	f.Block = 3
	f.hurtPlayer(f.Enemies[0], Sum{{N: 8}}, 0, Physical)
	f.heal(2)
	if got := f.Facts(); got.Lost != 5 || got.Healed != 2 || f.Health != 47 {
		t.Fatal(got)
	}
	first := f.Enemies[0].num
	second := f.addEnemy(cat.NewEnemy("debug_target", 1)).num
	f.damage(0, 8, Physical)
	f.swapInto(0, 1)
	f.hurt(second, 3, TrueDamage)
	f.mend(second, 2)
	f.Enemies[f.enemyNumbered(first)].Health = 2
	f.damage(1, 10, Physical)
	got := f.Facts()
	if got.targets[first] != 10 || got.targets[second] != 3 || got.EnemyLost != 13 || got.EnemyHealed != 2 {
		t.Fatal(got)
	}
}

func TestRuleMemorySurvivesSave(t *testing.T) {
	r := testCatalog().twoFights(9, Setup{Health: 50, MaxHealth: 50, Deck: slices.Repeat([]CardID{"debug_tap"}, 5), Lasting: []Lasting{ForTheRun("debug_bank"), ForTheRun("debug_reserve")}})
	if _, err := r.Apply(Command{Kind: PlayCard, Num: r.Fight.Hand[0].Num}); err != nil {
		t.Fatal(err)
	}
	check.FatalIf(t, len(r.Fight.history.pending) != 1, "no queued reaction")
	restored := comeBack(t, mustSave(t, r))
	check.FatalIf(t, !reflect.DeepEqual(r.Fight.history, restored.Fight.history), "save lost a pending reward")
	doBoth(t, 9, r, restored, Command{Kind: EndTurn})
	payment, ok := find(restored.Fight.log, func(e Event) bool { return e.Kind == BlockGained })
	check.FatalIf(t, !ok || payment.Action.Effect != "debug_bank" || payment.Action.Trigger != onPlay, "lost deferred source %+v", payment.Action)
	check.FatalIf(t, r.Fight.Block != 1 || r.Fight.Stacks(You, "protection") != 2 || len(r.Fight.history.pending) != 0, "wrong delayed payment")
}

func TestInvalidRules(t *testing.T) {
	base := Rule{When: beforeCost, Do: "discount", Formula: Formula{Value: "same", Times: 1, Divide: 1, Cap: 10}}
	for _, change := range []func(*Rule){
		func(r *Rule) { r.Value = "target_loss" }, func(r *Rule) { r.Divide = 0 }, func(r *Rule) { r.Delay = "next" },
		func(r *Rule) { r.Do = "block" }, func(r *Rule) { r.Value = "draw_order" }, func(r *Rule) { r.Minimum = 20 },
	} {
		r := base
		change(&r)
		check.ErrorIf(t, r.Validate() == nil, "accepted %+v", r)
	}
}

// Keep script-only hooks explicit. Every advertised input must be readable,
// including in a newly started fight without a previous action.
func TestRuleCatalog(t *testing.T) {
	f := testCatalog().workshopFight()
	triggers := RuleTriggers()
	seen := map[When]bool{}
	for _, tr := range triggers {
		seen[tr.When] = true
		for _, key := range tr.Values {
			f.ruleValue(key, moment{candidate: f.Hand[0]})
		}
	}
	all := slices.Concat(asked, stoppable)
	for _, m := range moments {
		all = append(all, m.when)
	}
	for _, w := range all {
		check.ErrorIf(t, seen[w] == (scriptOnly(w) != ""), "missing or ambiguous support for %s", w)
	}
}

// Winded is a real turn for expiry. Only a playable delivery waits through it.
func TestDelayedBoundaries(t *testing.T) {
	f := testCatalog().workshopFight("debug_bank")
	mustApply(t, f, Command{Kind: PlayCard, Num: f.Hand[0].Num})
	r := Rule{Do: "block", Formula: Formula{Value: "one", Times: 3, Divide: 1, Cap: 3}, Delay: "playable"}
	r.react(f, You, moment{})
	f.Winded = true
	f.startTurn(nil)
	if f.Block != 1 || len(f.history.pending) != 1 {
		t.Fatal("winded", f.Block, f.history.pending)
	}
	mustApply(t, f, Command{Kind: EndTurn})
	if f.Block != 3 || len(f.history.pending) != 0 {
		t.Fatal("playable", f.Block, f.history.pending)
	}
}

func TestDelayedSourceAndTarget(t *testing.T) {
	cat := testCatalog()
	f := cat.workshopFight("debug_bank")
	mustApply(t, f, Command{Kind: PlayCard, Num: f.Hand[0].Num})
	f.spend(You, "debug_bank", 1, false)
	check.FatalIf(t, len(f.history.pending) != 0, "removed source still paying")
	r := Rule{Do: "apply", Aura: "protection", Turns: 1, Formula: Formula{Value: "one", Times: 1, Divide: 1, Cap: 1}, Delay: "next"}
	r.react(f, You, f.about(f.Enemies[0].num, 0))
	second := f.addEnemy(cat.NewEnemy("debug_target", 1)).num
	f.swapInto(0, 1)
	f.damage(1, 200, Physical)
	mustApply(t, f, Command{Kind: EndTurn})
	check.FatalIf(t, f.Stacks(second, "protection") != 0, "reward moved to a replacement")
}

// Losing a target must not reset the count of manual plays, even if the
// card kills on its first resolution and has no second enemy to hit.
func TestGuardOnLethalRepeat(t *testing.T) {
	for _, a := range []AuraID{"debug_guard", "debug_guard_control"} {
		f := testCatalog().workshopFight(a)
		f.Enemies[0].Health = 2
		f.Exertion = 8
		mustApply(t, f, Command{Kind: PlayCard, Num: f.Hand[0].Num})
		if f.Outcome != Won || f.history.total.Plays != 1 || f.history.total.EnemyLost != 2 || f.Stacks(You, "protection") != 1 {
			t.Errorf("%s on kill: %v, %+v, %d protection", a, f.Outcome, f.Facts(), f.Stacks(You, "protection"))
		}
	}
}

func TestRepeatAndCopyHistory(t *testing.T) {
	cat := testCatalog()
	f := cat.workshopFight("debug_first_blow")
	f.Exertion = 8
	mustApply(t, f, Command{Kind: PlayCard, Num: f.Hand[0].Num})
	if f.Enemies[0].Health != 93 || f.history.total.Hits != 2 || f.history.total.Plays != 1 {
		t.Fatal("first blow bonus repeated", f.history.total)
	}
	f = cat.workshopFight()
	c := f.Hand[0]
	mustApply(t, f, Command{Kind: PlayCard, Num: f.Hand[0].Num})
	if f.ruleValue("same_copy", moment{candidate: c}) != 1 || f.ruleValue("same_copy", moment{candidate: f.Hand[0]}) != 0 {
		t.Fatal("different physical copies were treated as one")
	}
}

func BenchmarkRuleForecast(b *testing.B) {
	for _, tc := range []struct {
		name  string
		auras []AuraID
	}{
		{"base", nil},
		{"withRules", []AuraID{"debug_guard", "debug_crescendo", "debug_saving", "debug_bank", "debug_first_blow", "debug_reserve"}},
	} {
		b.Run(tc.name, func(b *testing.B) {
			f := testCatalog().workshopFight(tc.auras...)
			if _, err := f.Apply(Command{Kind: PlayCard, Num: f.Hand[0].Num}); err != nil {
				b.Fatal(err)
			}
			for b.Loop() {
				f.forecastLosses(f.Hand[0], 0)
			}
		})
	}
}
