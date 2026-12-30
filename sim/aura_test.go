package sim

import (
	"math/rand/v2"
	"reflect"
	"slices"
	"strings"
	"testing"

	"knifedrop/internal/check"
)

func (cat *Catalog) ogreFight() (*Fight, Subject) {
	f := cat.fightWith(cat.NewEnemy("debug_ogre", 0))
	return f, f.Enemies[0].num
}

func TestSourcesAreKeptApart(t *testing.T) {
	f, ogre := testCatalog().ogreFight()
	next := Term{Until: untilHit}
	f.put(ogre, "vulnerability", source{name: "bash"}, 3, next)
	f.put(ogre, "vulnerability", source{name: "debug_small_stun_hit"}, 2, next)
	f.put(ogre, "vulnerability", source{name: "watched"}, 1, Term{})
	if on := f.Auras(ogre); len(on) != 1 || on[0].Stacks != 6 || len(on[0].Parts) != 3 {
		t.Errorf("three sources show %+v, want one aura with 6 stacks", on)
	}
	for hit, want := range []int{12, 7, 7} { // the first hit uses up both of the ones that wait for it
		before := f.Enemies[0].Health
		f.damage(0, 6, Physical)
		if got := before - f.Enemies[0].Health; got != want {
			t.Errorf("hit %d did %d damage, want %d", hit+1, got, want)
		}
	}
}

func TestTheSameSourceAgain(t *testing.T) {
	f, ogre := testCatalog().ogreFight()
	bash := source{name: "bash"}
	f.put(ogre, "taunting", bash, 1, Term{})
	f.put(ogre, "taunting", bash, 1, Term{})
	if f.spend(ogre, "taunting", 1, true); f.Stacks(ogre, "taunting") != 0 {
		t.Error("the same source counted twice, past the limit")
	}
}

func TestTheFirstToEndIsSpentFirst(t *testing.T) {
	for _, left := range [][2]int{{3, 1}, {1, 3}, {0, 1}, {1, 0}} {
		f, ogre := testCatalog().ogreFight()
		f.grants = []grant{
			{on: ogre, aura: "burning", from: source{name: "a"}, stacks: 1, left: left[0]},
			{on: ogre, aura: "burning", from: source{name: "b"}, stacks: 1, left: left[1]},
		}
		if n := f.spend(ogre, "burning", 1, true); n != 1 || len(f.grants) != 1 || f.grants[0].left == 1 {
			t.Errorf("%v: spent %d and kept %v, want the one with a turn left spent", left, n, f.grants)
		}
	}
}

func TestCopiesHaveTheirOwnAuras(t *testing.T) {
	f, ogre := testCatalog().ogreFight()
	f.put(ogre, "burning", source{}, 1, Term{})
	if _, err := f.Copy(1).Apply(Command{Kind: EndTurn}); err != nil {
		t.Fatal(err)
	}
	check.ErrorIf(t, f.grants[0].left != 3, "planning ahead changed the real fight")
}

// A forecast has to match what really happens, and change nothing.
func TestForecasts(t *testing.T) {
	checked, changed := 0, 0
	for seed := range uint64(400) {
		c, h := forecastFight(t, seed)
		checked += c
		changed += h
	}
	check.ErrorIf(t, checked < 1000 || changed < 500, "only checked %d forecasts, and %d with damage", checked, changed)

	f, _ := testCatalog().ogreFight()
	f.SetAura(You, AuraStack{Aura: "debug_untouched", Stacks: 1})
	if got := f.forecastLosses(made("debug_weaken_hit")[0], 0)[0]; got != 17 {
		t.Errorf("a hit that happens twice forecasts %d, want 7, then 7 and 3 more for its Vulnerability", got)
	}
}

// forecastFight plays a fight, and counts the forecasts it checked, and how many
// of those did any damage.
func forecastFight(t *testing.T, seed uint64) (checked, changed int) {
	t.Helper()
	rng := rand.New(rand.NewPCG(seed, 5))
	f, _ := testCatalog().NewFight(seed, Setup{Adventurer: "debug_marta", Health: 50, MaxHealth: 50, Equipped: testGear,
		Deck: someCards(int(seed)), Lasting: someAuras(int(seed))}, someEnemies(int(seed)))
	for f.Outcome == Ongoing {
		c := pickOne(rng, f.Legal())
		card := f.usedBy(c)
		total := forecast(t, seed, f, card, c.Target)
		round, before := f.Round, f.enemyHealth()
		events := mustApply(t, f, c)
		if card.ID == "" || f.Round != round || f.Outcome == Lost || theyMissed(events) {
			continue // or fires and enemies have had their turn too
		}
		if lost := before - f.enemyHealth(); lost != total {
			t.Fatalf("seed %d: %s took %d health, but the forecast was %d", seed, card, lost, total)
		}
		checked++
		changed += min(total, 1)
	}
	return checked, changed
}

// theyMissed is whether enemies have had a turn, even if it ended the fight. You can win during
// it, by hooking whoever misses you.
func theyMissed(events []Event) bool {
	return slices.ContainsFunc(events, func(e Event) bool { return e.Kind == EnemyMissed })
}

// forecast is all the damage a card should do, or nothing if there's no card.
func forecast(t *testing.T, seed uint64, f *Fight, card Card, target Rank) (total int) {
	t.Helper()
	if card.ID == "" {
		return 0
	}
	was := f.Copy(0)
	for _, n := range f.forecastLosses(card, target) {
		total += n
	}
	if now := f.Copy(0); !reflect.DeepEqual(was, now) {
		t.Fatalf("seed %d: forecasting %s changed the fight", seed, card)
	}
	return total
}

// usedBy is the card or item that a command would use, if it's for one.
func (f *Fight) usedBy(c Command) Card {
	switch c.Kind {
	case PlayCard:
		return CardByNumber(f.Hand, c.Num)
	case Activate:
		return CardByNumber(f.Equipped, c.Num)
	}
	return Card{}
}

func (f *Fight) enemyHealth() (n int) {
	for _, e := range f.Enemies {
		n += e.Health
	}
	return n
}

func TestCardsGiveAurasInTheirOwnName(t *testing.T) {
	f, ogre := testCatalog().ogreFight()
	f.Hand = made("debug_weaken_hit")
	if _, err := f.Apply(Command{Kind: PlayCard, Num: f.Hand[0].Num, Target: 0}); err != nil {
		t.Fatal(err)
	}
	f.put(ogre, "vulnerability", source{name: "debug_small_stun_hit"}, 1, Term{})
	check.ErrorIf(t, len(f.grants) != 2 || f.grants[0].from.name != "debug_weaken_hit", "got %v, want one from the Hammer fist and one from the trip", f.grants)
}

func TestFierceOnYou(t *testing.T) {
	f, _ := testCatalog().ogreFight()
	f.SetAura(You, AuraStack{Aura: "fierce", Stacks: 2})
	at := Rank(0)
	if hit, boots := f.forecastLosses(made("debug_hit")[0], at)[at], f.forecastLosses(made("debug_boots")[0], at)[at]; hit != 8 || boots != 0 {
		t.Errorf("a hit does %d and boots %d, want 8 and 0, because items aren't your attacks", hit, boots)
	}
}

// Each hook heals you by a different amount, so your health says which ran.
func TestWhenHooksHappen(t *testing.T) {
	lib := withContent(t, `effect { id = "noted", name = "Noted", text = "?",
		on_applied = function(game, who, aura) if aura.why == nil and aura.amount == 5 * aura.stacks then game:heal(1) end end,
		on_turn = function(game) game:heal(10) end,
		before_removed = function(game, who, aura) if game:stacks(who, "x") > 0 and aura.stacks > 0 then game:heal(100) end end,
		after_removed = function(game, who, aura) if game:stacks(who, "x") == 0 and aura.stacks > 0 then game:heal(1000) end end }
		aura { id = "x", name = "X", lasts = 2, max_stacks = 3, effects = { noted = 5 } }`)
	f, ogre := lib.ogreFight()
	f.Health, f.Toughness = 1, 100000
	healed := func(what string, want int) {
		t.Helper()
		check.ErrorIf(t, f.Health-1 != want, "%s: healed %d, want %d", what, f.Health-1, want)
		f.Health = 1
	}
	f.giveAura(ogre, "x", 1, Term{})
	healed("given", 1)
	f.giveAura(ogre, "x", 1, Term{})
	healed("given again", 0)
	f.aurasPass()
	healed("one turn", 10)
	f.aurasPass()
	healed("run out", 1110)
	f.giveAura(ogre, "x", 2, Term{})
	healed("given two", 1)
	f.spend(ogre, "x", 1, true)
	healed("spent one", 0)
	f.spend(ogre, "x", 5, true)
	healed("spent the last", 1100)
	f.source = source{name: "a"}
	f.giveAura(ogre, "x", 1, Term{})
	f.source = source{name: "b"}
	f.giveAura(ogre, "x", 1, Term{})
	healed("two sources", 1)
	f.endAuras(cured, true, func(g grant) bool { return g.from.name == "a" })
	healed("one source ends", 0)
	f.damage(0, 99, Physical)
	healed("died", 1100)
}

func TestWhyItEnded(t *testing.T) {
	for why, end := range map[ending]func(*Fight, Subject){
		ranOut:       func(f *Fight, _ Subject) { f.aurasPass() },
		usedUp:       func(f *Fight, who Subject) { f.spend(who, "x", 1, true) },
		cured:        func(f *Fight, who Subject) { f.cure(who, "noted") },
		died:         func(f *Fight, _ Subject) { f.damage(0, 99, Physical) },
		giverDied:    func(f *Fight, _ Subject) { f.damage(1, 99, Physical) },
		giverStopped: func(f *Fight, _ Subject) { f.giveAura(f.Enemies[1].num, "stunned", 1, Term{}) },
	} {
		ends := "death"
		if why == giverStopped {
			ends = "guard"
		}
		lib := withContent(t, `effect { id = "noted", name = "Noted", text = "?", after_removed = function(game, who, aura)
			if aura.why == "`+string(why)+`" then game:heal(1) end end }
			aura { id = "x", name = "X", lasts = 1, ends = "`+ends+`", effects = { noted = true } }`)
		f, _ := lib.NewFight(1, Setup{Deck: testDeck(), Health: 1, MaxHealth: 50}, []Enemy{lib.NewEnemy("debug_ogre", 0), lib.NewEnemy("debug_ogre", 1)})
		f.put(f.Enemies[0].num, "x", source{enemy: f.Enemies[1].num}, 1, Term{})
		if end(f, f.Enemies[0].num); f.Health != 2 {
			t.Errorf("%s: the hook wasn't told why", why)
		}
	}
}

// Giving itself again just before it goes is how an aura refuses to end.
func TestAnAuraThatWillNotGo(t *testing.T) {
	lib := withContent(t, `aura { id = "x", name = "X", lasts = 1, text = "?",
		before_removed = function(game, who) game:apply(who, "x") end, after_removed = function(game) game:heal(1) end }`)
	f, ogre := lib.ogreFight()
	f.Health = 1
	f.giveAura(ogre, "x", 1, Term{})
	for range 4 {
		f.aurasPass()
	}
	f.spend(ogre, "x", 1, true)
	if f.Stacks(ogre, "x") != 1 || f.Health != 1 {
		t.Errorf("%d stacks and %d health, want it to still be there", f.Stacks(ogre, "x"), f.Health)
	}
}

func TestAurasThatNeverStop(t *testing.T) {
	lib := withContent(t, `aura { id = "x", name = "X", text = "?", after_removed = function(game, who) game:apply(who, "x") game:spend(who, "x") end }`)
	f, ogre := lib.ogreFight()
	f.giveAura(ogre, "x", 1, Term{})
	defer func() {
		err := recover()
		if err == nil || !strings.Contains(err.(string), "never stops") || !strings.Contains(err.(string), "after_removed") {
			t.Errorf("got %v, want the repeating aura and trigger", err)
		}
		check.ErrorIf(t, len(f.chain) != 0 || f.action.ID != 0, "left a reaction active after failure")
	}()
	f.spend(ogre, "x", 1, true)
}

// A hook can kill someone halfway through the enemies' turn. Everyone else still
// has to act exactly once, and move themselves rather than each other.
func TestHooksInTheMiddleOfTheEnemiesTurn(t *testing.T) {
	lib := withContent(t, `aura { id = "x", name = "X", ends = "hit", text = "?", after_removed = function(game) game:apply(game.you, "y") end }
		aura { id = "y", name = "Y", text = "?", on_applied = function(game) game:heal(1) end }`)
	x := lib.auras["x"]
	x.parts[0].on[afterRemoved] = func(f *Fight, _ Subject, _ moment) { f.kill(0) } // the first enemy, who's just hit you
	f, _ := lib.NewFight(1, Setup{Deck: testDeck(), Health: 50, MaxHealth: 50}, []Enemy{
		lib.NewEnemy("debug_cutthroat", 0), lib.NewEnemy("debug_skeleton", 1), lib.NewEnemy("debug_drummer", 2)})
	_ = f.Enemies[1].SetStep(1)
	_ = f.Enemies[2].SetStep(2)
	f.SetAura(You, AuraStack{Aura: "x", Stacks: 1})
	if _, err := f.Apply(Command{Kind: EndTurn}); err != nil {
		t.Fatal(err)
	}
	if lost := 50 - f.Health; lost != 7+4+8+1 { // and the Cutthroat's bleeding
		t.Errorf("lost %d health, want each enemy to hit once", lost)
	}
	check.ErrorIf(t, len(f.Enemies) != 2 || f.Enemies[0].At != 1 || f.Enemies[1].At != 2, "got %v, want nobody else to have slipped back", f.Enemies)
}

// Auras can end the fight at any point, but only once.
func TestAurasEndingTheFight(t *testing.T) {
	lib := withContent(t, `effect { id = "doomed", name = "Doom", text = "?", on_applied = { hurt(n) } }
		aura { id = "x", name = "X", effects = { doomed = 99 } }`)
	for who, want := range map[Subject]Outcome{You: Lost, 1: Won} {
		f, _ := lib.ogreFight()
		f.Hand = made("debug_delay")
		c := lib.cards["debug_delay"]
		c.Play = func(f *Fight, _ Rank) { f.giveAura(who, "x", 1, Term{}) }
		lib.cards["debug_delay"] = c
		events, err := f.Apply(Command{Kind: PlayCard, Num: f.Hand[0].Num})
		ends := countWhere(events, func(e Event) bool { return e.Kind == FightEnded })
		check.ErrorIf(t, err != nil || f.Outcome != want || ends != 1, "%v: %v, ended %d times, want %v once", err, f.Outcome, ends, want)
	}
}

// Losing a turn and using up the aura are separate, so a stun can last.
func TestLosingSeveralTurns(t *testing.T) {
	lib := withContent(t, `effect { id = "stuck", name = "Stuck", text = "?", before_act = { stop() } }
		aura { id = "x", name = "X", lasts = 2, effects = { stuck = true } }
		enemy { id = "biter", name = "Biter", health = 9, plan = { { damage = 1 } } }`)
	f := lib.fightWith(lib.NewEnemy("biter", 0))
	f.giveAura(f.Enemies[0].num, "x", 1, Term{})
	for turn, hurt := range []bool{false, false, true} {
		before := f.Health
		f.pass(t)
		check.ErrorIf(t, (f.Health < before) != hurt, "turn %d: went from %d health to %d", turn+1, before, f.Health)
	}
}

// The rules look ahead to see what will be stopped, and that can't use anything up.
func TestStoppingOnlySometimes(t *testing.T) {
	lib := withContent(t, `effect { id = "hides", name = "Hides", text = "?", once_a_turn = true, only_if = function(game) return game.block == 0 end, before_hurt = { stop(), use_up() } }
		aura { id = "x", name = "X", max_stacks = 5, effects = { hides = true } }`)
	f := lib.fightWith(lib.NewEnemy("debug_ogre", 0))
	who, full := f.Enemies[0].num, f.Enemies[0].Health
	f.SetAura(who, AuraStack{Aura: "x", Stacks: 3})
	for _, step := range []struct {
		block, lost, left int
		what              string
	}{{5, 1, 3, "it doesn't stop anything while you have block"}, {0, 1, 2, "it stops one"}, {0, 2, 2, "it only stops one each turn"}} {
		if f.Block = step.block; f.wouldStop(who, beforeHurt) != (step.left == 2 && step.lost == 1) {
			t.Errorf("%s: it said something else would happen", step.what)
		}
		f.damage(0, 1, Physical)
		if got := full - f.Enemies[0].Health; got != step.lost || f.Stacks(who, "x") != step.left {
			t.Errorf("%s: it's lost %d health and has %d left, want %d and %d", step.what, got, f.Stacks(who, "x"), step.lost, step.left)
		}
	}
}

func TestWhoGetsAnAura(t *testing.T) {
	lib := withContent(t, `effect { id = "no", name = "No", text = "?", before_applied = function() return false end }
		effect { id = "yes", name = "Yes", text = "?", before_applied = function() return true end }
		aura { id = "x", name = "X", effects = { no = true, yes = true } }`)
	f := lib.fightWith(lib.NewEnemy("debug_skeleton", 0), lib.NewEnemy("debug_ogre", 1))
	skeleton, ogre := f.Enemies[0].num, f.Enemies[1].num
	if f.giveAura(ogre, "x", 1, Term{}); f.Stacks(ogre, "x") != 0 {
		t.Error("one effect said no, but it got the aura anyway")
	}
	f.giveAura(skeleton, "burning", 1, Term{})
	f.giveAura(ogre, "burning", 1, Term{})
	if f.cure(skeleton, "burning"); f.Has(skeleton, "burning") || !f.Has(ogre, "burning") {
		t.Error("want only the Skeleton's fire put out")
	}
	f.damage(0, 99, Physical)
	if f.giveAura(skeleton, "bleeding", 1, Term{}); f.Stacks(skeleton, "bleeding") != 0 {
		t.Error("a dead enemy got an aura")
	}
}

func TestComingBackStartsAgain(t *testing.T) {
	lib := withContent(t, `aura { id = "x", name = "X", max_stacks = 5, text = "?", before_removed = function(game, who) game:apply(who, "x") end }`)
	f, ogre := lib.ogreFight()
	f.put(ogre, "x", source{name: "x"}, 3, Term{}) // from itself, as if it had come back before
	if f.spend(ogre, "x", 3, true); f.Stacks(ogre, "x") != 1 {
		t.Errorf("%d stacks, want only the new one", f.Stacks(ogre, "x"))
	}
}

func TestAskingCannotChangeAnything(t *testing.T) {
	for script, want := range map[string]string{`game:heal(1) return true`: "can only look", ``: "has to return true or false"} {
		func() {
			lib := withContent(t, `aura { id = "x", name = "X", text = "?", before_applied = function(game) `+script+` end }`)
			f, ogre := lib.ogreFight()
			defer func() {
				if err := recover(); err == nil || !strings.Contains(err.(string), want) {
					t.Errorf("%q: got %v, want it to mention %s", script, err, want)
				}
			}()
			f.giveAura(ogre, "x", 1, Term{})
		}()
	}
}

// Whatever an aura causes is in its name, but what comes next isn't.
func TestSourcesAfterAHook(t *testing.T) {
	lib := withContent(t, `aura { id = "x", name = "X", text = "?", on_applied = function(game, who) game:apply(who, "burning") end }`)
	f, ogre := lib.ogreFight()
	f.source = source{name: "card"}
	f.giveAura(ogre, "x", 1, Term{})
	f.giveAura(ogre, "bleeding", 1, Term{})
	for i, want := range []string{"card", "x", "card"} {
		if got := f.grants[i].from.name; got != want {
			t.Errorf("%s came from %s, want %s", f.grants[i].aura, got, want)
		}
	}
}

// A status from your class's ability says which ability gave it to you.
func TestAStatusNamesTheAbilityItCameFrom(t *testing.T) {
	lib := withContent(t, `
class { id = "debug_tug", name = "Tug", text = "?", deck = { "debug_tap" }, ability = { name = "Dig in", on_use = { gain("debug_charged", 2) } } }`)
	f, _ := lib.NewFight(1, Setup{Class: "debug_tug", Deck: testDeck(), Health: 50, MaxHealth: 50}, []Enemy{lib.NewEnemy("debug_target", 0)})
	mustApply(t, f, Command{Kind: UseAbility})
	i := slices.IndexFunc(f.grants, func(g grant) bool { return g.on == You && g.aura == "debug_charged" })
	check.FatalIf(t, i < 0, "the ability gave nothing")
	got := f.grants[i].from.called(lib, "debug_charged")
	check.ErrorIf(t, got != "Dig in", "it says it came from %q", got)
}

func TestAnAbilityCanEndTheFight(t *testing.T) {
	lib := withContent(t, "") // so changing the class doesn't outlast the test
	i := slices.IndexFunc(lib.classes, func(c Class) bool { return c.ID == "debug_workshop" })
	lib.classes[i].ability.active.Play = func(f *Fight, _ Rank) { f.kill(0) }
	f, _ := lib.NewFight(1, Setup{Class: "debug_workshop", Deck: testDeck(), Health: 50, MaxHealth: 50}, []Enemy{lib.NewEnemy("debug_ogre", 0)})
	if _, err := f.Apply(Command{Kind: UseAbility}); err != nil || f.Outcome != Won {
		t.Errorf("%v: %v, want a win", err, f.Outcome)
	}
}

// The number after a condition's name is its stacks, so the text has to say what they all come
// to. One that also does something else is worded for a single stack throughout.
func TestConditionsShowTheirTotal(t *testing.T) {
	cat := testCatalog()
	for _, tc := range []struct {
		aura   AuraID
		stacks int
		want   string
	}{
		{"fierce", 120, "hits do 99 more damage"},
		{"fierce", 3, "hits do 3 more damage"},
		{"mending", 3, "heals 3 health each turn"},
	} {
		if got := (AuraOn{Aura: tc.aura.Kind(cat), Stacks: tc.stacks}).Explain(); got != tc.want {
			t.Errorf("%d %s: got %q, want %q", tc.stacks, tc.aura, got, tc.want)
		}
	}
	tired := AuraID("debug_worn_down").Kind(cat)
	if got := (AuraOn{Aura: tired, Stacks: 2}).Explain(); got != tired.Text {
		t.Errorf("weary: got %q, want %q", got, tired.Text)
	}
}

// You need to know how much of an aura ends when, and not what gave it to you.
func TestHowLongAnAuraLasts(t *testing.T) {
	lib := withContent(t, `
effect { id = "debug_strong", name = "Strong", text = "hits do {n} more damage", adds = "damage_dealt" }
aura { id = "debug_adding", name = "Adding", max_stacks = 99, effects = { debug_strong = 1 } }
aura { id = "debug_longer", name = "Longer", max_stacks = 99, more = "lasts_longer", effects = { debug_strong = 1 } }
aura { id = "debug_single", name = "Single", effects = { debug_strong = 1 } }`)
	turns := func(n int) Term { return Term{Turns: n} }
	for _, tc := range []struct {
		aura  AuraID
		gives []AuraStack
		want  string
	}{
		{"debug_adding", []AuraStack{{Stacks: 2}}, ""},
		{"debug_adding", []AuraStack{{Stacks: 2, Term: turns(1)}}, "for 1 turn"},
		{"debug_adding", []AuraStack{{Stacks: 2, Term: turns(2)}, {Stacks: 3, Term: turns(2)}}, "for 2 turns"},
		{"debug_adding", []AuraStack{{Stacks: 2}, {Stacks: 4, Term: Term{Until: untilHit}}, {Stacks: 1, Term: turns(2)}, {Stacks: 3, Term: turns(1)}, {Stacks: 1, Term: turns(2)}},
			"3 for 1 turn, 2 for 2 turns, 4 until the next hit, 2 for the rest of the fight"},
		{"debug_longer", []AuraStack{{Stacks: 2, Term: turns(2)}, {Stacks: 2, Term: turns(3)}}, "for 5 turns"},
		{"debug_longer", []AuraStack{{Stacks: 2, Term: turns(2)}, {Stacks: 5, Term: turns(1)}}, "5 for 1 turn, then 2 for 2 turns"},
		{"debug_single", []AuraStack{{Stacks: 1, Term: turns(3)}, {Stacks: 1, Term: turns(1)}}, "for 3 turns"},
	} {
		f, ogre := lib.ogreFight()
		for i, a := range tc.gives {
			f.put(ogre, tc.aura, source{name: string(rune('a' + i))}, a.Stacks, a.Term)
		}
		if got := f.Auras(ogre)[0].Lasts(); got != tc.want {
			t.Errorf("%s from %+v lasts %q, want %q", tc.aura, tc.gives, got, tc.want)
		}
	}
}

// Getting more of an aura only counts what's new, so a top-up can't do everything again. At the limit, nothing is new.
func TestRaisingAnAuraCountsWhatsNew(t *testing.T) {
	cat := withContent(t, `aura { id = "debug_rising", name = "Rising", max_stacks = 4, effects = { debug_rises = 2 } }
		effect { id = "debug_rises", name = "Rises", bad = true, text = "?", on_applied = { block(100) },
		on_raised = function(game, me, aura) game:gain_block(aura.amount + 10 * aura.size) end }`)
	f, _ := cat.ogreFight()
	who := f.Enemies[0].num
	f.enter(Playing)
	for _, tc := range []struct{ more, block int }{{1, 100}, {2, 4 + 30}, {3, 2 + 40}, {1, 0}} {
		before := f.Block
		f.giveAura(who, "debug_rising", tc.more, Term{})
		check.ErrorIf(t, f.Block-before != tc.block, "%d more gave %d block, want %d", tc.more, f.Block-before, tc.block)
	}
}
