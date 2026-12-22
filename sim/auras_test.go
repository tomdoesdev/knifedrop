package sim

import (
	"math/rand/v2"
	"reflect"
	"strings"
	"testing"
)

func ogreFight() (*Fight, Subject) {
	f, _ := NewFight(1, Setup{Deck: StartingDeck, Health: 50, MaxHealth: 50, Enemies: []Enemy{NewEnemy("ogre", Square{0, 0})}})
	return f, f.Enemies[0].num
}

func TestSourcesAreKeptApart(t *testing.T) {
	f, ogre := ogreFight()
	f.put(ogre, "off_balance", source{name: "bash"}, 1)
	f.put(ogre, "off_balance", source{name: "trip"}, 1)
	if n := f.Stacks(ogre, "off_balance"); n != 1 {
		t.Errorf("two sources show %d stacks, want 1", n)
	}
	for hit, want := range []int{9, 9, 6} { // each hit only uses up one of them
		before := f.Enemies[0].Health
		f.damage(Square{0, 0}, 6)
		if got := before - f.Enemies[0].Health; got != want {
			t.Errorf("hit %d did %d damage, want %d", hit+1, got, want)
		}
	}
}

func TestTheSameSourceAgain(t *testing.T) {
	f, ogre := ogreFight()
	bash := source{name: "bash"}
	f.put(ogre, "off_balance", bash, 1)
	f.put(ogre, "off_balance", bash, 1)
	if f.spend(ogre, "off_balance", 1, true); f.Stacks(ogre, "off_balance") != 0 {
		t.Error("the same source counted twice, past the limit")
	}
}

func TestTheFirstToEndIsSpentFirst(t *testing.T) {
	for _, left := range [][2]int{{3, 1}, {1, 3}, {0, 1}, {1, 0}} {
		f, ogre := ogreFight()
		f.grants = []grant{{ogre, "burning", source{name: "a"}, 1, left[0]}, {ogre, "burning", source{name: "b"}, 1, left[1]}}
		if n := f.spend(ogre, "burning", 1, true); n != 1 || len(f.grants) != 1 || f.grants[0].left == 1 {
			t.Errorf("%v: spent %d and kept %v, want the one with a turn left spent", left, n, f.grants)
		}
	}
}

func TestCopiesHaveTheirOwnAuras(t *testing.T) {
	f, ogre := ogreFight()
	f.put(ogre, "burning", source{}, 1)
	if _, err := f.Copy(1).Apply(Command{Kind: EndTurn}); err != nil {
		t.Fatal(err)
	}
	if f.grants[0].left != 3 {
		t.Error("planning ahead changed the real fight")
	}
}

// A forecast has to match what really happens, and change nothing.
func TestForecasts(t *testing.T) {
	health := func(f *Fight) (n int) {
		for _, e := range f.Enemies {
			n += e.Health
		}
		return n
	}
	checked, changed := 0, 0
	for seed := range uint64(400) {
		rng := rand.New(rand.NewPCG(seed, 5))
		f, _ := NewFight(seed, Setup{Adventurer: "marta", Health: 50, MaxHealth: 50, Satchel: StartingSatchel, Belt: Adventurers[0].Belt,
			Deck: Deck(Weapons[seed%2], Offhands[seed/2%2]), Enemies: Encounters[seed%5].Enemies})
		for f.Outcome == Ongoing {
			legal := f.Legal()
			c := legal[rng.IntN(len(legal))]
			var card Card
			switch c.Kind {
			case PlayCard:
				card = f.Hand[c.Index]
			case UseBelt:
				card = f.Belt[c.Index]
			}
			total, round, before := 0, f.Round, health(f)
			if card.ID != "" {
				was := f.Copy(0)
				for _, n := range f.Forecast(card, c.Target) {
					total += n
				}
				if now := f.Copy(0); !reflect.DeepEqual(was, now) {
					t.Fatalf("seed %d: forecasting %s changed the fight", seed, card)
				}
			}
			if _, err := f.Apply(c); err != nil {
				t.Fatal(err)
			}
			if card.ID == "" || f.Round != round {
				continue // or fires and enemies have had their turn too
			}
			checked++
			if total > 0 {
				changed++
			}
			if lost := before - health(f); lost != total {
				t.Fatalf("seed %d: %s took %d health, but the forecast was %d", seed, card, lost, total)
			}
		}
	}
	if checked < 1000 || changed < 500 {
		t.Errorf("only checked %d forecasts, and %d with damage", checked, changed)
	}

	f, _ := ogreFight()
	f.Exertion = 9
	if got := f.Forecast(made("bash")[0], Square{0, 0})[Square{0, 0}]; got != 9 {
		t.Errorf("overexerting with Bash forecasts %d, want 3, then 3 and 3 more for being off balance", got)
	}
}

func TestCardsGiveAurasInTheirOwnName(t *testing.T) {
	f, ogre := ogreFight()
	f.Hand = made("bash")
	if _, err := f.Apply(Command{Kind: PlayCard, Target: Square{0, 0}}); err != nil {
		t.Fatal(err)
	}
	f.put(ogre, "off_balance", source{name: "trip"}, 1)
	if len(f.grants) != 2 || f.grants[0].from.name != "bash" {
		t.Errorf("got %v, want one from Bash and one from the trip", f.grants)
	}
}

func TestInspiringYou(t *testing.T) {
	f, _ := ogreFight()
	f.SetAura(You, "inspired", 1)
	at := Square{0, 0}
	if slash, knife := f.Forecast(made("slash")[0], at)[at], f.Forecast(made("knife")[0], at)[at]; slash != 8 || knife != 6 {
		t.Errorf("slash does %d and a knife %d, want 8 and 6, because items aren't your attacks", slash, knife)
	}
}

// withAuras adds some made-up effects and auras until the test ends.
func withAuras(t *testing.T, text string) {
	t.Helper()
	lib, err := loadText(text)
	if err != nil {
		t.Fatal(err)
	}
	for id, e := range lib.effects {
		effects[id] = e
	}
	for id, a := range lib.auras {
		auras[id] = a
	}
	t.Cleanup(func() {
		for id := range lib.effects {
			delete(effects, id)
		}
		for id := range lib.auras {
			delete(auras, id)
		}
	})
}

// Each hook heals you by a different amount, so your health says which ran.
func TestWhenHooksHappen(t *testing.T) {
	withAuras(t, `effect { id = "noted", name = "Noted", text = "?",
		on_applied = function(game, who, aura) if aura.why == nil and aura.amount == 5 * aura.stacks then game:heal(1) end end,
		on_turn = function(game) game:heal(10) end,
		before_removed = function(game, who, aura) if game:stacks(who, "x") > 0 and aura.stacks > 0 then game:heal(100) end end,
		after_removed = function(game, who, aura) if game:stacks(who, "x") == 0 and aura.stacks > 0 then game:heal(1000) end end }
		aura { id = "x", name = "X", lasts = 2, max_stacks = 3, effects = { noted = 5 } }`)
	f, ogre := ogreFight()
	f.Health, f.Toughness = 1, 100000
	healed := func(what string, want int) {
		t.Helper()
		if f.Health-1 != want {
			t.Errorf("%s: healed %d, want %d", what, f.Health-1, want)
		}
		f.Health = 1
	}
	f.giveAura(ogre, "x", 1)
	healed("given", 1)
	f.giveAura(ogre, "x", 1)
	healed("given again", 0)
	f.aurasPass()
	healed("one turn", 10)
	f.aurasPass()
	healed("run out", 1110)
	f.giveAura(ogre, "x", 2)
	healed("given two", 1)
	f.spend(ogre, "x", 1, true)
	healed("spent one", 0)
	f.spend(ogre, "x", 5, true)
	healed("spent the last", 1100)
	f.source = source{name: "a"}
	f.giveAura(ogre, "x", 1)
	f.source = source{name: "b"}
	f.giveAura(ogre, "x", 1)
	healed("two sources", 1)
	f.endAuras(cured, true, func(g grant) bool { return g.from.name == "a" })
	healed("one source ends", 0)
	f.damage(Square{0, 0}, 99)
	healed("died", 1100)
}

func TestWhyItEnded(t *testing.T) {
	for why, end := range map[ending]func(*Fight, Subject){
		ranOut:    func(f *Fight, _ Subject) { f.aurasPass() },
		usedUp:    func(f *Fight, who Subject) { f.spend(who, "x", 1, true) },
		cured:     func(f *Fight, who Subject) { f.cure(who, "noted") },
		died:      func(f *Fight, _ Subject) { f.damage(Square{0, 0}, 99) },
		giverDied: func(f *Fight, _ Subject) { f.damage(Square{1, 0}, 99) },
	} {
		withAuras(t, `effect { id = "noted", name = "Noted", text = "?", after_removed = function(game, who, aura)
			if aura.why == "`+string(why)+`" then game:heal(1) end end }
			aura { id = "x", name = "X", lasts = 1, held = true, effects = { noted = true } }`)
		f, _ := NewFight(1, Setup{Deck: StartingDeck, Health: 1, MaxHealth: 50, Enemies: []Enemy{NewEnemy("ogre", Square{0, 0}), NewEnemy("ogre", Square{1, 0})}})
		f.put(f.Enemies[0].num, "x", source{enemy: f.Enemies[1].num}, 1)
		if end(f, f.Enemies[0].num); f.Health != 2 {
			t.Errorf("%s: the hook wasn't told why", why)
		}
	}
}

// Giving itself again just before it goes is how an aura refuses to end.
func TestAnAuraThatWillNotGo(t *testing.T) {
	withAuras(t, `aura { id = "x", name = "X", lasts = 1, text = "?",
		before_removed = function(game, who) game:grant(who, "x") end, after_removed = function(game) game:heal(1) end }`)
	f, ogre := ogreFight()
	f.Health = 1
	f.giveAura(ogre, "x", 1)
	for range 4 {
		f.aurasPass()
	}
	f.spend(ogre, "x", 1, true)
	if f.Stacks(ogre, "x") != 1 || f.Health != 1 {
		t.Errorf("%d stacks and %d health, want it to still be there", f.Stacks(ogre, "x"), f.Health)
	}
}

func TestAurasThatNeverStop(t *testing.T) {
	withAuras(t, `aura { id = "x", name = "X", text = "?", after_removed = function(game, who) game:grant(who, "x") game:spend(who, "x") end }`)
	f, ogre := ogreFight()
	f.giveAura(ogre, "x", 1)
	defer func() {
		if err := recover(); err == nil || !strings.Contains(err.(string), "never stops") {
			t.Errorf("got %v, want it to say the aura never stops", err)
		}
	}()
	f.spend(ogre, "x", 1, true)
}

// A hook can kill someone halfway through the enemies' turn. Everyone else still
// has to act exactly once, and move themselves rather than each other.
func TestHooksInTheMiddleOfTheEnemiesTurn(t *testing.T) {
	withAuras(t, `aura { id = "x", name = "X", spent_by = "hit", text = "?", after_removed = function(game) game:grant(game.you, "y") end }
		aura { id = "y", name = "Y", text = "?", on_applied = function(game) game:heal(1) end }`)
	x := auras["x"]
	x.parts[0].afterRemoved = func(f *Fight, _ Subject, _ moment) { f.kill(0) } // the first enemy, who's just hit you
	f, _ := NewFight(1, Setup{Deck: StartingDeck, Health: 50, MaxHealth: 50, Enemies: []Enemy{
		NewEnemy(Cutthroat, Square{0, 0}), NewEnemy("drummer", Square{1, 0}), NewEnemy("skeleton", Square{2, 0})}})
	_ = f.Enemies[1].SetStep(2)
	_ = f.Enemies[2].SetStep(1)
	f.SetAura(You, "x", 1)
	if _, err := f.Apply(Command{Kind: EndTurn}); err != nil {
		t.Fatal(err)
	}
	if lost := 50 - f.Health; lost != 7+4+8+2 { // and the Cutthroat's bleeding
		t.Errorf("lost %d health, want each enemy to hit once", lost)
	}
	if len(f.Enemies) != 2 || f.Enemies[0].At != (Square{1, 0}) || f.Enemies[1].At != (Square{2, 0}) {
		t.Errorf("got %v, want nobody else to have slipped back", f.Enemies)
	}
}

// Auras can end the fight at any point, but only once.
func TestAurasEndingTheFight(t *testing.T) {
	withAuras(t, `effect { id = "doomed", name = "Doom", text = "?", on_applied = "damage" }
		aura { id = "x", name = "X", effects = { doomed = 99 } }`)
	for who, want := range map[Subject]Outcome{You: Lost, 1: Won} {
		f, _ := ogreFight()
		f.Hand = made("focus")
		c := cards["focus"]
		was := c
		c.Play = func(f *Fight, _ Square) { f.giveAura(who, "x", 1) }
		cards["focus"] = c
		events, err := f.Apply(Command{Kind: PlayCard})
		cards["focus"] = was
		ends := 0
		for _, e := range events {
			if e.Kind == FightEnded {
				ends++
			}
		}
		if err != nil || f.Outcome != want || ends != 1 {
			t.Errorf("%v: %v, ended %d times, want %v once", err, f.Outcome, ends, want)
		}
	}
}

func TestCarriedAuras(t *testing.T) {
	f, _ := NewFight(1, Setup{Deck: StartingDeck, Health: 50, MaxHealth: 50, Baggage: []CardID{"seers_gem", "seers_gem"}, Enemies: []Enemy{NewEnemy("ogre", Square{0, 0})}})
	for drops, want := range []bool{true, true, false} { // the second gem keeps it going
		if got := f.Has(You, "true_sight"); got != want {
			t.Errorf("after dropping %d, it's %v, want %v", drops, got, want)
		}
		if want {
			f.QuickUsed = false
			if _, err := f.Apply(Command{Kind: DropItem, Item: "seers_gem"}); err != nil {
				t.Fatal(err)
			}
		}
	}
}

// Losing a turn and using up the aura are separate, so a stun can last.
func TestLosingSeveralTurns(t *testing.T) {
	withAuras(t, `effect { id = "stuck", name = "Stuck", text = "?", loses_turn = true }
		aura { id = "x", name = "X", lasts = 2, effects = { stuck = true } }`)
	f, _ := NewFight(1, Setup{Deck: StartingDeck, Health: 50, MaxHealth: 50, Enemies: []Enemy{NewEnemy("skeleton", Square{0, 0})}})
	f.giveAura(f.Enemies[0].num, "x", 1)
	for turn, hurt := range []bool{false, false, true} {
		before := f.Health
		if _, err := f.Apply(Command{Kind: EndTurn}); err != nil {
			t.Fatal(err)
		}
		if (f.Health < before) != hurt {
			t.Errorf("turn %d: went from %d health to %d", turn+1, before, f.Health)
		}
	}
}

func TestWhoGetsAnAura(t *testing.T) {
	withAuras(t, `effect { id = "no", name = "No", text = "?", before_applied = function() return false end }
		effect { id = "yes", name = "Yes", text = "?", before_applied = function() return true end }
		aura { id = "x", name = "X", effects = { no = true, yes = true } }`)
	f, _ := NewFight(1, Setup{Deck: StartingDeck, Health: 50, MaxHealth: 50, Enemies: []Enemy{NewEnemy("skeleton", Square{0, 0}), NewEnemy("ogre", Square{1, 0})}})
	skeleton, ogre := f.Enemies[0].num, f.Enemies[1].num
	if f.giveAura(ogre, "x", 1); f.Stacks(ogre, "x") != 0 {
		t.Error("one effect said no, but it got the aura anyway")
	}
	f.giveAura(skeleton, "burning", 1)
	f.giveAura(ogre, "burning", 1)
	if f.cure(skeleton, "burning"); f.Has(skeleton, "burning") || !f.Has(ogre, "burning") {
		t.Error("want only the Skeleton's fire put out")
	}
	f.damage(Square{0, 0}, 99)
	if f.giveAura(skeleton, "bleeding", 1); f.Stacks(skeleton, "bleeding") != 0 {
		t.Error("a dead enemy got an aura")
	}
}

func TestComingBackStartsAgain(t *testing.T) {
	withAuras(t, `aura { id = "x", name = "X", max_stacks = 5, text = "?", before_removed = function(game, who) game:grant(who, "x") end }`)
	f, ogre := ogreFight()
	f.put(ogre, "x", source{name: "x"}, 3) // from itself, as if it had come back before
	if f.spend(ogre, "x", 3, true); f.Stacks(ogre, "x") != 1 {
		t.Errorf("%d stacks, want only the new one", f.Stacks(ogre, "x"))
	}
}

func TestDamageATurn(t *testing.T) {
	f, ogre := ogreFight()
	f.giveAura(ogre, "immolated", 1)
	f.giveAura(ogre, "off_balance", 1)
	if on := f.Auras(ogre); on[0].DamageATurn() != 2 || on[1].DamageATurn() != 0 || on[1].Adds(DamageTaken) != 3 {
		t.Errorf("immolated does %d a turn and off balance %d, adding %d", on[0].DamageATurn(), on[1].DamageATurn(), on[1].Adds(DamageTaken))
	}
}

func TestAskingCannotChangeAnything(t *testing.T) {
	for script, want := range map[string]string{`game:heal(1) return true`: "can only look", ``: "has to return true or false"} {
		func() {
			withAuras(t, `aura { id = "x", name = "X", text = "?", before_applied = function(game) `+script+` end }`)
			f, ogre := ogreFight()
			defer func() {
				if err := recover(); err == nil || !strings.Contains(err.(string), want) {
					t.Errorf("%q: got %v, want it to mention %s", script, err, want)
				}
			}()
			f.giveAura(ogre, "x", 1)
		}()
	}
}

// Whatever an aura causes is in its name, but what comes next isn't.
func TestSourcesAfterAHook(t *testing.T) {
	withAuras(t, `aura { id = "x", name = "X", text = "?", on_applied = function(game, who) game:grant(who, "burning") end }`)
	f, ogre := ogreFight()
	f.source = source{name: "card"}
	f.giveAura(ogre, "x", 1)
	f.giveAura(ogre, "bleeding", 1)
	for i, want := range []string{"card", "x", "card"} {
		if got := f.grants[i].from.name; got != want {
			t.Errorf("%s came from %s, want %s", f.grants[i].aura, got, want)
		}
	}
}

func TestAnAbilityCanEndTheFight(t *testing.T) {
	was := Adventurers[0].use
	defer func() { Adventurers[0].use = was }()
	Adventurers[0].use = func(f *Fight) { f.kill(0) }
	f, _ := NewFight(1, Setup{Adventurer: Adventurers[0].ID, Deck: StartingDeck, Health: 50, MaxHealth: 50, Enemies: []Enemy{NewEnemy("ogre", Square{0, 0})}})
	if _, err := f.Apply(Command{Kind: UseAbility}); err != nil || f.Outcome != Won {
		t.Errorf("%v: %v, want a win", err, f.Outcome)
	}
}
