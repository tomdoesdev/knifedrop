package run

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"

	combat "knifedrop/engine/internal/fight/state"
	"knifedrop/internal/check"
)

// Cursed is a fight where playing Jab gives auras. Each test writes them, and
// what anything else does about them.
func cursed(t *testing.T, jab, auras string, changes ...string) *Run {
	t.Helper()
	return duel(t, append(changes, `name="Jab"`, `name="Jab",effects={`+jab+`}`, `damage=12`, `damage=1`,
		`classes = {`, `auras={`+auras+`},classes = {`, `hp=15, moves={"cut","cleave"}`, `hp=99, moves={"cut"}`,
		`deck={"jab","guard","haymaker","jab","guard","jab","haymaker","guard"}`, `deck={"jab","jab","jab","jab","jab","jab","jab","jab"}`,
		`damage=7`, `damage=1`, `health=50`, `health=99`)...)
}

const give = `{when="played",op="aura",aura="it",to="target"}`

// Lost gives the health that one enemy loses in each of the next turns. The
// forecast has to agree every time, and so does a saved copy.
func lost(t *testing.T, r *Run, foe, turns int) (out []int) {
	t.Helper()
	for range turns {
		c := choice(t, r, "end")
		f, err := r.Forecast(c)
		check.NoError(t, err)
		before, hp := r.View().Combat.Foes[foe].HP, r.View().HP
		r2 := restore(t, r)
		play(t, r2, c)
		play(t, r, c)
		v := r.View()
		loss := before - v.Combat.Foes[foe].HP
		check.ErrorIf(t, loss != f.Foes[foe].Later || hp-v.HP != f.Incoming || before-r2.View().Combat.Foes[foe].HP != loss,
			"lost %d and %d, forecast %+v", loss, hp-v.HP, f)
		out = append(out, loss)
	}
	replay(t, r)
	return out
}

// Mine lists the player's auras as they see them.
func mine(r *Run) string {
	var out []string
	for _, a := range r.View().Combat.Auras {
		out = append(out, fmt.Sprint(a.Name, " ", a.Stacks))
	}
	return strings.Join(out, " ")
}

func equal[T comparable](t *testing.T, name string, got, want []T) {
	t.Helper()
	check.ErrorIf(t, !slices.Equal(got, want), "%s: got %v, want %v", name, got, want)
}

// Two auras share one effect. Only the aura says how often it happens.
func TestTwoBleeds(t *testing.T) {
	bleed := `it={name="Bleeding",turns=6,effects={{effect="sting",when="turn",to="self"}}},
		slow={name="Slow bleed",turns=12,effects={{effect="sting",when="turn",every=4,to="self"}}}`
	r := cursed(t, give, bleed)
	play(t, r, attack(t, r))
	equal(t, "every turn", lost(t, r, 0, 8), []int{2, 2, 2, 2, 2, 2, 0, 0})
	r = cursed(t, strings.Replace(give, "it", "slow", 1), bleed)
	play(t, r, attack(t, r))
	equal(t, "every fourth", lost(t, r, 0, 13), []int{0, 0, 0, 2, 0, 0, 0, 2, 0, 0, 0, 2, 0})
}

// A bleed of 3 turns hurts three times, whoever gave it and whoever has it.
func TestThreeTurnsFromAnyone(t *testing.T) {
	bleed := `it={name="Bleeding",turns=3,effects={{op="lose",amount=5,when="turn",to="self"}}}`
	r := duel(t, `classes = {`, `auras={`+bleed+`},classes = {`, `health=50`, `health=99`,
		`moves = {`, `moves = { bite={name="Bite",damage=1,turns=1},wait={name="Wait",parts={{op="heal",amount=1}},turns=1},`,
		`hp=15, moves={"cut","cleave"}`, `hp=15, moves={"bite","wait","wait","wait","wait"}, effects={{when="hit",op="aura",aura="it",to="target"}}`)
	got := func() int {
		before := r.View().HP
		end(t, r)
		return before - r.View().HP
	}
	// Both enemies bite in the first turn, so the second adds a stack.
	equal(t, "from enemies", []int{got(), got(), got(), got()}, []int{12, 10, 10, 0})
	replay(t, r)
}

// One turn from you is over when your next turn starts. One from an enemy
// lasts for all of it.
func TestOneTurn(t *testing.T) {
	r := cursed(t, give, `it={name="Weak",text="Weak",turns=1}`)
	play(t, r, attack(t, r))
	check.ErrorIf(t, len(r.View().Combat.Foes[0].Auras) != 1, "not given")
	end(t, r)
	check.ErrorIf(t, len(r.View().Combat.Foes[0].Auras) != 0, "still there next turn")

	r = cursed(t, `{when="power",op="add",amount=0}`, `it={name="Weak",text="Weak",turns=1}`,
		`hp=15, moves={"cut","cleave"}`, `hp=15, moves={"cut","wait","wait"},effects={{when="hit",op="aura",aura="it",to="target"}}`,
		`moves = {`, `moves = { wait={name="Wait",parts={{op="heal",amount=1}},turns=1},`)
	end(t, r)
	r = restore(t, r)
	check.ErrorIf(t, len(r.View().Combat.Auras) != 1, "should last this turn")
	replay(t, r)
}

// Each way of getting an aura again, played twice with an idle turn between.
func TestAgain(t *testing.T) {
	for again, want := range map[string][]int{
		``:        {1, 2, 2, 2, 0},
		`restart`: {1, 1, 1, 1, 0},
		`extend`:  {1, 1, 1, 1, 1, 1, 0},
		`apart`:   {1, 2, 2, 1, 0},
	} {
		r := cursed(t, give, fmt.Sprintf(`it={name="Bleeding",turns=3,again="%s",effects={{op="lose",amount=1,when="turn",to="self"}}}`, again))
		target := jab(t, r, 0)
		got := lost(t, r, 0, 1)
		jab(t, r, target)
		got = append(got, lost(t, r, 0, len(want)-1)...)
		equal(t, again, got, want)
	}
}

// Jab plays the card that gives the aura at one enemy, drawing until it can.
func jab(t *testing.T, r *Run, at ID) ID {
	t.Helper()
	if at == 0 {
		at = r.View().Combat.Foes[0].ID
	}
	for _, c := range r.Choices() {
		if c.Action == "play" && c.Target == at && cardName(r, c.Source) == "Jab" {
			play(t, r, c)
			return at
		}
	}
	t.Fatal("no Jab to play")
	return 0
}

func cardName(r *Run, id ID) string {
	for _, c := range r.View().Combat.Hand {
		if c.ID == id {
			return c.Name
		}
	}
	return ""
}

// Renewing a slow bleed never puts it off, and it never goes past its limit.
func TestRenewalKeepsTheCount(t *testing.T) {
	r := cursed(t, give, `it={name="Slow",turns=9,most=2,effects={{op="lose",amount=3,when="turn",every=3,to="self"}}}`)
	target := jab(t, r, 0)
	got := lost(t, r, 0, 1)
	jab(t, r, target)
	got = append(got, lost(t, r, 0, 2)...)
	equal(t, "renewed", got, []int{0, 0, 6})
	check.ErrorIf(t, r.View().Combat.Foes[0].Auras[0].Stacks != 2, "stacks %+v", r.View().Combat.Foes[0].Auras)
}

// An aura can lose stacks, and ends without any.
func TestFading(t *testing.T) {
	five := strings.Replace(give, `to=`, `amount=5,to=`, 1)
	for rule, want := range map[string][]int{
		`fades="turn",effects={{op="lose",amount=1,when="turn",to="self"}}`:                                  {5, 4, 3, 2, 1, 0},
		`fades="effect",effects={{op="lose",amount=1,when="turn",every=2,to="self"}}`:                        {0, 5, 0, 4, 0, 3},
		`fades="amount",effects={{op="lose",amount=2,when="turn",to="self",flat=true}}`:                      {2, 2, 2, 0},
		`fades="turn",effects={{op="lose",amount=7,when="expire",to="self",flat=true}}`:                      {0, 0, 0, 0, 7, 0},
		`turns=2,effects={{op="lose",amount=1,when="timeout",to="self"}}`:                                    {0, 5, 0},
		`effects={{when="turn",script="deep",to="self",text="Lose twice its strength"}}`:                     {10, 10},
		`ends="attack",effects={{op="lose",amount=1,when="turn",to="self"}}`:                                 {0, 0},
		`effects={{op="lose",amount=1,when="turn",to="self",only={aura="it",least=6}}}`:                      {0, 0},
		`effects={{op="lose",amount=1,when="turn",to="self",only={aura="it",most=5}}}`:                       {5, 5},
		`tags={"bad"},effects={{op="lose",amount=1,when="turn",to="self",only={tag="bad"},text="It hurts"}}`: {5, 5},
	} {
		r := cursed(t, five, `it={name="Poison",`+rule+`}`, `scripts = {`, `scripts = { deep=function(n,see) return {op="lose",amount=2*see.self.auras.it.stacks} end,`)
		jab(t, r, 0)
		equal(t, rule, lost(t, r, 0, len(want)), want)
	}
}

// A barrier takes what it can from a hit, and no more than it has.
func TestBarrier(t *testing.T) {
	r := cursed(t, `{when="played",op="aura",aura="it",amount=10}`, `it={name="Barrier",fades="amount",effects={{when="incoming",op="reduce",amount=1}}}`,
		`damage=7, turns=1`, `damage=8, turns=1`)
	jab(t, r, 0)
	before := r.View().HP
	f, err := r.Forecast(choice(t, r, "end"))
	check.NoError(t, err)
	foes := r.View().Combat.Foes
	end(t, r)
	check.ErrorIf(t, f.Incoming != before-r.View().HP, "forecast %+v", f)
	total := 0
	for _, e := range foes {
		if e.Due == 1 {
			total += 8
		}
	}
	check.ErrorIf(t, before-r.View().HP != max(0, total-10), "lost %d of %d", before-r.View().HP, total)
	replay(t, r)
}

// The next hit ends it, even when it stops that hit. The one after lands.
func TestUntilTheNextHit(t *testing.T) {
	r := cursed(t, `{when="played",op="aura",aura="it"}`, `it={name="Parry",ends="hit",effects={{when="incoming",op="stop"}}}`)
	jab(t, r, 0)
	before := r.View().HP
	end(t, r)
	check.ErrorIf(t, before-r.View().HP != 1 || len(r.View().Combat.Auras) != 0, "lost %d with %+v", before-r.View().HP, r.View().Combat.Auras)
	replay(t, r)

	// A card that gives one again after using it leaves a new one.
	r = cursed(t, `{when="hit",op="aura",aura="it",to="target"}`, `it={name="Open",ends="hit",effects={{when="incoming",op="add",amount=10}}}`)
	first := r.View().Combat.Foes[0].HP
	target := jab(t, r, 0)
	jab(t, r, target)
	e := r.View().Combat.Foes[0]
	check.ErrorIf(t, first-e.HP != 12 || len(e.Auras) != 1 || e.Auras[0].Stacks != 1, "lost %d with %+v", first-e.HP, e.Auras)
	replay(t, r)
}

// What an enemy gave can die with it.
func TestUntilTheGiverDies(t *testing.T) {
	r := duel(t, append(foesEffects(`{when="hit",op="aura",aura="it",to="target"}`), `damage=12`, `damage=99`,
		`classes = {`, `auras={it={name="Held",ends="giver",text="Held"}},classes = {`)...)
	end(t, r)
	check.ErrorIf(t, len(r.View().Combat.Auras) != 1, "not given")
	giver := r.live.Combat.Auras[0].From
	r = restore(t, r)
	play(t, r, findCommand(t, r, func(c Command) bool { return c.Action == "play" && c.Target == giver }))
	check.ErrorIf(t, len(r.View().Combat.Auras) != 0, "outlived its giver")
	replay(t, r)
}

// An aura can answer being given, and being given again.
func TestGainedAndGrown(t *testing.T) {
	r := cursed(t, give, `it={name="Spark",effects={{when="gained",op="lose",amount=3,to="self"},{when="grown",op="lose",amount=10,to="self",flat=true}}}`)
	hp := r.View().Combat.Foes[0].HP
	target := jab(t, r, 0)
	check.ErrorIf(t, hp-r.View().Combat.Foes[0].HP != 4, "gained")
	jab(t, r, target)
	check.ErrorIf(t, hp-r.View().Combat.Foes[0].HP != 15, "grown")
	replay(t, r)
}

// A card does more against an enemy it has already hit this turn. The player
// learns that from the card, and never hears about the aura behind it.
func TestHiddenAura(t *testing.T) {
	r := cursed(t, `{when="power",op="add",amount=4,only={on="target",aura="secret"},text="Deal 4 more damage if you’ve already hit this enemy this turn"},
		{when="hit",op="aura",aura="secret",to="target"}`, `secret={name="Secret",hidden=true,turns=1}`)
	var shown []any
	hp := r.View().Combat.Foes[0].HP
	target := jab(t, r, 0)
	for _, c := range r.Choices() {
		if c.Target == target && cardName(r, c.Source) == "Jab" {
			f, err := r.Forecast(c)
			check.NoError(t, err)
			check.ErrorIf(t, f.Loss != 5, "forecast %+v", f)
			shown = append(shown, play(t, r, c), r.View())
			break
		}
	}
	check.ErrorIf(t, hp-r.View().Combat.Foes[0].HP != 6, "lost %d", hp-r.View().Combat.Foes[0].HP)
	shown = append(shown, end(t, r), r.View())
	text, err := json.Marshal(shown)
	check.NoError(t, err)
	check.ErrorIf(t, strings.Contains(strings.ToLower(string(text)), "secret"), "the name leaked")
	check.ErrorIf(t, strings.Contains(string(text), `"aura"`) || strings.Contains(string(text), `"cleanse"`), "a message about it leaked")
	check.ErrorIf(t, len(r.live.Combat.Foes[0].Auras) != 0, "lasted longer than the turn")
	replay(t, r)
}

// Checks can look at anyone.
func TestWhoHasIt(t *testing.T) {
	for only, want := range map[string]int{
		`on="target",aura="it"`:           2,
		`on="target",aura="it",none=true`: 0,
		`on="any",aura="it"`:              2,
		`on="all",aura="it"`:              0,
		`on="player",aura="it"`:           0,
		`aura="it",none=true`:             2,
		`on="target",aura="it",least=2`:   0,
	} {
		r := cursed(t, give+`,{when="hit",op="block",amount=2,only={`+only+`}}`, `it={name="Marked",text="Marked"}`)
		jab(t, r, 0)
		check.ErrorIf(t, r.View().Combat.Block != want, "%s gave %d", only, r.View().Combat.Block)
	}
}

// Cleansing takes what it names, or everything harmful, but never what the
// author keeps.
func TestCleansing(t *testing.T) {
	auras := `bad={name="Bad",harmful=true,text="Bad"},worse={name="Worse",harmful=true,kept=true,text="Worse"},good={name="Good",text="Good"}`
	get := func(key string) string { return fmt.Sprintf(`{when="played",op="aura",aura="%s",amount=3},`, key) }
	all := get("bad") + get("worse") + get("good")
	for cleanse, want := range map[string]string{
		`{when="played",op="cleanse"}`:                     "Worse 3 Good 3",
		`{when="played",op="cleanse",aura="good"}`:         "Bad 3 Worse 3",
		`{when="played",op="cleanse",aura="bad",amount=1}`: "Bad 2 Worse 3 Good 3",
	} {
		r := cursed(t, all+cleanse, auras)
		jab(t, r, 0)
		check.ErrorIf(t, mine(r) != want, "%s left %q", cleanse, mine(r))
		replay(t, r)
	}
}

// An aura on you answers every attack, and its giver can die from it.
func TestAuraEndsTheFight(t *testing.T) {
	r := cursed(t, `{when="played",op="aura",aura="it",to="enemies"}`, `it={name="Doom",turns=1,effects={{when="expire",op="lose",amount=99,to="self"}}}`)
	jab(t, r, 0)
	c := choice(t, r, "end")
	f, err := r.Forecast(c)
	check.NoError(t, err)
	check.ErrorIf(t, !f.Foes[0].Falls || !f.Foes[1].Falls, "forecast %+v", f)
	play(t, r, c)
	check.ErrorIf(t, r.View().Decision != Reward, "still fighting")
	replay(t, r)
}

// A step can change a first move, give an aura, or both, for several enemies.
func TestThreatGivesAuras(t *testing.T) {
	p := edited(t, func(s string) string {
		s = strings.Replace(s, `danger={{{enemy="bow",move="rush"}}}`, `danger={{{enemy="bow",move="rush",aura="angry",stacks=2},{enemy="shield",aura="secret",text="is harder to hurt"}}}`, 1)
		return strings.Replace(s, "classes = {", `auras={angry={name="Angry",turns=2,effects={{when="power",op="add",amount=3}}},secret={hidden=true,effects={{when="incoming",op="reduce",amount=2}}}},classes = {`, 1)
	})
	fresh := func() *Run {
		r, err := p.New(Start{Class: "shaman", Chapter: "vault", Seed: 7})
		check.NoError(t, err)
		return r
	}
	r := fresh()
	check.ErrorIf(t, !strings.Contains(r.View().NextDanger, "Angry 2") || !strings.Contains(r.View().NextDanger, "is harder to hurt"), "%q", r.View().NextDanger)
	for _, room := range [][2]string{{"bargain", "accept"}, {"shop", "buy"}, {"bargain", "accept"}, {"smith", "leave"}} {
		enter(t, r, room[0])
		play(t, r, choice(t, r, room[1]))
	}
	enter(t, r, "portal")
	r = restore(t, r)
	enter(t, r, "fight")
	r = restore(t, r)
	b := r.View().Combat
	for i, e := range r.live.Combat.Foes {
		shown, held := len(b.Foes[i].Auras), len(e.Auras)
		want := map[string][2]int{"bow": {1, 1}, "shield": {0, 1}, "keeper": {0, 0}}[e.Key]
		check.ErrorIf(t, [2]int{shown, held} != want, "%s shows %d of %d", e.Key, shown, held)
	}
	replay(t, r)
}

// Saved auras have to make sense.
func TestInvalidAuras(t *testing.T) {
	for name, breakIt := range map[string]func(*battle){
		"unknown":     func(b *battle) { b.Foes[0].Auras[0].Key = "nothing" },
		"no stacks":   func(b *battle) { b.Foes[0].Auras[0].Stacks = 0 },
		"no time":     func(b *battle) { b.Foes[0].Auras[0].Turns = 0 },
		"copied":      func(b *battle) { b.Auras = slices.Clone(b.Foes[0].Auras) },
		"wrong count": func(b *battle) { b.Note(combat.EffectKey{ID: b.Foes[0].Auras[0].ID}).Seen = -1 },
		"early use":   func(b *battle) { b.Note(combat.EffectKey{ID: b.Foes[0].Auras[0].ID}).Used = b.Turn + 1 },
		"nobody’s":    func(b *battle) { b.Note(combat.EffectKey{}).Seen = 1 },
	} {
		r := cursed(t, give, `it={name="Slow",turns=3,effects={{op="lose",amount=3,when="turn",every=3,to="self"}}}`)
		jab(t, r, 0)
		breakIt(r.live.Combat)
		data, err := r.Save()
		check.NoError(t, err)
		_, err = r.content.Restore(data)
		check.ErrorIf(t, err == nil, "accepted %s", name)
	}
}
