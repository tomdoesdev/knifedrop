package run

import (
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"

	fight "knifedrop/engine/internal/fight/state"
	"knifedrop/internal/check"
)

// Supplied is a long fight with a deck of your choice, where nothing else
// happens. Each test says what draws, rolls or gets in the way.
func supplied(t *testing.T, deck string, changes ...string) *Run {
	t.Helper()
	return duel(t, append(changes, `deck={"jab","guard","haymaker","jab","guard","jab","haymaker","guard"}`, `deck={`+deck+`}`,
		`hp=15, moves={"cut","cleave"}`, `hp=99, moves={"cut"}`, `damage=12`, `damage=1`, `damage=7`, `damage=1`, `health=50`, `health=99`)...)
}

const fourJabs = `"jab","jab","jab","jab"`
const eightJabs = fourJabs + `,` + fourJabs

func carrying(gear string) []string {
	return []string{`ability="turn"}`, `ability="turn",gear={"it"}}`, `gear = {`, `gear = { it={name="It",art="guard",` + gear + `},`}
}

func piles(r *Run) []int {
	b := r.View().Combat
	return []int{len(b.Hand), b.Draw, b.Discard, b.Gone}
}

// Told plays a choice after checking that the forecast copes with it, and
// that a saved copy does the same.
func told(t *testing.T, r *Run, c Command) []Step {
	t.Helper()
	_, err := r.Forecast(c)
	check.NoError(t, err)
	twin := restore(t, r)
	play(t, twin, c)
	steps := play(t, r, c)
	check.ErrorIf(t, !reflect.DeepEqual(twin.View(), r.View()), "a saved copy went differently")
	replay(t, r)
	return steps
}

// Anything that can have an effect can draw a card.
func TestAnythingDraws(t *testing.T) {
	draws := func(when string) string { return `effects={{when="` + when + `",op="draw",amount=1}}` }
	for name, changes := range map[string][]string{
		"card": {`name="Jab"`, `name="Jab",` + draws("played")},
		"item": carrying(draws("played")),
		"die":  {`name="Bone die"`, `name="Bone die",` + draws("played"), `name="Cinder die"`, `name="Cinder die",` + draws("played")},
		"aura": {`name="Jab"`, `name="Jab",effects={{when="played",op="aura",aura="it"}}`, `classes = {`, `auras={it={name="It",effects={{when="gained",op="draw",amount=1}}}},classes = {`},
		"foe":  {`hp=15, moves={"cut","cleave"}`, `hp=99, moves={"cut"},effects={{when="struck",op="draw",amount=1}}`},
	} {
		r := supplied(t, eightJabs, changes...)
		steps := told(t, r, attack(t, r))
		drew := only(steps, "draw")
		check.ErrorIf(t, len(drew) != 1 || drew[0].Amount != 1, "%s: %+v", name, steps)
		equal(t, name, piles(r), []int{5, 2, 1, 0})
	}
}

// Drawing takes back the discard pile when it has to, then does nothing. The
// card that you're playing isn't in a pile yet, so it can't draw itself.
func TestDrawWithNothingLeft(t *testing.T) {
	for _, when := range []string{"played", "hit", "rolled"} {
		r := supplied(t, fourJabs, append(carrying(`effects={{when="`+when+`",op="draw",amount=2}}`), `name="Jab"`, `name="Jab",extradice=1`)...)
		equal(t, "start", piles(r), []int{4, 0, 0, 0})
		for i := range 3 {
			steps := told(t, r, attack(t, r))
			equal(t, fmt.Sprint(when, " ", i), piles(r), []int{3, 0, 1, 0})
			check.ErrorIf(t, len(only(steps, "draw")) != min(i, 1), "%s %d: %+v", when, i, steps)
		}
	}
}

// Closing the game during the pick is safe, whatever the extra die set off.
func TestRollDrawsBeforeAReveal(t *testing.T) {
	r := supplied(t, fourJabs, append(carrying(`effects={{when="rolled",op="draw",amount=1}}`), `name="Jab"`, `name="Jab",extradice=1,reveal={"guard"}`)...)
	told(t, r, attack(t, r))
	equal(t, "picking", piles(r), []int{3, 0, 1, 0})
	told(t, r, r.Choices()[0])
	equal(t, "kept", piles(r), []int{4, 0, 1, 0})
}

// A card that you keep has to go somewhere when your hand is full.
func TestKeepWithAFullHand(t *testing.T) {
	r := supplied(t, eightJabs+`,`+eightJabs, `name="Jab"`, `name="Jab",reveal={"guard"},effects={{when="played",op="draw",amount=9}}`)
	told(t, r, attack(t, r))
	told(t, r, r.Choices()[0])
	equal(t, "kept", piles(r), []int{8, 7, 2, 0})
}

func TestDrawStopsAtAFullHand(t *testing.T) {
	r := supplied(t, eightJabs+`,`+eightJabs, append(carrying(`effects={{when="played",op="draw",amount=5}}`), `classes = {`, `rules={maxhand=6},classes = {`)...)
	steps := told(t, r, attack(t, r))
	check.ErrorIf(t, only(steps, "draw")[0].Amount != 2, "%+v", steps)
	equal(t, "full", piles(r), []int{6, 9, 1, 0})
}

// Once your turn is over, a card waits for the next one.
func TestDrawDuringTheirTurn(t *testing.T) {
	r := supplied(t, eightJabs+`,`+fourJabs, carrying(`effects={{when="struck",op="draw",amount=1}}`)...)
	steps := told(t, r, choice(t, r, "end"))
	check.ErrorIf(t, len(only(steps, "later")) != 2 || len(only(steps, "draw")) != 0, "%+v", steps)
	equal(t, "two more", piles(r), []int{7, 0, 5, 0})
	told(t, r, attack(t, r))
	check.ErrorIf(t, len(r.View().Combat.Hand) != 6, "drew after the turn began")
}

// The same goes for what comes as your turn ends. What an aura draws as the
// turn starts is for that turn.
func TestDrawAndRollAroundTheTurn(t *testing.T) {
	aura := func(do string) []string {
		return []string{`name="Jab"`, `name="Jab",effects={{when="played",op="aura",aura="it"}}`, `classes = {`, `auras={it={name="It",turns=1,effects={{when="turn",` + do + `,to="player"}}}},classes = {`}
	}
	for name, tc := range map[string]struct {
		changes []string
		want    []int
	}{
		"draw at the end":   {carrying(`effects={{when="turn_end",op="draw",amount=1}}`), []int{6, 4}},
		"roll at the end":   {carrying(`effects={{when="turn_end",op="roll",amount=1,turns=1}}`), []int{5, 5}},
		"draw at the start": {aura(`op="draw",amount=1`), []int{6, 4}},
		"roll at the start": {aura(`op="roll",amount=1,turns=1`), []int{5, 5}},
	} {
		r := supplied(t, eightJabs+`,`+eightJabs, tc.changes...)
		told(t, r, attack(t, r))
		told(t, r, choice(t, r, "end"))
		b := r.View().Combat
		equal(t, name, []int{len(b.Hand), len(b.Rolls)}, tc.want)
	}
}

// Every step tells you how many dice come next, even during the enemies' turn.
func TestNextDiceWhileTheyAct(t *testing.T) {
	for name, changes := range map[string][]string{
		"two turns": {`name="Jab"`, `name="Jab",effects={{when="played",op="roll",amount=1,turns=2}}`},
		"late":      carrying(`effects={{when="turn_end",op="roll",amount=1,turns=1}}`),
		"expired":   {`name="Jab"`, `name="Jab",effects={{when="played",op="roll",amount=1,turns=1}}`},
	} {
		r := supplied(t, eightJabs, changes...)
		told(t, r, attack(t, r))
		steps := told(t, r, choice(t, r, "end"))
		rolled := len(only(steps, "turn")[0].Then.Combat.Rolls)
		for _, s := range steps {
			if s.Kind == "turn" {
				break
			}
			check.ErrorIf(t, s.Then.Combat.NextDice != rolled, "%s: %s said %d of %d", name, s.Kind, s.Then.Combat.NextDice, rolled)
		}
	}
}

// Refusing a play after a roll would tell you the number. What fails is left
// out instead, whatever the number was.
func TestNoPlayIsRefusedForARoll(t *testing.T) {
	r := supplied(t, eightJabs, `name="Jab"`, `name="Jab",effects={{when="played",op="roll",die="cinder",amount=1},{when="played",script="picky",text="x"}}`,
		`name="Cinder die"`, `name="Cinder die",effects={{when="rolled",script="lucky",to="player",text="x"}}`, `classes = {`, `auras={red={name="Red",text="x"}},classes = {`,
		`scripts = {`, `scripts = {lucky=function(n) if n>3 then return {op="aura",aura="red"} end return {} end,
			picky=function(n,see) if see.player.auras.red then return {op="block",amount=-1} end return {op="block",amount=1} end,`)
	red := 0
	for i := range uint64(20) {
		again := restore(t, r)
		for range i {
			again.live.Rolls++
		}
		_, err := again.Play(attack(t, again))
		check.NoError(t, err)
		red += len(again.View().Combat.Auras)
	}
	check.ErrorIf(t, red == 0 || red == 20, "the roll never mattered: %d", red)
}

// A card that goes away never comes back in that fight, however often the
// piles go round. It's in your deck again for the next one.
func TestGoneForTheFight(t *testing.T) {
	r := supplied(t, fourJabs+`,"guard"`, `name="Guard", `, `name="Guard", once=true, `)
	deck := len(r.View().Deck)
	told(t, r, defence(t, r))
	equal(t, "gone", piles(r), []int{4, 0, 0, 1})
	for range 5 {
		told(t, r, choice(t, r, "end"))
		b := r.View().Combat
		check.ErrorIf(t, len(b.Hand) != 4 || slices.ContainsFunc(b.Hand, func(c Card) bool { return c.Name == "Guard" }), "came back: %+v", b.Hand)
	}
	check.ErrorIf(t, len(r.View().Deck) != deck, "left the deck")
}

// A card that goes away can still offer you one to keep.
func TestGoneCardReveals(t *testing.T) {
	r := supplied(t, eightJabs, `name="Jab"`, `name="Jab",once=true,reveal={"guard"}`)
	told(t, r, attack(t, r))
	r = restore(t, r)
	told(t, r, r.Choices()[0])
	equal(t, "kept", piles(r), []int{5, 3, 0, 1})
}

// Cards that stay don't count towards the ones you draw, up to a full hand.
func TestStaysInHand(t *testing.T) {
	r := supplied(t, eightJabs+`,`+eightJabs+`,`+eightJabs, `name="Jab"`, `name="Jab",stays=true`)
	hand := idsOf(r.View().Combat.Hand)
	told(t, r, choice(t, r, "end"))
	now := idsOf(r.View().Combat.Hand)
	check.ErrorIf(t, !slices.Equal(now[:5], hand), "lost %v, have %v", hand, now)
	equal(t, "full", piles(r), []int{8, 16, 0, 0})
	told(t, r, choice(t, r, "end"))
	equal(t, "still full", piles(r), []int{8, 16, 0, 0})
}

// Every card that starts in your hand is there, even more than a usual hand.
func TestStartsInHand(t *testing.T) {
	for n, want := range map[int]int{1: 5, 6: 6, 9: 8} {
		deck := strings.TrimSuffix(strings.Repeat(`"guard",`, n)+strings.Repeat(`"jab",`, 9), ",")
		r := supplied(t, deck, `name="Guard", `, `name="Guard", starts=true, `)
		guards := 0
		for _, c := range r.View().Combat.Hand {
			if c.Name == "Guard" {
				guards++
			}
		}
		check.ErrorIf(t, guards != min(n, 8) || len(r.View().Combat.Hand) != want, "%d of %d: %d in %d", guards, n, guards, len(r.View().Combat.Hand))
		told(t, r, choice(t, r, "end"))
		check.ErrorIf(t, len(r.View().Combat.Hand) != 5, "the second hand is like any other")
	}
}

// An effect chooses the die and how long it stays.
func TestExtraDieKindAndTurns(t *testing.T) {
	for turns, want := range map[int][]int{0: {5, 5, 5, 5}, 1: {5, 4, 4, 4}, 2: {5, 5, 4, 4}} {
		r := supplied(t, eightJabs, `name="Jab"`, fmt.Sprintf(`name="Jab",effects={{when="played",op="roll",die="cinder",amount=1,turns=%d}}`, turns))
		steps := told(t, r, attack(t, r))
		check.ErrorIf(t, len(only(steps, "roll")) != 1, "%+v", steps)
		rolls := r.View().Combat.Rolls
		check.ErrorIf(t, rolls[len(rolls)-1].MarkID != "ember", "wrong kind %+v", rolls)
		got := []int{len(rolls) + 1}
		for range 3 {
			promised := r.View().Combat.NextDice
			told(t, r, choice(t, r, "end"))
			got = append(got, len(r.View().Combat.Rolls))
			check.ErrorIf(t, promised != got[len(got)-1], "promised %d dice, got %v", promised, got)
		}
		equal(t, fmt.Sprint(turns, " turns"), got, want)
	}
}

// A die from their turn is there for all of yours, and rolls only once.
func TestExtraDieDuringTheirTurn(t *testing.T) {
	r := supplied(t, eightJabs, append(carrying(`effects={{when="struck",op="roll",amount=1,turns=1}}`),
		`name="Bone die"`, `name="Bone die",effects={{when="rolled",op="lasting",amount=1}}`)...)
	for range 3 {
		was := r.View().Combat.Lasting
		steps := told(t, r, choice(t, r, "end"))
		check.ErrorIf(t, len(r.View().Combat.Rolls) != 6 || len(only(steps, "later")) != 2, "%d dice", len(r.View().Combat.Rolls))
		check.ErrorIf(t, r.View().Combat.Lasting != was+5-2, "lasting %d, was %d", r.View().Combat.Lasting, was)
	}
}

// A die that waits for your next turn isn't spent. The ones you spent still are.
func TestWaitingDiceArentSpent(t *testing.T) {
	r := supplied(t, eightJabs, carrying(`effects={{when="struck",op="roll",amount=1}}`)...)
	told(t, r, attack(t, r))
	steps := told(t, r, choice(t, r, "end"))
	for i, s := range steps {
		want := 1
		if s.Kind == "turn" {
			want = 0
		}
		spent := 0
		for _, d := range s.Then.Combat.Pool {
			spent += map[bool]int{true: 1}[d.Spent]
		}
		check.ErrorIf(t, spent != want, "step %d, %s: %d of %d dice are spent", i, s.Kind, spent, len(s.Then.Combat.Pool))
	}
	check.ErrorIf(t, len(only(steps, "later")) == 0, "no die joined: %+v", steps)
	check.ErrorIf(t, len(restore(t, r).View().Combat.Rolls) != len(r.View().Combat.Pool), "a die is missing")
}

// A shared effect can name the die and its turns, and the new die counts as
// rolled. Whatever uses the effect can choose another die.
func TestSharedRoll(t *testing.T) {
	for die, mark := range map[string]string{``: "ember", `,die="bone"`: ""} {
		r := supplied(t, eightJabs, `sting={`, `spare={op="roll",die="cinder",amount=1,turns=1},sting={`, `name="Jab"`, `name="Jab",effects={{when="played",effect="spare"`+die+`}}`,
			`name="Cinder die"`, `name="Cinder die",effects={{when="rolled",op="lasting",amount=1}}`, `name="Bone die"`, `name="Bone die",effects={{when="rolled",op="lasting",amount=1}}`)
		told(t, r, attack(t, r))
		b := r.View().Combat
		check.ErrorIf(t, b.Rolls[len(b.Rolls)-1].MarkID != mark || b.Lasting != 5 || b.NextDice != 4, "%q: %+v", die, b)
	}
}

func TestMostDice(t *testing.T) {
	r := supplied(t, eightJabs, `name="Jab"`, `name="Jab",extradice=4`, `classes = {`, `rules={maxdice=6},classes = {`)
	steps := told(t, r, attack(t, r))
	check.ErrorIf(t, len(only(steps, "roll")) != 2 || r.View().Combat.NextDice != 6, "%+v", steps)
	told(t, r, attack(t, r))
	check.ErrorIf(t, r.View().Combat.NextDice != 6, "%d dice", r.View().Combat.NextDice)
}

// A card keeps the result of a die that has left.
func TestChargeKeepsADieThatLeft(t *testing.T) {
	r := supplied(t, `"guard",`+fourJabs, `cost="any", damage=12`, `stays=true, cost="charge:30", damage=1`,
		`name="Guard", `, `name="Guard", effects={{when="played",op="roll",amount=1,turns=1}}, `)
	told(t, r, defence(t, r))
	rolls := r.View().Combat.Rolls
	last := rolls[len(rolls)-1].ID
	told(t, r, findCommand(t, r, func(c Command) bool { return c.Roll == last && c.Action == "charge" }))
	for range 3 {
		told(t, r, choice(t, r, "end"))
		r = restore(t, r)
		check.ErrorIf(t, !slices.ContainsFunc(r.View().Combat.Hand, func(c Card) bool { return c.Charged > 0 }), "lost the charge")
	}
}

// Delays, interruptions and the end of a guard work from any effect, and on
// enemies that you didn't aim at. The ones that don't allow it carry on.
func TestEffectsGetInTheWay(t *testing.T) {
	for op, want := range map[string]string{`op="delay",amount=2`: "delay", `op="interrupt"`: "interrupt", `op="dispel"`: "unguard"} {
		for to, count := range map[string]int{"target": 1, "others": 1, "enemies": 2} {
			r := supplied(t, eightJabs, `name="Jab"`, `name="Jab",effects={{when="played",`+op+`,to="`+to+`"}}`,
				`cut={`, `cut={preventable=true,`)
			line := r.live.Combat.Foes
			line[0].Guard = fight.Link{Target: line[1].ID, Removable: true, Turns: 3}
			line[1].Guard = fight.Link{Target: line[0].ID, Removable: true, Turns: 3}
			steps, err := r.Play(attack(t, r))
			check.NoError(t, err)
			check.ErrorIf(t, len(only(steps, want)) != count, "%s %s: %+v", op, to, steps)
		}
	}
	for op, kind := range map[string]string{`op="delay",amount=1`: "delay", `op="interrupt"`: "interrupt", `op="dispel"`: "unguard"} {
		r := supplied(t, eightJabs, `name="Jab"`, `name="Jab",effects={{when="played",`+op+`,to="enemies"}}`, `cut={`, `cut={steady=true,`)
		line := r.live.Combat.Foes
		line[0].Guard = fight.Link{Target: line[1].ID, Turns: 3}
		steps, err := r.Play(attack(t, r))
		check.NoError(t, err)
		check.ErrorIf(t, len(only(steps, kind)) != 0, "%s worked on a move that doesn't allow it", op)
	}
}

// A script can decide to do nothing, whatever it would have done.
func TestScriptDoesNothing(t *testing.T) {
	for result, count := range map[string]int{`{}`: 0, `{op="interrupt"}`: 1} {
		r := supplied(t, eightJabs, `name="Jab"`, `name="Jab",effects={{when="played",script="maybe",text="x"}}`, `cut={`, `cut={preventable=true,`,
			`scripts = {`, `scripts = {maybe=function(n) return `+result+` end,`)
		check.ErrorIf(t, len(only(told(t, r, attack(t, r)), "interrupt")) != count, "%s", result)
	}
}

func TestItemDelaysAtTheStart(t *testing.T) {
	r := supplied(t, eightJabs, carrying(`effects={{when="turn",op="delay",amount=1,to="enemies"}}`)...)
	for range 3 {
		for _, e := range r.View().Combat.Foes {
			check.ErrorIf(t, e.Due != 2, "due in %d", e.Due)
		}
		f, err := r.Forecast(choice(t, r, "end"))
		check.NoError(t, err)
		check.ErrorIf(t, f.Incoming != 0, "told %d", f.Incoming)
		told(t, r, choice(t, r, "end"))
	}
	check.ErrorIf(t, r.View().HP != 99, "hurt by a delayed move")
}

// An item's cards are in every fight, and never in your deck.
func TestItemAddsCards(t *testing.T) {
	r := supplied(t, fourJabs, carrying(`cards={"guard","guard"}`)...)
	check.ErrorIf(t, len(r.View().Deck) != 4, "joined the deck")
	equal(t, "six cards", piles(r), []int{5, 1, 0, 0})
	text := r.View().Gear[0].Text
	check.ErrorIf(t, text != "Adds 2 × Guard to each fight. Guard (1–6): Block 10.", "%q", text)
	for range 3 {
		told(t, r, choice(t, r, "end"))
	}
}

// Only an item with a place adds its cards.
func TestPackedItemAddsNothing(t *testing.T) {
	r := bagged(t, "hook", "hook", "bead", "bead", "bead")
	for key := range r.content.p.Gear {
		g := r.content.p.Gear[key]
		g.Cards = []string{"guard"}
		r.content.p.Gear[key] = g
	}
	enter(t, r, "fight")
	b := r.View().Combat
	check.ErrorIf(t, len(b.Hand)+b.Draw != 8+4, "%d cards", len(b.Hand)+b.Draw)
}

// Nothing tells you which card you'll draw or how a die will land.
func TestSecretSupply(t *testing.T) {
	r := supplied(t, `"jab","jab","jab","jab","guard","guard","guard","guard"`, `name="Jab"`, `name="Jab",effects={{when="played",op="draw",amount=2},{when="played",op="roll",amount=1}}`,
		`name="Guard", `, `name="Guard",effects={{when="played",op="draw",amount=2}},`)
	other := restore(t, r)
	other.live.Draws++
	other.live.Rolls++
	slices.Reverse(other.live.Combat.Draw)
	check.ErrorIf(t, !reflect.DeepEqual(r.View(), other.View()), "private difference visible")
	for _, c := range r.Choices() {
		left, err := r.Forecast(c)
		check.NoError(t, err)
		right, err := other.Forecast(c)
		check.NoError(t, err)
		check.ErrorIf(t, left != right, "%+v: %+v, %+v", c, left, right)
	}
}
