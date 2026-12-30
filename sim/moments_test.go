package sim

import (
	"errors"
	"slices"
	"testing"

	"knifedrop/internal/check"
)

// Reactions go in the order their effects are written in, whichever aura you had first.
func TestReactionsHappenInOrder(t *testing.T) {
	lib := withContent(t, `effect { id = "first", name = "First", text = "?", on_clear = { block(1) } }
		effect { id = "second", name = "Second", text = "?", on_clear = { heal(n) } }
		aura { id = "x", name = "X", effects = { first = true } }
		aura { id = "y", name = "Y", effects = { second = 2 } }`)
	for _, had := range [][]AuraID{{"x", "y"}, {"y", "x"}} {
		f := lib.fightWith(lib.NewEnemy("debug_ogre", 0))
		f.Health = 20
		for _, id := range had {
			f.SetAura(You, AuraStack{Aura: id, Stacks: 1})
		}
		f.happens(You, onClear, moment{})
		var did []EventKind
		for _, e := range f.takeEvents() {
			did = append(did, e.Kind)
		}
		if want := []EventKind{BlockGained, Healed}; !slices.Equal(did, want) {
			t.Errorf("having %v: got %v, want %v", had, did, want)
		}
	}
}

// Once a turn is for the whole effect, and not for each moment it reacts to.
func TestOnceATurn(t *testing.T) {
	lib := withContent(t, `effect { id = "one", name = "One", text = "?", on_clear = { block(1) }, on_chain = { block(1) }, once_a_turn = true }
		aura { id = "x", name = "X", effects = { one = true } }`)
	f := lib.fightWith(lib.NewEnemy("debug_ogre", 0))
	f.SetAura(You, AuraStack{Aura: "x", Stacks: 1})
	for turn := range 2 {
		f.happens(You, onClear, moment{})
		f.happens(You, onChain, moment{})
		g := f.Copy(0)
		if g.happens(You, onClear, moment{}); g.Block != 1 {
			t.Error("a copy forgot what's already happened")
		}
		if g.pass(t); !slices.Contains(f.once, reacted{who: You, effect: "one"}) {
			t.Error("the copy's next turn made the real fight forget")
		}
		check.ErrorIf(t, f.Block != 1, "turn %d: %d block, want it to have happened once", turn+1, f.Block)
		f.pass(t)
	}
}

// What a card does goes in the order it's written, and follows whoever it's moved.
func TestDeedsFollowWhoTheyMove(t *testing.T) {
	lib := withContent(t, `aura { id = "z", name = "Z", text = "?", on_turn = { mend(1) } }
		card { cost="1-6",id = "x", name = "X", on_use = { push(), damage(5), delay() } }
		card { cost="1-6",id = "y", name = "Y", on_use = { damage(99), sweep(1), gain("z") } }`)
	f := lib.fightWith(lib.NewEnemy("debug_ogre", 0), lib.NewEnemy("debug_ogre", 1), lib.NewEnemy("debug_ogre", 2))
	pushed := f.Enemies[0].num
	lib.cards["x"].Play(f, 0)
	if e := f.Enemies[f.enemyNumbered(pushed)]; e.At != 2 || e.Health != e.MaxHealth()-5 || e.delays != 1 {
		t.Errorf("got %+v, want the one that was pushed to be hurt and delayed", e)
	}
	lib.cards["y"].Play(f, 1)
	if len(f.Enemies) != 2 || f.Enemies[0].Health == f.Enemies[0].MaxHealth() || f.Stacks(You, "z") != 1 {
		t.Errorf("got %+v, want a sweep to reach either side of someone who's died", f.Enemies)
	}
}

// An aura can tell running out of time from its giver dying, and both from being cured.
func TestWhyAnAuraWent(t *testing.T) {
	lib := withContent(t, `aura { id = "x", name = "X", lasts = 1, ends = "death", text = "?", on_time_up = { gain("late") }, on_giver_died = { gain("alone") } }
		aura { id = "late", name = "Late", text = "?", on_turn = { mend(1) } }
		aura { id = "alone", name = "Alone", text = "?", on_turn = { mend(1) } }`)
	for name, test := range map[string]struct {
		ends        func(*Fight, Subject)
		late, alone int
	}{
		"time":  {func(f *Fight, _ Subject) { f.aurasPass() }, 1, 0},
		"giver": {func(f *Fight, _ Subject) { f.kill(1) }, 0, 1},
		"spent": {func(f *Fight, who Subject) { f.spend(who, "x", 1, true) }, 0, 0},
	} {
		f := lib.fightWith(lib.NewEnemy("debug_ogre", 0), lib.NewEnemy("debug_ogre", 1))
		who, giver := f.Enemies[0].num, f.Enemies[1].num
		f.as(source{enemy: giver}, func() { f.giveAura(who, "x", 1, Term{}) })
		if test.ends(f, who); f.Stacks(You, "late") != test.late || f.Stacks(You, "alone") != test.alone {
			t.Errorf("%s: late %d and alone %d, want %d and %d", name, f.Stacks(You, "late"), f.Stacks(You, "alone"), test.late, test.alone)
		}
	}
}

// A number can be made from the strength and the size together.
func TestMultiplyingNumbers(t *testing.T) {
	lib := withContent(t, `effect { id = "e", name = "E", text = "?", on_wait = { block(n * size), heal(2 * n) } }
		aura { id = "x", name = "X", effects = { e = 3 } }`)
	f := lib.fightWith(lib.NewEnemy("debug_ogre", 0))
	f.Health = 20
	f.SetAura(You, AuraStack{Aura: "x", Stacks: 1})
	f.happens(You, onWait, moment{size: 2})
	f.happens(You, onWait, moment{})
	check.ErrorIf(t, f.Block != 6 || f.Health != 32, "%d block and %d health, want 6 and 32", f.Block, f.Health)
}

// A move does what comes of getting past your block, and then whatever it always does.
func TestAMoveCanDoSeveralThings(t *testing.T) {
	lib := withContent(t, `card { id = "mud", name = "Mud", text = "?", clear = { cards = 1 } }
		enemy { id = "x", name = "Imp", health = 50, fixed_start = true, plan = {
			{ damage = 5, on_hurting = { add_card("mud"), mend(size) }, on_land = { summon("x"), retreat() } } } }`)
	f := lib.fightWith(lib.NewEnemy("x", 0))
	f.Enemies[0].Health = 10
	if got, want := f.Plan(f.Enemies[0]), "hits for 5, adds a Mud to your deck, heals for the damage you take, an Imp joins, then moves back"; got != want {
		t.Errorf("the plan is %q, want %q", got, want)
	}
	f.pass(t)
	if e := f.Enemies[f.enemyNumbered(1)]; e.Health != 15 || e.At == 0 || len(f.Enemies) != 2 || countOf("mud", f.Discard, f.Draw, f.Hand) != 1 {
		t.Errorf("got %+v, want it healed and further back, with someone new and a card of yours", f.Enemies)
	}
}

// How far you can move something is up to the aura, and not only whether you can.
func TestShiftingOnlySoFar(t *testing.T) {
	lib := withContent(t, `aura { id = "x", name = "X", max_stacks = 3, text = "?", before_shift = function(game, me, shift) return shift.stacks end }`)
	for reach, want := range []error{ErrNoShift, ErrNoRoom, nil} {
		f := lib.fightWith(lib.NewEnemy("debug_ogre", 0))
		f.SetAura(You, AuraStack{Aura: "x", Stacks: reach})
		f.Placed = []Placed{{Num: 1, Card: "debug_stand", At: 2}}
		if err := f.canShift(aimInput{Num: 1, Target: 4}); !errors.Is(err, want) {
			t.Errorf("moving it 2 ranks when you can move it %d: got %v, want %v", reach, err, want)
		}
	}
}

// Hovering must leave the repeat available. The first sweep can lose a
// target and still share one swing with the hit that reaches the other.
func TestRepeatSourceAndSwingIdentity(t *testing.T) {
	lib := withContent(t, `effect { id = "echo", name = "Echo", text = "?", before_repeat = function() return 1 end }
		aura { id = "double", name = "Double", ends = "attack", effects = { echo = true } }`)
	f := lib.fightWith(lib.NewEnemy("debug_ogre", 0), lib.NewEnemy("debug_ogre", 1))
	f.Enemies[0].Health = 7
	f.Hand = []Card{{ID: "debug_sweep", Num: 22}}
	f.SetAura(You, AuraStack{Aura: "double", Stacks: 1})
	card := f.Hand[0]
	for range 2 {
		check.FatalIf(t, f.RepeatSource(card) != "Double", "preview lost the repeat")
	}
	events := mustApply(t, f, Command{Kind: PlayCard, Num: f.Hand[0].Num})
	again, ok := find(events, func(e Event) bool { return e.Kind == PlayedAgain })
	check.FatalIf(t, !ok || again.Text != "Double", "wrong repeat source %q", again.Text)
	check.ErrorIf(t, f.RepeatSource(card) != "", "the play didn't spend the repeat")
	hits := collect(events, func(e Event) (Event, bool) { return e, e.Kind == EnemyHurt })
	check.FatalIf(t, len(hits) != 3, "got %d hits, want 3", len(hits))
	for i, e := range hits {
		check.ErrorIf(t, e.Swing != 1+i/2 || e.Card != card || e.Lethal != (i == 0), "unexpected hit %d: %+v", i, e)
	}
}

// A blocked contact still uses the first animation of a multi-hit attack.
func TestBlockedSwing(t *testing.T) {
	lib := withContent(t, `aura { id = "shield", name = "Shield", text = "?", before_hurt = { stop(), use_up() } }`)
	f, who := lib.ogreFight()
	f.SetAura(who, AuraStack{Aura: "shield", Stacks: 1})
	f.Hand = []Card{{ID: "debug_volley", Num: 18}}
	events := mustApply(t, f, Command{Kind: PlayCard, Num: f.Hand[0].Num})
	hits := collect(events, func(e Event) (int, bool) { return e.Swing, e.Kind == HitStopped || e.Kind == EnemyHurt })
	check.ErrorIf(t, !slices.Equal(hits, []int{1, 2, 3}), "swing numbers %v", hits)
}

// Triggering an aura inside a hit must neither advance the next swing nor
// let the caller mistake the nested reaction for a direct card action.
func TestContactAncestry(t *testing.T) {
	lib := withContent(t, `
		effect { id = "echoing", name = "Echoing", text = "?", on_hit = { gain("pulse") } }
		aura { id = "echo", name = "Echo", effects = { echoing = true } }
		aura { id = "pulse", name = "Pulse", text = "?", on_applied = { block(2) } }`)
	f := lib.workshopFight("echo")
	f.Hand = made("debug_volley")
	c := Command{Kind: PlayCard, Num: f.Hand[0].Num}
	before := f.serial
	mustPredict(t, f, c)
	check.FatalIf(t, f.serial != before, "preview consumed live action IDs")
	events := mustApply(t, f, c)
	check.FatalIf(t, len(events) < 5, "missing events %v", events)
	play, hit, gain, block, next := events[0].Action, events[1].Action, events[2].Action, events[3].Action, events[4].Action
	check.ErrorIf(t, play.Stage != Playing || play.Parent != 0 || !hit.Direct(play) || hit.Hit != 1, "bad opening %+v %+v", play, hit)
	check.ErrorIf(t, gain.Parent != hit.ID || gain.Trigger != onHit || gain.Effect != "echoing", "bad gain %+v", gain)
	check.ErrorIf(t, block.Direct(play) || block.Parent != gain.ID || block.Trigger != onApplied || block.Hit != 1, "bad reaction %+v", block)
	check.ErrorIf(t, next.Parent != play.ID || next.Hit != 2 || next.Trigger != "", "next hit inherited a reaction %+v", next)
}

// An effect's visible name comes from Lua. Reflected damage still lands
// once even if more than one aura contributes to the same hit.
func TestReturnedDamageSources(t *testing.T) {
	lib := withContent(t, `
		effect { id = "scratch", name = "Scratch", text = "?", adds = "damage_returned" }
		aura { id = "briars", name = "Briars", effects = { scratch = 2 } }
		aura { id = "quills", name = "Quills", effects = { scratch = 3 } }`)
	f := lib.workshopFight("briars", "quills")
	var trace []RuleStep
	f.TraceRules(&trace)
	events := f.pass(t)
	hit, ok := find(events, func(e Event) bool { return e.Kind == PlayerAttacked })
	check.FatalIf(t, !ok || hit.Action.Stage != Blow, "missing attack %v", events)
	hurt, ok := find(events, func(e Event) bool { return e.Kind == AuraHurt })
	check.FatalIf(t, !ok || hurt.Action.Parent != hit.Action.ID, "missing reaction %v", events)
	check.ErrorIf(t, hurt.Text != "Briars and Quills" || hurt.Amount != 5, "wrong returned damage %v", hurt)
	sources := collect(trace, func(s RuleStep) (AuraID, bool) {
		return s.Source, s.Effect == "scratch" && s.Target == hit.Who && s.Action == hit.Action
	})
	check.ErrorIf(t, !slices.Equal(sources, []AuraID{"briars", "quills"}), "returned damage traced to %v", sources)
}

// A preview asks once without paying. On commit, run exactly the first
// eligible interceptor in grant order, even if it was declared second.
func TestInterceptorPreparedOnce(t *testing.T) {
	lib := withContent(t, `effect { id = "one", name = "One", text = "?", before_hurt = { stop(), block(1) } }
		effect { id = "two", name = "Two", text = "?", before_hurt = { stop(), block(2) }, once_a_turn = true }
		aura { id = "a", name = "A", effects = { one = true } }
		aura { id = "b", name = "B", effects = { two = true } }`)
	calls := 0
	lib.listeners[beforeHurt]["b"][0].part.onlyIf = func(*Fight, Subject, moment) bool {
		calls++
		return true
	}
	f := lib.workshopFight("b", "a")
	check.FatalIf(t, !f.wouldStop(You, beforeHurt) || calls != 1 || len(f.once) > 0, "preview consumed the interceptor")
	check.FatalIf(t, !f.stopped(You, beforeHurt) || calls != 2 || f.Block != 2, "calls %d, block %d", calls, f.Block)
	check.FatalIf(t, !f.stopped(You, beforeHurt) || f.Block != 3, "spent interceptor ran again")
}

// A stopped blow never spends a modifier. The next one kills its target
// and resolves on_kill before settlement, all under the second contact.
func TestTraceHitOrder(t *testing.T) {
	lib := withContent(t, `effect { id = "screen", name = "Screen", text = "?", before_hurt = { stop() }, once_a_turn = true }
		effect { id = "aim", name = "Aim", text = "?", before_blow = function() return 2 end, once_a_turn = true }
		effect { id = "reward", name = "Reward", text = "?", on_kill = { block(5) } }
		aura { id = "trial_guard", name = "Guard", effects = { screen = true } }
		aura { id = "trial_bonus", name = "Bonus", effects = { aim = true, reward = true } }`)
	f := lib.workshopFight("trial_bonus")
	f.Hand = made("debug_volley")
	f.Enemies[0].Health = 3
	who := f.Enemies[0].num
	f.SetAura(who, AuraStack{Aura: "trial_guard", Stacks: 1})
	var trace []RuleStep
	f.TraceRules(&trace)
	c := Command{Kind: PlayCard, Num: f.Hand[0].Num}
	mustPredict(t, f, c)
	mustApply(t, f.Copy(0), c)
	check.FatalIf(t, len(trace) != 0, "forecast or fork leaked into the trial")
	events := mustApply(t, f, c)
	stages := project(trace, func(s RuleStep) string { return s.Stage })
	want := []string{"cost", "intercept", "prevented", "modifier", "outgoing", "incoming", "damage", "death", "reaction", "outcome"}
	check.FatalIf(t, !slices.Equal(stages, want), "stages %v, want %v", stages, want)
	stop, boost, reward := trace[1], trace[3], trace[8]
	check.ErrorIf(t, stop.Action.Hit != 1 || stop.Holder != who || stop.Action.Parent != trace[2].Action.ID, "wrong interceptor %+v", stop)
	check.ErrorIf(t, boost.Effect != "aim" || boost.Target != who || boost.Action.Hit != 2, "wrong modifier %+v", boost)
	block, ok := find(events, func(e Event) bool { return e.Kind == BlockGained })
	check.ErrorIf(t, !ok || reward.Action != block.Action || reward.Action.Parent != boost.Action.ID, "wrong nested reaction %+v", reward)
}
