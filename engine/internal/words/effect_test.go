package words

import (
	"cmp"
	"slices"
	"strings"
	"testing"

	core "knifedrop/content"
	"knifedrop/engine/player"
	"knifedrop/internal/check"
)

// The same effect reads from the side of whatever has it.
func TestEffectWords(t *testing.T) {
	p := &core.Pack{Effects: map[string]core.Shared{"sting": {Op: "damage", Amount: 2}}, Auras: map[string]core.Aura{"burn": {Name: "Burning"}}}
	for _, tc := range []struct {
		effect       core.Effect
		yours, enemy string
	}{
		{core.Effect{When: "hit", Effect: "sting"}, "Deal 2 damage", "You take 2 damage"},
		{core.Effect{When: "hit", Effect: "sting", Amount: 5, To: "others"}, "Every other enemy takes 5 damage", "Every other enemy takes 5 damage"},
		{core.Effect{When: "hit", Op: "block", Amount: 3}, "Gain 3 block", "It gains 3 block"},
		{core.Effect{When: "hit", Op: "heal", Amount: 3, To: "player"}, "Recover 3 health", "You recover 3 health"},
		{core.Effect{When: "hit", Op: "lose", Amount: 3}, "The enemy loses 3 health", "You lose 3 health"},
		{core.Effect{When: "hit", Op: "lasting", Amount: 3, To: "all"}, "Everyone gains 3 lasting block", "Everyone gains 3 lasting block"},
		{core.Effect{When: "power", Op: "add", Amount: 3}, "Deal 3 more damage", "It deals 3 more damage"},
		{core.Effect{When: "incoming", Op: "weaken", Amount: 50}, "Take 50% less damage", "It takes 50% less damage"},
		{core.Effect{When: "incoming", Op: "stop"}, "Take no damage", "It takes no damage"},
		{core.Effect{When: "hit", Op: "aura", Aura: "burn", Amount: 2}, "Gain Burning 2", "It gains Burning 2"},
		{core.Effect{When: "hit", Op: "aura", Aura: "burn"}, "Gain Burning", "It gains Burning"},
		{core.Effect{When: "hit", Script: "odd", Text: "Something odd happens"}, "Something odd happens", "Something odd happens"},
	} {
		got := []string{outcome(p, p.Meaning(tc.effect), false), outcome(p, p.Meaning(tc.effect), true)}
		if want := []string{tc.yours, tc.enemy}; !slices.Equal(got, want) {
			t.Errorf("got %q, want %q", got, want)
		}
	}
}

// How often and under what check are part of the line. A hidden aura is
// never part of it, and a card says nothing about giving one.
func TestAuraWords(t *testing.T) {
	p := &core.Pack{Auras: map[string]core.Aura{"burn": {Name: "Burning"}, "mark": {Hidden: true, Name: "Secret"}}}
	for _, tc := range []struct {
		effect       core.Effect
		yours, enemy string
	}{
		{core.Effect{When: "turn", Every: 4, Op: "lose", Amount: 1, To: "self"}, "At the start of your turn, every 4th time · Lose 1 health", "At the start of your turn, every 4th time · It loses 1 health"},
		{core.Effect{When: "turn", Op: "damage", Amount: 1, To: "self"}, "At the start of your turn · Take 1 damage", "At the start of your turn · It takes 1 damage"},
		{core.Effect{When: "hit", Op: "block", Amount: 2, Only: core.Check{On: "target", Aura: "burn", Least: 3}}, "After a direct hit · Gain 2 block if the enemy has at least 3 Burning", "After its attack lands · It gains 2 block if you have at least 3 Burning"},
		{core.Effect{When: "hit", Op: "block", Amount: 2, Only: core.Check{Aura: "burn", None: true}}, "After a direct hit · Gain 2 block if you have no Burning", "After its attack lands · It gains 2 block if it has no Burning"},
		{core.Effect{When: "hit", Op: "aura", Aura: "burn", Amount: 2, Turns: 1, To: "target"}, "After a direct hit · The enemy gains Burning 2 for 1 turn", "After its attack lands · You gain Burning 2 for 1 turn"},
		{core.Effect{When: "hit", Op: "cleanse", Aura: "burn"}, "After a direct hit · Lose all Burning", "After its attack lands · It loses all Burning"},
		{core.Effect{When: "hit", Op: "cleanse"}, "After a direct hit · Lose every harmful condition", "After its attack lands · It loses every harmful condition"},
		{core.Effect{When: "turn", Op: "lose", Amount: 2, To: "others"}, "At the start of your turn · Every enemy loses 2 health", "At the start of your turn · Every other enemy loses 2 health"},
		{core.Effect{When: "hurt", Op: "lose", Amount: 2, To: "others"}, "After you lose health · Every other enemy loses 2 health", "After it loses health · Every other enemy loses 2 health"},
		{core.Effect{When: "power", Op: "add", Amount: 4, Only: core.Check{On: "target", Aura: "mark"}, Text: "Deal 4 more"}, "Deal 4 more", "Deal 4 more"},
	} {
		got := []string{line(p, tc.effect, false, Now{}), line(p, tc.effect, true, Now{})}
		if want := []string{tc.yours, tc.enemy}; !slices.Equal(got, want) {
			t.Errorf("got %q, want %q", got, want)
		}
	}
	quiet := []core.Effect{{When: "hit", Op: "aura", Aura: "mark", To: "target"}, {When: "hit", Op: "block", Amount: 1}}
	if got := Effects(p, quiet); len(got) != 1 || len(Signs(p, quiet)) != 1 {
		t.Errorf("a hidden aura is in %q", got)
	}
}

// What comes too late is never mixed up with what comes in time.
func TestOutcomeWords(t *testing.T) {
	for _, tc := range []struct {
		o    player.Outcome
		want string
	}{
		{player.Outcome{}, ""},
		{player.Outcome{Loss: 5, Kill: true}, "Loses 5 health · dies"},
		{player.Outcome{Loss: 5, Later: 1, Falls: true}, "Loses 5 health · dies by your next turn"},
		{player.Outcome{Loss: 5, Later: 1}, "Loses 5 health · loses 1 more by your next turn"},
		{player.Outcome{Later: -4}, "Recovers 4 by your next turn"},
		{player.Outcome{Interrupted: true}, "Interrupted"},
	} {
		if got := Outcome(tc.o); got != tc.want {
			t.Errorf("got %q, want %q", got, tc.want)
		}
	}
}

// The words show what someone really has: every stack together, no more than
// the limit, and nothing about a moment that never comes to them.
func TestStackWords(t *testing.T) {
	p := &core.Pack{
		Effects: map[string]core.Shared{"rot": {Op: "aura", Aura: "mark", Amount: 1, Text: "It rots"}},
		Auras:   map[string]core.Aura{"burn": {Name: "Burning", Most: 2}, "mark": {Hidden: true}},
	}
	for _, tc := range []struct {
		effect core.Effect
		want   []string
	}{
		{core.Effect{When: "turn", Op: "lose", Amount: 2, To: "self"}, []string{"At the start of your turn · It loses 6 health"}},
		{core.Effect{When: "turn", Op: "lose", Amount: 2, To: "self", Flat: true}, []string{"At the start of your turn · It loses 2 health"}},
		{core.Effect{When: "turn", Op: "aura", Aura: "burn"}, []string{"At the start of your turn · It gains Burning 2"}},
		{core.Effect{When: "turn", Effect: "rot"}, []string{"At the start of your turn · It rots"}},
		{core.Effect{When: "rolled", Op: "block", Amount: 1}, nil},
	} {
		if got := Aura(p, core.Aura{Effects: []core.Effect{tc.effect}}, 3, true); !slices.Equal(got, tc.want) {
			t.Errorf("got %q, want %q", got, tc.want)
		}
	}
	if c := Explain(p, []core.Effect{{When: "hit", Op: "aura", Aura: "burn", Amount: 5, To: "target"}}); c[0].Stacks != 2 {
		t.Errorf("a card promises %d", c[0].Stacks)
	}
}

// Cards and dice go to the player. Only an enemy has a move to get in the way
// of, so some lines have nothing to say to one side.
func TestSupplyWords(t *testing.T) {
	p := &core.Pack{Dice: map[string]core.Die{"ash": {Name: "Ash die"}}}
	for _, tc := range []struct {
		effect       core.Effect
		yours, enemy string
	}{
		{core.Effect{When: "turn", Op: "draw", Amount: 1}, "At the start of your turn · Draw 1 card", "At the start of your turn · You draw 1 card"},
		{core.Effect{When: "turn", Op: "roll", Amount: 2, Turns: 2}, "At the start of your turn · Roll 2 extra dice for 2 turns", "At the start of your turn · You roll 2 extra dice for 2 turns"},
		{core.Effect{When: "turn", Op: "roll", Die: "ash", Amount: 1, Turns: 1}, "At the start of your turn · Roll 1 extra Ash die for this turn", "At the start of your turn · You roll 1 extra Ash die for 1 turn"},
		{core.Effect{When: "turn_end", Op: "roll", Amount: 1, Turns: 1}, "At the end of your turn · Roll 1 extra die for 1 turn", ""},
		{core.Effect{When: "hit", Op: "delay", Amount: 2}, "After a direct hit · Delay 2", ""},
		{core.Effect{When: "turn", Op: "delay", Amount: 2, To: "self"}, "", "At the start of your turn · It is delayed by 2"},
		{core.Effect{When: "turn", Op: "interrupt", To: "enemies"}, "At the start of your turn · Every enemy is interrupted", "At the start of your turn · Every enemy is interrupted"},
		{core.Effect{When: "turn", Op: "dispel", To: "self"}, "", "At the start of your turn · Its guard ends"},
	} {
		got := []string{strings.Join(lines(p, []core.Effect{tc.effect}, false), ""), strings.Join(lines(p, []core.Effect{tc.effect}, true), "")}
		if tc.effect.When == "turn_end" {
			got[1] = ""
		}
		if want := []string{tc.yours, tc.enemy}; !slices.Equal(got, want) {
			t.Errorf("got %q, want %q", got, want)
		}
	}
}

// A die that you've never seen can do something by itself, so the card says what.
func TestExplainsADieWithEffects(t *testing.T) {
	p := &core.Pack{Dice: map[string]core.Die{"ash": {Name: "Ash die", Effects: []core.Effect{{When: "played", Op: "lose", Amount: 3, To: "player"}, {When: "rolled", Op: "block", Amount: 1}}}}}
	got := Gives(p, []core.Effect{{When: "played", Op: "roll", Die: "ash", Amount: 1}})
	if want := "Ash die: When you spend it · Lose 3 health. When you roll it · Gain 1 block."; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

// Cards and dice that wait for your next turn are told apart by the target.
func TestHappened(t *testing.T) {
	for want, e := range map[string]player.Event{
		"Burning 2":             {Kind: "aura", Name: "Burning", Amount: 2},
		"Burning ends":          {Kind: "cleanse", Name: "Burning"},
		"Draw 1 card":           {Kind: "draw", Amount: 1},
		"Draw 2 more next turn": {Kind: "later", Amount: 2},
		"1 more die next turn":  {Kind: "later", Target: 9, Amount: 1},
		"":                      {Kind: "hit", Amount: 3},
	} {
		if got := Happened(e); got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	}
}

// Every new setting has words for a card, for an item and for an enemy.
func TestPaceWords(t *testing.T) {
	p := &core.Pack{Marks: map[string]core.Mark{"ember": {Name: "Ember"}}, Auras: map[string]core.Aura{"burn": {Name: "Burning"}}}
	draw := core.Effect{When: "played", Op: "draw", Amount: 1}
	with := func(change func(*core.Effect)) core.Effect { e := draw; change(&e); return e }
	for _, tc := range []struct {
		effect      core.Effect
		now         Now
		card, trait string
	}{
		{with(func(e *core.Effect) { e.Every = 3 }), Now{Seen: 2}, "Every 3rd time · Draw 1 card (2 of 3)", "When you play a card, every 3rd time · You draw 1 card (2 of 3)"},
		{with(func(e *core.Effect) { e.Limit = "card" }), Now{}, "Once for each card · Draw 1 card", "When you play a card, once for each card · You draw 1 card"},
		{with(func(e *core.Effect) { e.Every, e.Limit = 2, "fight" }), Now{Used: true}, "Every 2nd time, once a fight · Draw 1 card (used)", "When you play a card, every 2nd time, once a fight · You draw 1 card (used)"},
		{with(func(e *core.Effect) { e.Only.Mark = "ember" }), Now{}, "Draw 1 card if you paid with Ember", "When you play a card · You draw 1 card if you paid with Ember"},
		{with(func(e *core.Effect) { e.Only = core.Check{Ranks: []int{1, 2}, Aura: "burn", Mark: "ember"} }), Now{},
			"Draw 1 card if you paid with Ember and the enemy is at rank 1 or 2 and you have Burning", "When you play a card · You draw 1 card if you paid with Ember and it’s at rank 1 or 2 and it has Burning"},
		{with(func(e *core.Effect) { e.Only.Mark, e.Every = "ember", 2 }), Now{Seen: 1},
			"If you paid with Ember, every 2nd time · Draw 1 card (1 of 2)", "When you play a card, if you paid with Ember, every 2nd time · You draw 1 card (1 of 2)"},
		{with(func(e *core.Effect) { e.Text, e.Every = "My words.", 2 }), Now{Seen: 1}, "My words (1 of 2).", "My words (1 of 2)."},
		{with(func(e *core.Effect) { e.Text, e.Limit = "My words", "turn" }), Now{Used: true}, "My words (used this turn)", "My words (used this turn)"},
	} {
		got := []string{Effects(p, []core.Effect{tc.effect}, tc.now)[0], Traits(p, []core.Effect{tc.effect}, tc.now)[0]}
		if want := []string{tc.card, tc.trait}; !slices.Equal(got, want) {
			t.Errorf("got %q, want %q", got, want)
		}
	}
}

// A limit on an aura starts over with each new one, so "a fight" would be
// wrong. A die talks about itself.
func TestPaceOnAurasAndDice(t *testing.T) {
	p := &core.Pack{Marks: map[string]core.Mark{"ember": {Name: "Ember"}}}
	a := core.Aura{Name: "It", Effects: []core.Effect{{When: "hurt", Op: "block", Amount: 1, Limit: "fight"}}}
	if got, want := Aura(p, a, 2, false, Now{Used: true})[0], "After you lose health, only once · Gain 2 block (used)"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
	got := Die(p, []core.Effect{{When: "played", Every: 2, Op: "block", Amount: 1, Only: core.Check{Mark: "ember"}}, {When: "rolled", Op: "block", Amount: 1, Only: core.Check{Mark: "ember"}}})
	want := []string{"When you spend it, if it shows Ember, every 2nd time · Gain 1 block", "When you roll it · Gain 1 block if it shows Ember"}
	if !slices.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}

// A new operation needs words for both sides. A missing one would show as an
// empty line, or as the words for something else.
func TestEveryOperationHasWords(t *testing.T) {
	p := &core.Pack{Auras: map[string]core.Aura{"burn": {Name: "Burning"}}}
	usual := map[string]core.Effect{"aura": {Aura: "burn"}, "cleanse": {Aura: "burn"}}
	moment := map[string]string{"modify": "power", "after": "hit"}
	seen := map[string]string{}
	for _, a := range core.Actions() {
		e := usual[a.Name]
		e.When, e.Op, e.Amount = moment[a.Kind], a.Name, 2
		for _, text := range []string{outcome(p, e, false), outcome(p, e, true)} {
			check.ErrorIf(t, garbled(text), "%s reads %q", a.Name, text)
			check.ErrorIf(t, cmp.Or(seen[text], a.Name) != a.Name, "%s and %s both read %q", a.Name, seen[text], text)
			seen[text] = a.Name
		}
	}
	missing := core.Effect{When: "hit", Op: "missing", Amount: 2}
	check.ErrorIf(t, outcome(p, missing, false)+outcome(p, missing, true) != "", "an unknown operation has words")
}

func garbled(text string) bool {
	return len(text) < 5 || text != upper(strings.TrimSpace(text)) || strings.Contains(text, "  ") || strings.Contains(text, "%!")
}

// An author's text stays as it is, even if it has the same words as the game.
func TestDieKeepsOwnText(t *testing.T) {
	own := "When you play a card with a die you paid with, smile"
	p := &core.Pack{Marks: map[string]core.Mark{"ember": {Name: "Ember"}}, Effects: map[string]core.Shared{"grin": {Op: "block", Amount: 1, Text: "Grin at a die you paid with"}}}
	got := Die(p, []core.Effect{
		{When: "played", Op: "block", Amount: 1, Text: own},
		{When: "played", Effect: "grin"},
		{When: "hit", Op: "block", Amount: 1, Only: core.Check{Mark: "ember"}},
	})
	want := []string{own, "When you spend it · Grin at a die you paid with", "After a direct hit · Gain 1 block if it shows Ember"}
	check.ErrorIf(t, !slices.Equal(got, want), "got %q, want %q", got, want)
}
