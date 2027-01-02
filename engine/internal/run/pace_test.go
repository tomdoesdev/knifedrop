package run

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	combat "knifedrop/engine/internal/fight/state"
	"knifedrop/engine/internal/words"
	"knifedrop/internal/check"
)

// Blocks counts how often something gave block in each of some plays.
func blocks(t *testing.T, r *Run, plays int) (out []int) {
	t.Helper()
	for range plays {
		out = append(out, len(only(told(t, r, attack(t, r)), "block")))
	}
	return out
}

// Items and enemies count, and each copy has its own count. Told checks that
// a save keeps it and that the forecast agrees. Auras have tests of their own.
func TestEveryThirdTime(t *testing.T) {
	third := func(when string) string { return `effects={{when="` + when + `",every=3,op="block",amount=1}}` }
	for name, changes := range map[string][]string{
		"item":  carrying(third("played")),
		"items": append([]string{`ability="turn"}`, `ability="turn",gear={"it","it"}}`}, carrying(third("played"))[2:]...),
		"enemy": {`hp=15, moves={"cut","cleave"}`, `hp=99, moves={"cut"},` + third("struck")},
	} {
		r := supplied(t, eightJabs, changes...)
		want := map[string][]int{"item": {0, 0, 1, 0}, "items": {0, 0, 2, 0}, "enemy": {0, 0, 1, 0}}[name]
		equal(t, name, blocks(t, r, 4), want)
		told(t, r, choice(t, r, "end"))
		equal(t, name+" next turn", blocks(t, r, 3), []int{0, want[2], 0})
	}
}

// Each copy of a card and each die has a count of its own.
func TestCopiesCountApart(t *testing.T) {
	const second = `{when="played",every=2,op="block",amount=1}`
	r := supplied(t, `"jab","jab"`, `name="Jab"`, `name="Jab",effects={`+second+`}`)
	equal(t, "first turn", blocks(t, r, 2), []int{0, 0})
	told(t, r, choice(t, r, "end"))
	equal(t, "second turn", blocks(t, r, 2), []int{1, 1})

	r = supplied(t, eightJabs, bound(second, "Cinder")...)
	cinder := func() Command {
		return findCommand(t, r, func(c Command) bool {
			return c.Action == "play" && slices.ContainsFunc(r.View().Combat.Rolls, func(x Roll) bool { return x.ID == c.Roll && x.MarkID == "ember" })
		})
	}
	for _, want := range []int{0, 1, 0} {
		got := len(only(told(t, r, cinder()), "block"))
		check.ErrorIf(t, got != want, "the die gave %d, want %d", got, want)
		told(t, r, choice(t, r, "end"))
	}
}

// Two rolls in one card, and then another card and another turn.
func TestLimits(t *testing.T) {
	for limit, want := range map[string][]int{``: {2, 2, 2}, `,limit="card"`: {1, 1, 1}, `,limit="turn"`: {1, 0, 1}, `,limit="fight"`: {1, 0, 0}} {
		gives := `effects={{when="rolled",op="block",amount=1,only={aura="on"}` + limit + `}}`
		r := supplied(t, eightJabs, append(carrying(gives),
			`name="Jab"`, `name="Jab",extradice=2,effects={{when="played",op="aura",aura="on",turns=1}}`,
			`classes = {`, `rules={maxdice=10},auras={on={name="On",text="x"}},classes = {`)...)
		got := blocks(t, r, 2)
		told(t, r, choice(t, r, "end"))
		got = append(got, blocks(t, r, 1)...)
		equal(t, limit, got, want)
	}
}

// An effect that sets itself off again stops at its limit, and not at the
// most reactions.
func TestLimitStopsALoop(t *testing.T) {
	r := supplied(t, eightJabs, append(carrying(`effects={{when="rolled",op="roll",amount=1,limit="turn"}}`), `name="Jab"`, `name="Jab",extradice=1`)...)
	check.ErrorIf(t, len(r.View().Combat.Rolls) != 5, "started with %d dice", len(r.View().Combat.Rolls))
	steps := told(t, r, attack(t, r))
	check.ErrorIf(t, len(only(steps, "roll")) != 1, "%+v", steps)
	told(t, r, choice(t, r, "end"))
	check.ErrorIf(t, len(r.View().Combat.Rolls) != 7, "then %d dice", len(r.View().Combat.Rolls))
}

// Only an attack that lands uses up a change to its size.
func TestLimitOnAHit(t *testing.T) {
	r := supplied(t, eightJabs, carrying(`effects={{when="power",op="add",amount=5,limit="turn"},{when="incoming",op="stop",limit="turn"}}`)...)
	check.ErrorIf(t, r.View().Combat.Foes[0].Damage != 0, "the move shows %d", r.View().Combat.Foes[0].Damage)
	hp := r.View().HP
	for _, want := range []int{6, 1, 1} {
		c := attack(t, r)
		f, err := r.Forecast(c)
		check.NoError(t, err)
		hits := only(told(t, r, c), "hit")
		check.ErrorIf(t, hits[0].Amount != want || f.Loss != want, "hit for %d, told %d, want %d", hits[0].Amount, f.Loss, want)
	}
	told(t, r, choice(t, r, "end"))
	check.ErrorIf(t, r.View().HP != hp-1, "one of two attacks should land: %d of %d", r.View().HP, hp)
}

// An attack can end the fight while something still counts attacks.
func TestCountingAnAttackThatKills(t *testing.T) {
	counts := `effects={{when="power",every=2,op="add",amount=1},{when="incoming",limit="turn",op="reduce",amount=1}}`
	r := supplied(t, eightJabs, append(carrying(counts), `health=50`, `health=1`)...)
	told(t, r, choice(t, r, "end"))
	check.ErrorIf(t, r.View().Decision != Defeat, "still alive")

	r = supplied(t, eightJabs, append(carrying(counts), `hp=15, moves={"cut","cleave"}`, `hp=1, moves={"cut"}`)...)
	told(t, r, payWith(t, r, "", 1))
	told(t, r, payWith(t, r, "", 2))
	check.ErrorIf(t, r.View().Decision != Reward, "the fight goes on")
}

// A limit waits for a move that the effect can do something to.
func TestNothingHappenedIsNotAUse(t *testing.T) {
	r := supplied(t, eightJabs, carrying(`effects={{when="hit",op="interrupt",limit="fight"}}`)...)
	told(t, r, attack(t, r))
	check.ErrorIf(t, strings.Contains(r.View().Gear[0].Text, "used"), "a move that can't be stopped used it up: %s", r.View().Gear[0].Text)
	r.live.Combat.Foes[0].Opening = "brace"
	steps := told2(t, r, attack(t, r))
	check.ErrorIf(t, len(only(steps, "interrupt")) != 1, "%+v", steps)
	check.ErrorIf(t, !strings.Contains(r.View().Gear[0].Text, "(used)"), "text: %s", r.View().Gear[0].Text)
}

// Told2 is for a fight that the test has changed, which a replay can't copy.
func told2(t *testing.T, r *Run, c Command) []Step {
	t.Helper()
	_, err := r.Forecast(c)
	check.NoError(t, err)
	return play(t, r, c)
}

func payWith(t *testing.T, r *Run, mark string, rank int) Command {
	t.Helper()
	b := r.View().Combat
	return findCommand(t, r, func(c Command) bool {
		return c.Action == "play" && c.Target == b.Foes[rank-1].ID && slices.ContainsFunc(b.Rolls, func(x Roll) bool { return x.ID == c.Roll && x.MarkID == mark })
	})
}

// The same check works for a card, an item, a die and an enemy.
func TestMarkSetsOffAnything(t *testing.T) {
	marked := `effects={{when="played",op="block",amount=2,only={mark="ember"}}}`
	for name, changes := range map[string][]string{
		"card":  {`name="Jab"`, `name="Jab",` + marked},
		"item":  carrying(marked),
		"enemy": {`hp=15, moves={"cut","cleave"}`, `hp=99, moves={"cut"},` + strings.Replace(marked, "{{", `{{to="player",`, 1)},
	} {
		r := supplied(t, eightJabs, changes...)
		for mark, want := range map[string]int{"": 0, "ember": 1} {
			got := len(only(told(t, r, payWith(t, r, mark, 1)), "block"))
			if name == "enemy" {
				want *= 2
			}
			check.ErrorIf(t, got != want, "%s with %q: %d, want %d", name, mark, got, want)
		}
	}
}

// A die only asks about itself, even when another die pays too.
func TestDieAsksAboutItself(t *testing.T) {
	r := supplied(t, eightJabs, twoDice(`{when="played",op="block",amount=1,only={mark="ember"}}`)...)
	steps := told(t, r, findCommand(t, r, func(c Command) bool {
		return c.Action == "play" && slices.ContainsFunc(r.View().Combat.Rolls, func(x Roll) bool { return c.Pays(x.ID) && x.MarkID == "ember" })
	}))
	check.ErrorIf(t, len(only(steps, "block")) != 0, "%+v", steps)
}

// What a die will show is a secret until it lands. One with the same mark on
// every face isn't.
func TestForecastOfAMark(t *testing.T) {
	gives := carrying(`effects={{when="rolled",op="heal",amount=1,only={mark="ember"}}}`)
	for name, tc := range map[string]struct {
		die  string
		open bool
	}{
		"plain":  {`name="Bone die"`, false},
		"marked": {`name="Bone die",marks={"ember","","","","",""}`, true},
	} {
		r := supplied(t, eightJabs, append(slices.Clone(gives), `name="Bone die"`, tc.die)...)
		f, err := r.Forecast(choice(t, r, "end"))
		check.NoError(t, err)
		check.ErrorIf(t, f.Open != tc.open, "%s: %+v", name, f)
		told(t, r, choice(t, r, "end"))
	}
}

// The first Bone die rolls 1, then 4 on loan. Its binding must see the
// second roll alone, even though the first is still in the tray.
func TestBindingOnABorrowedRoll(t *testing.T) {
	for marks, want := range map[string]int{
		`"ember","","","","",""`: 0,
		`"","","","ember","",""`: 1,
	} {
		effects := bound(`{when="rolled",op="block",amount=3,only={mark="ember"}}`, "Bone")
		r := supplied(t, eightJabs, append(effects, `bone={`, `bone={marks={`+marks+`},`)...)
		first := rolled(r)[0]
		c := findCommand(t, r, func(c Command) bool { return c.Action == "borrow" && c.Source == first.Die })
		f, err := r.Forecast(c)
		check.NoError(t, err)
		check.ErrorIf(t, !f.Open, "the new face is still hidden")
		steps := told(t, r, c)
		tray := rolled(r)
		next := tray[len(tray)-1]
		check.ErrorIf(t, first.ID == next.ID || first.Die != next.Die || first.Value != 1 || next.Value != 4, "rolls %v", values(tray))
		check.ErrorIf(t, len(gains(steps)) != want, "marks %s gave %v", marks, gains(steps))
	}
}

func TestPlaceSetsOffAnything(t *testing.T) {
	r := supplied(t, eightJabs, carrying(`effects={{when="hit",op="block",amount=1,only={ranks={2}}}}`)...)
	for rank, want := range []int{0, 1} {
		got := len(only(told(t, r, payWith(t, r, "", rank+1)), "block"))
		check.ErrorIf(t, got != want, "rank %d: %d", rank+1, got)
	}
	r = supplied(t, eightJabs, `hp=15, moves={"cut","cleave"}`, `hp=99, moves={"cut"},effects={{when="turn",op="lasting",amount=3,only={ranks={2}}}}`)
	b := r.View().Combat
	equal(t, "their own place", []int{b.Foes[0].Lasting, b.Foes[1].Lasting}, []int{0, 3})
}

// Two beads and a hook touch in the sack. A bead gains from each hook.
func TestNeighbours(t *testing.T) {
	near := func(kind string, amount int) func(string) string {
		return func(s string) string {
			return strings.Replace(s, `{when="turn",op="block",amount=1}`, fmt.Sprintf(`{when="turn",op="block",amount=%d,near={%sadd=2}}`, amount, kind), 1)
		}
	}
	for name, tc := range map[string]struct {
		kind   string
		amount int
		finds  []string
		want   int
		text   string
	}{
		"alone":      {`kind="hook",`, 1, []string{"bead"}, 1, "Gain 1 block, plus 2 for each hook touching it."},
		"a hook":     {`kind="hook",`, 1, []string{"hook", "hook", "bead"}, 3 + 3 + 3, "Gain 1 block, plus 2 for each hook touching it (now 3)."},
		"only one":   {`kind="hook",`, 1, []string{"hook", "hook", "bead", "bead"}, 3 + 3 + 3 + 3, "(now 3)."},
		"anything":   {``, 0, []string{"hook", "hook", "bead", "bead"}, 3 + 3 + 4 + 4, "Gain 2 block for each item touching it (now 4)."},
		"nothing":    {``, 0, []string{"bead"}, 0, "Gain 2 block for each item touching it."},
		"not a hook": {`kind="charm",`, 1, []string{"hook", "hook", "bead"}, 3 + 3 + 1, "for each charm touching it."},
	} {
		r := baggedWith(t, near(tc.kind, tc.amount), tc.finds...)
		g := r.View().Gear
		check.ErrorIf(t, !strings.Contains(g[len(g)-1].Text, tc.text), "%s: %s", name, g[len(g)-1].Text)
		check.ErrorIf(t, blocked(t, r) != tc.want, "%s: %d, want %d", name, blocked(t, r), tc.want)
	}
}

// Moving an item away takes its help with it. A slot has no neighbours.
func TestNeighboursMove(t *testing.T) {
	r := baggedWith(t, func(s string) string {
		return strings.Replace(s, `{when="turn",op="block",amount=1}`, `{when="turn",op="block",amount=1,near={add=2}}`, 1)
	}, "hook", "bead", "bead")
	g := r.View().Gear
	check.ErrorIf(t, blocked(t, r) != 3+3+3, "side by side: %d", blocked(t, r))
	play(t, r, Command{Number: r.live.Number, Action: "unequip", Source: g[2].ID})
	check.ErrorIf(t, blocked(t, r) != 3+1, "in the backpack: %d", blocked(t, r))
	check.ErrorIf(t, strings.Contains(r.View().Gear[1].Text+r.View().Gear[2].Text, "now"), "%+v", r.View().Gear)
	put(t, r, g[2].ID, place{Container: "sack", Y: 2})
	check.ErrorIf(t, blocked(t, r) != 3+1+1, "apart: %d", blocked(t, r))
}

// A script can look at whatever the player can, and the numbers agree.
func TestScriptSees(t *testing.T) {
	for what, want := range map[string]func(View) int{
		`#see.hand`:                   func(v View) int { return len(v.Combat.Hand) },
		`see.hand[1].damage`:          func(View) int { return 1 },
		`#see.dice`:                   func(v View) int { return len(v.Combat.Rolls) },
		`see.dice[1].value`:           func(v View) int { return v.Combat.Rolls[0].Value },
		`see.draw`:                    func(v View) int { return v.Combat.Draw },
		`see.discard+1`:               func(v View) int { return v.Combat.Discard + 1 },
		`see.turn`:                    func(v View) int { return v.Combat.Turn },
		`see.player.health`:           func(v View) int { return v.HP },
		`see.player.maxhealth`:        func(v View) int { return v.MaxHP },
		`see.enemies[2].rank`:         func(View) int { return 2 },
		`see.enemies[2].health`:       func(v View) int { return v.Combat.Foes[1].HP },
		`see.enemies[1].turns`:        func(v View) int { return v.Combat.Foes[0].Due },
		`see.enemies[1].damage`:       func(v View) int { return v.Combat.Foes[0].Damage },
		`#see.deck`:                   func(v View) int { return len(v.Deck) },
		`#see.items`:                  func(v View) int { return len(v.Gear) },
		`see.items[1].item=="it"`:     nil,
		`see.hand[1].card=="jab"`:     nil,
		`see.enemies[1].move=="cut"`:  nil,
		`see.card==nil`:               nil,
		`see.enemies[1].enemy==nil`:   func(View) int { return 0 },
		`#see.paid==0`:                nil,
		`see.threat==0`:               nil,
		`see.coins==0`:                nil,
		`see.draw==0 and see.gone==0`: func(View) int { return 0 },
	} {
		amount := what
		if strings.Contains(what, "==") {
			amount = `(` + what + `) and 1 or 0`
		}
		if want == nil {
			want = func(View) int { return 1 }
		}
		r := supplied(t, eightJabs+`,`+eightJabs, append(carrying(`effects={{when="turn_end",script="look",to="self",text="x"}}`),
			`scripts = {`, `scripts = {look=function(n,see) return {op="lasting",amount=`+amount+`} end,`)...)
		n, c := want(r.View()), choice(t, r, "end")
		f, err := r.Forecast(c)
		check.NoError(t, err)
		check.ErrorIf(t, f.Open, "%s: nothing is hidden here", what)
		got := 0
		for _, s := range only(told(t, r, c), "lasting") {
			got += s.Amount
		}
		check.ErrorIf(t, got != n, "%s: %d, want %d", what, got, n)
	}
}

// A script can see what you paid with and played.
func TestScriptSeesThePlay(t *testing.T) {
	r := supplied(t, eightJabs, append(carrying(`effects={{when="played",script="look",to="self",text="x"}}`),
		`scripts = {`, `scripts = {look=function(n,see) if see.card.card=="jab" and see.paid[1].mark=="ember" and see.target.rank==2 then return {op="block",amount=see.paid[1].value} end return {} end,`)...)
	c := payWith(t, r, "ember", 2)
	value := 0
	for _, x := range r.View().Combat.Rolls {
		if x.ID == c.Roll {
			value = x.Value
		}
	}
	got := only(told(t, r, c), "block")
	check.ErrorIf(t, len(got) != 1 || got[0].Amount != value, "%+v, want %d", got, value)
}

// What you draw is hidden until you play. So a forecast is open if a script
// looks at your hand after that, and it never refuses the play, which would
// say what you drew.
func TestScriptAfterADraw(t *testing.T) {
	for look, open := range map[string]bool{`#see.hand`: true, `see.player.health`: false, `see.draw`: true} {
		r := supplied(t, eightJabs, `name="Jab"`, `name="Jab",effects={{when="played",op="draw",amount=1},{when="played",script="look",text="x"}}`,
			`scripts = {`, `scripts = {look=function(n,see) return {op="block",amount=`+look+`} end,`)
		f, err := r.Forecast(attack(t, r))
		check.NoError(t, err)
		check.ErrorIf(t, f.Open != open, "%s: open %t", look, f.Open)
		told(t, r, attack(t, r))
	}
	r := supplied(t, eightJabs+`,`+eightJabs, `name="Jab"`, `name="Jab",effects={{when="played",op="draw",amount=1},{when="played",script="look",text="x"}}`,
		`scripts = {`, `scripts = {look=function(n,see) return {op="block",amount=-#see.hand} end,`)
	_, err := r.Play(attack(t, r))
	check.NoError(t, err)
}

// Players can see how far along an effect is, and so can whoever reads a save.
func TestProgressIsShown(t *testing.T) {
	r := supplied(t, eightJabs, carrying(`effects={{when="played",every=3,op="block",amount=1},{when="played",op="block",amount=2,limit="turn"}}`)...)
	text := func() string { return restore(t, r).View().Gear[0].Text }
	check.ErrorIf(t, text() != "When you play a card, every 3rd time · Gain 1 block. When you play a card, once a turn · Gain 2 block.", "%s", text())
	told(t, r, attack(t, r))
	check.ErrorIf(t, text() != "When you play a card, every 3rd time · Gain 1 block (1 of 3). When you play a card, once a turn · Gain 2 block (used this turn).", "%s", text())
	told(t, r, choice(t, r, "end"))
	check.ErrorIf(t, strings.Contains(text(), "used") || !strings.Contains(text(), "(1 of 3)"), "%s", text())
}

// The loader explains what could never work.
func TestAuthorsHearAboutPace(t *testing.T) {
	gear := func(s string) []string {
		return []string{`effects={{when="turn",op="block",amount=2}}`, `effects={` + s + `}`}
	}
	for problem, c := range map[string][]string{
		"unknown value for limit: week":           gear(`{when="played",op="block",amount=1,limit="week"}`),
		"every must be 2 or more":                 gear(`{when="played",op="block",amount=1,every=-2}`),
		"gained only comes once":                  {`classes = {`, `auras={it={name="It",effects={{when="gained",op="block",amount=1,every=2}}}},classes = {`},
		"died only comes once":                    {`hp=15,`, `hp=15,effects={{when="died",op="lose",amount=1,to="player",limit="fight"}},`},
		"turn only comes once a turn":             gear(`{when="turn",op="block",amount=1,limit="turn"}`),
		"unknown reference gold":                  gear(`{when="played",op="block",amount=1,only={mark="gold"}}`),
		"turn has no die":                         gear(`{when="turn",op="block",amount=1,only={mark="ember"}}`),
		"struck has no die":                       gear(`{when="struck",op="block",amount=1,only={mark="ember"}}`),
		"hit has no die":                          {`hp=15,`, `hp=15,effects={{when="hit",op="block",amount=1,only={mark="ember"}}},`},
		"turn has no enemy":                       gear(`{when="turn",op="block",amount=1,only={ranks={1}}}`),
		"each rank once, from 1 to 6":             gear(`{when="hit",op="block",amount=1,only={ranks={7}}}`),
		"need an aura or a tag":                   gear(`{when="hit",op="block",amount=1,only={ranks={1},least=2}}`),
		"only an item has neighbours":             {`name="Jab"`, `name="Jab",effects={{when="played",op="block",amount=1,near={add=1}}}`},
		"near needs a number to add":              gear(`{when="turn",op="block",amount=1,near={kind=""},every=2},{when="turn",op="block",amount=1,near={add=-1}}`),
		"no gear is the kind sword":               gear(`{when="turn",op="block",amount=1,near={kind="sword",add=1}}`),
		"near needs an operation":                 gear(`{when="hit",op="interrupt",near={add=1}}`),
		"aura needs an amount to use near":        {`classes = {`, `auras={it={name="It",text="x"}},classes = {`, `effects={{when="turn",op="block",amount=2}}`, `effects={{when="turn",op="aura",aura="it",near={add=1}}}`},
		"its script needs a target, so ":          {`name="Guard"`, `name="Guard",effects={{when="played",script="look",text="x"}}`, `scripts = {`, `scripts = {look=function(n,see) return {op="damage",amount=#see.hand+1} end,`},
		"struck doesn’t come from a card":         gear(`{when="struck",op="block",amount=1,limit="card"}`),
		"so it can’t use every":                   {`name="Jab"`, `name="Jab",once=true,effects={{when="played",every=2,op="block",amount=1}}`},
		"no die that pays for this card can show": {`art="jab", cost="any"`, `art="jab", cost="free",effects={{when="played",op="block",amount=1,only={mark="ember"}}}`},
		"this card never reaches those ranks":     {`name="Jab"`, `name="Jab",ranks={1},effects={{when="played",op="block",amount=1,only={ranks={2}}}}`},
		"never goes in a grid":                    gear(`{when="turn",op="block",amount=1,near={add=1}}`),
		"because players read it":                 {`marks = {`, `marks = {plain={},`},
	} {
		_, err := loaded(strings.NewReplacer(c...).Replace)
		check.ErrorIf(t, err == nil || !strings.Contains(err.Error(), problem), "want %q, got %v", problem, err)
	}
}

// A count or a limit only moves when something could happen. These can't.
func TestNothingToDo(t *testing.T) {
	for name, effect := range map[string]string{
		"cleanse": `{when="played",op="cleanse",limit="fight"}`,
		"heal":    `{when="played",op="heal",amount=3,limit="fight"}`,
		"draw":    `{when="played",op="draw",amount=1,limit="fight"}`,
		"roll":    `{when="played",op="roll",amount=1,limit="fight"}`,
		"aura":    `{when="played",op="aura",aura="it",limit="fight"},{when="turn",op="aura",aura="it"}`,
	} {
		r := supplied(t, fourJabs, append(carrying(`effects={`+effect+`}`), `classes = {`,
			`rules={maxdice=4},auras={it={name="It",text="x",most=1,again="apart"}},classes = {`)...)
		told(t, r, attack(t, r))
		check.ErrorIf(t, strings.Contains(r.View().Gear[0].Text, "used"), "%s did nothing: %s", name, r.View().Gear[0].Text)
	}
}

// PayTwice borrows a die and then pays with both of its rolls.
func payTwice(t *testing.T, r *Run) []Step {
	t.Helper()
	d := r.live.Hero.Dice[0].ID
	told(t, r, findCommand(t, r, func(c Command) bool { return c.Action == "borrow" && c.Source == d }))
	var ids []ID
	for i := range r.live.Combat.Rolled {
		if x := &r.live.Combat.Rolled[i]; x.Die.ID == d {
			x.Face = len(ids) + 1
			ids = append(ids, x.ID)
		}
	}
	return told2(t, r, findCommand(t, r, func(c Command) bool { return c.Action == "play" && c.Pays(ids[0]) && c.Pays(ids[1]) }))
}

func twoDice(effects string) []string {
	return append(bound(effects, "Bone"), `art="jab", cost="any"`, `art="jab", cost="any and any"`)
}

// Both rolls of a borrowed die can change the same attack. They still share a
// count and a limit, and each only answers for its own mark.
func TestOneDiePaysTwice(t *testing.T) {
	for how, want := range map[string]int{``: 11, `,limit="card"`: 6, `,limit="turn"`: 6, `,limit="fight"`: 6, `,every=2`: 6, `,every=3`: 1} {
		r := supplied(t, eightJabs, twoDice(`{when="power",op="add",amount=5`+how+`}`)...)
		got := only(payTwice(t, r), "hit")[0].Amount
		check.ErrorIf(t, got != want, "%q: hit for %d, want %d", how, got, want)
	}
	r := supplied(t, eightJabs, append(twoDice(`{when="played",op="block",amount=1,only={mark="ember"}}`), `bone={`, `bone={marks={"ember","","","","",""},`)...)
	check.ErrorIf(t, len(only(payTwice(t, r), "block")) != 1, "the plain roll counted too")
}

// The number on a move is the one that lands, even if a script looks at the
// move. During an attack, it sees that attack.
func TestScriptSeesTheAttack(t *testing.T) {
	for _, what := range []string{`see.target.damage`, `see.target.turns+1`, `see.enemies[1].damage`, `see.target.move=="cut" and 3 or 0`} {
		r := supplied(t, eightJabs, append(carrying(`effects={{when="incoming",script="look",text="x"}}`),
			`hp=15, moves={"cut","cleave"}`, `hp=99, moves={"cut","cleave"}`, `damage=15, turns=2`, `damage=9, turns=2`,
			`scripts = {`, `scripts = {look=function(n,see) return {op="add",amount=`+what+`} end,`)...)
		shown := r.View().Combat.Foes[0].Damage
		got := only(told(t, r, choice(t, r, "end")), "hurt")[0].Amount
		check.ErrorIf(t, got != shown, "%s: the move shows %d and hits for %d", what, shown, got)
	}
}

// Redrawing is a hidden draw too.
func TestScriptAfterARedraw(t *testing.T) {
	r := supplied(t, eightJabs, append(carrying(`effects={{when="turn_end",script="look",to="player",text="x"}}`),
		`scripts = {`, `scripts = {look=function(n,see) return {op="block",amount=#see.hand} end,`)...)
	f, err := r.Forecast(findCommand(t, r, func(c Command) bool { return c.Action == "redraw" }))
	check.NoError(t, err)
	check.ErrorIf(t, !f.Open, "a certain forecast of hidden cards")
}

// What was only rolled hasn't paid for the card.
func TestLandingIsNotPaying(t *testing.T) {
	r := supplied(t, eightJabs, append(carrying(`effects={{when="rolled",op="damage",amount=1,to="enemies",limit="fight",only={aura="on"}},{when="fallen",op="lasting",amount=1,only={mark="ember"}}}`),
		`hp=15, moves={"cut","cleave"}`, `hp=2, moves={"cut"}`, `classes = {`, `auras={on={name="On",text="x"}},classes = {`,
		`name="Jab"`, `name="Jab",effects={{when="hit",op="aura",aura="on"},{when="hit",op="roll",die="cinder",amount=1}}`)...)
	steps := told(t, r, payWith(t, r, "", 1))
	check.ErrorIf(t, len(only(steps, "lasting")) != 0, "a plain die paid: %+v", steps)
}

// An attack that something stopped doesn't use up a bonus to it.
func TestStoppedAttackKeepsABonus(t *testing.T) {
	r := supplied(t, eightJabs, append(carrying(`effects={{when="power",op="add",amount=5,limit="fight"}}`),
		`hp=15, moves={"cut","cleave"}`, `hp=99, moves={"cut"},effects={{when="incoming",op="stop",limit="fight"}}`)...)
	for _, want := range []int{0, 6, 1} {
		got := only(told(t, r, payWith(t, r, "", 1)), "hit")[0].Amount
		check.ErrorIf(t, got != want, "hit for %d, want %d", got, want)
	}
}

// A mark is only a secret if some faces show it and some don't, and only if
// the rest of the check is true.
func TestWhenAMarkIsASecret(t *testing.T) {
	const all = `marks={"ember","ember","ember","ember","ember","ember"}`
	const one = `marks={"ember","","","","",""}`
	for name, tc := range map[string]struct {
		die, only string
		open      bool
	}{
		"every face": {all, `mark="ember"`, false},
		"no face":    {strings.ReplaceAll(one, "ember", "frost"), `mark="ember"`, false},
		"one face":   {one, `mark="ember"`, true},
		"no aura":    {one, `mark="ember",aura="never"`, false},
		"used":       {one, `mark="ember"`, false},
	} {
		r := supplied(t, eightJabs, append(carrying(`effects={{when="rolled",op="lasting",amount=1`+map[bool]string{true: `,limit="fight"`}[name == "used"]+`,only={`+tc.only+`}}}`),
			`name="Bone die"`, `name="Bone die",`+tc.die, `marks = {`, `marks = {frost={name="Frost"},`,
			`classes = {`, `auras={never={name="Never",text="x"}},classes = {`)...)
		if name == "used" {
			r.live.Combat.Note(combat.EffectKey{ID: r.live.Hero.Gear[0].ID}).Used = 1
		}
		f, err := r.Forecast(choice(t, r, "end"))
		check.NoError(t, err)
		check.ErrorIf(t, f.Open != tc.open, "%s: open %t", name, f.Open)
	}
}

// The enemy that gave you something can die and leave its place to another.
// Then there's nobody to look at, and least of all you.
func TestScriptSeesNobody(t *testing.T) {
	r := supplied(t, eightJabs, append(carrying(`effects={{when="hurt",script="look",to="self",text="x"}}`),
		`team={"warrior","warrior"}`, `team={"warrior","bow"}`,
		`hp=15, moves={"cut","cleave"}`, `hp=1, moves={"cut"},effects={{when="turn",op="aura",aura="bleed",to="player"}}`,
		`moves={"volley","cut"}`, `moves={"call"}`, `moves = {`, `moves = {call={name="Call",turns=1,summon="warrior"},`,
		`classes = {`, `auras={bleed={name="Bleed",turns=9,effects={{when="turn",op="lose",amount=1,to="self"}}}},classes = {`,
		`scripts = {`, `scripts = {look=function(n,see) return {op="lasting",amount=see.target.health} end,`)...)
	told(t, r, payWith(t, r, "", 1))
	steps := told(t, r, choice(t, r, "end"))
	check.ErrorIf(t, len(only(steps, "hurt"))+len(only(steps, "lose")) == 0, "no bleeding: %+v", steps)
	check.ErrorIf(t, r.View().Combat.Lasting != 0, "it read %d", r.View().Combat.Lasting)
}

// An item can't promise more of an aura than anyone can have.
func TestNeighboursOfAnAura(t *testing.T) {
	r := baggedWith(t, func(s string) string {
		s = strings.Replace(s, `{when="turn",op="block",amount=1}`, `{when="turn",op="aura",aura="it",amount=1,turns=3,near={add=2}}`, 1)
		return strings.Replace(s, `classes = {`, `auras={it={name="It",most=2,text="x"}},classes = {`, 1)
	}, "hook", "hook", "bead")
	got := r.View().Gear[2].Text
	check.ErrorIf(t, !strings.Contains(got, "for 3 turns, plus 2 It for each item touching it (now 2)."), "%s", got)
}

// A die says what it does and how far along it is, even once it's spent. Two
// with the same name don't share a count, and a save keeps both.
func TestDiceShowProgress(t *testing.T) {
	r := supplied(t, eightJabs, append(bound(`{when="played",every=3,op="aura",aura="it"},{when="played",op="aura",aura="secret"},{when="rolled",op="block",amount=1,limit="turn"}`, "Cinder"),
		`classes = {`, `auras={it={name="It",turns=2,effects={{when="turn",op="block",amount=1}}},secret={hidden=true}},classes = {`)...)
	const third, rolled = "When you spend it, every 3rd time · Gain It", "When you roll it, once a turn · Gain 1 block"
	equal(t, "before", cinders(t, r), []string{third, rolled + " (used this turn)"})
	told(t, r, payWith(t, r, "ember", 1))
	equal(t, "spent", cinders(t, r), []string{third + " (1 of 3)", rolled + " (used this turn)"})
}

// Cinders are the lines on that die after a save. Check the others on the way:
// an ordinary die does nothing, and nobody hears about a hidden aura.
func cinders(t *testing.T, r *Run) (out []string) {
	t.Helper()
	for _, d := range restore(t, r).View().Combat.Pool {
		if d.Name != "Cinder die" {
			check.ErrorIf(t, len(d.Explains) != 0, "%+v", d)
			continue
		}
		check.FatalIf(t, len(d.Explains) != 2 || d.Explains[0].Name != "Bound" || d.Explains[1].Name != "It", "%+v", d)
		out = append(out, d.Explains[0].Effects...)
	}
	return out
}

// A die that only joined this fight is in the pool, but you don't own it.
func TestExtraDiceAreDescribed(t *testing.T) {
	r := supplied(t, eightJabs, append(bound(`{when="played",every=2,op="block",amount=1}`, "Cinder"), `name="Jab"`, `name="Jab",effects={{when="played",op="roll",die="cinder",amount=1}}`)...)
	told(t, r, payWith(t, r, "ember", 1))
	b := r.View().Combat
	equal(t, "sizes", []int{len(r.View().Dice), len(b.Pool)}, []int{4, 5})
	equal(t, "theirs", b.Pool[4].Explains[0].Effects, []string{"When you spend it, every 2nd time · Gain 1 block"})
	told(t, r, payWith(t, r, "ember", 1))
	equal(t, "apart", r.View().Combat.Pool[4].Explains[0].Effects, []string{"When you spend it, every 2nd time · Gain 1 block (1 of 2)"})
}

// A die that you borrowed sits out the next turn. That's not the same as
// spending it, and the save remembers which one it is.
func TestWhyADieIsOut(t *testing.T) {
	r := supplied(t, eightJabs)
	outs := func() (out []string) {
		t.Helper()
		b := restore(t, r).View().Combat
		for i, d := range b.Pool {
			out = append(out, words.DieOut(d))
			check.ErrorIf(t, words.DieOut(r.View().Dice[i]) != out[i], "the same die twice: %+v", r.View().Dice[i])
		}
		return out
	}
	const spent, rests = "Spent this turn", "Sits out this turn"
	d := r.View().Combat.Pool[3]
	equal(t, "new", outs(), []string{"", "", "", ""})
	told(t, r, findCommand(t, r, func(c Command) bool { return c.Action == "borrow" && c.Source == d.ID }))
	told(t, r, payWith(t, r, "ember", 1))
	equal(t, "one of two", outs(), []string{"", "", "", ""})
	told(t, r, payWith(t, r, "ember", 1))
	equal(t, "both", outs(), []string{"", "", "", spent})
	told(t, r, choice(t, r, "end"))
	equal(t, "next turn", outs(), []string{"", "", "", rests})
	told(t, r, payWith(t, r, "", 1))
	equal(t, "one spent, one out", outs(), []string{spent, "", "", rests})
	told(t, r, choice(t, r, "end"))
	equal(t, "back", outs(), []string{"", "", "", ""})
}
