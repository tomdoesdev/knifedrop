package main

import (
	"math"
	"os"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/hajimehoshi/ebiten/v2"

	"knifedrop/engine"
	"knifedrop/internal/check"
)

// Busy is a fight where a card does other things before it hits.
func busy(t *testing.T, changes ...string) *app {
	t.Helper()
	a := sandboxGame(t)
	src, err := os.ReadFile("../../testdata/core/core.lua")
	check.NoError(t, err)
	a.content, err = engine.Load(fstest.MapFS{"core.lua": {Data: []byte(strings.NewReplacer(changes...).Replace(string(src)))}})
	check.NoError(t, err)
	a.newRun()
	a.useRoom(a.view.Stacks[1].ID)
	a.skip()
	return a
}

func (a *app) jab(t *testing.T) {
	t.Helper()
	for _, c := range a.choices {
		if c.Action == "play" && c.Target != 0 {
			a.commit(c)
			check.NoError(t, a.failure)
			return
		}
	}
	t.Fatal("nothing to play")
}

// The punch comes right before the hit, whatever the card does first.
func TestPunchWaitsForTheHit(t *testing.T) {
	for _, effects := range []string{``, `effects={{when="played",op="draw",amount=2},{when="played",op="roll",amount=1}},`} {
		a := busy(t, `damage=12, bonus=5`, effects+`damage=1,bonus=5`)
		a.jab(t)
		for a.current.Kind != "hit" {
			next := a.steps[0].Kind
			ready := a.people[0].jump != 0 && a.until > a.now
			a.now = a.until
			a.advance()
			check.ErrorIf(t, next == "hit" && a.current.Kind == "hit" && !ready, "hit without a punch")
		}
		a.skip()
		check.ErrorIf(t, a.blow != (blow{}), "still about to punch")
	}
}

// Block, a shield and healing only change a number. However many of them gear
// adds, the punch starts as soon as you play the card, and you aren't kept
// waiting after the last hit either.
func TestNumbersHoldNothingUp(t *testing.T) {
	wraps := `gear = {wraps={name="Wraps",art="guard",effects={{when="played",op="block",amount=1},{when="played",op="heal",amount=1},{when="hit",op="block",amount=1}}},`
	takes := map[bool]float64{}
	for _, geared := range []bool{false, true} {
		a := busy(t, `damage=12, bonus=5`, `damage=1,bonus=5`, `gear = {`, pick(geared, wraps, `gear = {`), `ability="turn"}`, `ability="turn",gear={`+pick(geared, `"wraps"`, ``)+`}}`)
		start, block := a.now, a.view.Combat.Block
		a.jab(t)
		check.ErrorIf(t, a.people[0].jump == 0, "geared %t: no punch yet", geared)
		for a.until != 0 {
			a.now = a.until
			a.advance()
		}
		takes[geared] = a.now - start
		check.ErrorIf(t, a.view.Combat.Block != block+pick(geared, 2, 0), "geared %t: %d block", geared, a.view.Combat.Block)
	}
	check.ErrorIf(t, takes[true] != takes[false], "%g ms with gear and %g without", takes[true], takes[false])
}

// Only the new cards fly in, and only the new die tumbles.
func TestNewCardsAndDice(t *testing.T) {
	a := busy(t, `damage=12, bonus=5`, `effects={{when="played",op="draw",amount=2},{when="played",op="roll",amount=1}},damage=1,bonus=5`)
	a.jab(t)
	for a.current.Kind != "draw" {
		a.advance()
	}
	hand := a.view.Combat.Hand
	for i, c := range hand {
		check.ErrorIf(t, a.dealt(c.ID) != (i >= len(hand)-2), "card %d of %d", i, len(hand))
	}
	for a.current.Kind != "roll" {
		a.advance()
	}
	rolls := a.view.Combat.Rolls
	at := slices.IndexFunc(rolls, func(d engine.Roll) bool { return a.landing(d.ID) })
	check.ErrorIf(t, at != len(rolls)-1, "die %d of %d", at, len(rolls))
}

// A card that stayed is already in your hand, so only the others fly in.
func TestStayingCardsKeepStill(t *testing.T) {
	a := busy(t, `name="Guard", `, `name="Guard", stays=true, `)
	held := map[engine.ID]bool{}
	for _, c := range a.view.Combat.Hand {
		held[c.ID] = c.Stays
	}
	end, _ := a.action("end", 0)
	a.commit(end)
	for a.current.Kind != "turn" {
		a.advance()
	}
	for _, c := range a.view.Combat.Hand {
		check.ErrorIf(t, a.dealt(c.ID) == held[c.ID], "%s held %t", c.Name, held[c.ID])
	}
}

// However many dice there are, they start on the screen and land in time.
func TestEveryDieLands(t *testing.T) {
	a := busy(t)
	for n := 1; n <= 10; n++ {
		a.view.Combat.Rolls = make([]engine.Roll, n)
		a.since = a.now
		a.deal()
		for i := range n {
			x, _, _, _ := a.tumble(i, 100, 200, 50, attitude{})
			check.ErrorIf(t, x < 0 || x > wide, "die %d of %d starts at %g", i, n, x)
			start := a.now
			a.now = a.until
			x, y, _, _ := a.tumble(i, 100, 200, 50, attitude{})
			a.now = start
			check.ErrorIf(t, math.Abs(x-100)+math.Abs(y-200) > 1, "die %d of %d ends at %g, %g", i, n, x, y)
		}
	}
}

// Draw every step of a busy fight, including the ones about things that
// nobody can see yet.
func TestDrawEveryStep(t *testing.T) {
	a := busy(t, `damage=12, bonus=5`, `effects={{when="played",op="draw",amount=2},{when="played",op="roll",amount=1}},once=true,damage=1,bonus=5`, `ability="turn"}`, `ability="turn",gear={"late"}}`,
		`gear = {`, `gear = {late={name="Late",cards={"guard"},effects={{when="struck",op="draw",amount=1},{when="struck",op="roll",amount=1,turns=1}}},`)
	screen := ebiten.NewImage(a.resolution(1280, 720, 1))
	seen := map[string]bool{}
	a.jab(t)
	for range 2 {
		for a.until != 0 {
			a.Draw(screen)
			seen[a.current.Kind] = true
			a.now = a.until
			a.advance()
		}
		a.Draw(screen)
		end, _ := a.action("end", 0)
		a.commit(end)
	}
	for _, kind := range []string{"draw", "roll", "later", "turn"} {
		check.ErrorIf(t, kind != "" && !seen[kind], "no %s step", kind)
	}
}

// Every hit by a card has its own punch. What answers one has none, whether it
// comes from an item or the card.
func TestEveryHitHasAPunch(t *testing.T) {
	thorn := `gear = {thorn={name="Thorn",art="guard",effects={{when="hit",op="damage",amount=1}}},`
	for _, c := range []struct {
		card, gear string
		punches    []bool
	}{
		{`damage=1,hits=3`, `gear = {`, []bool{true, true, true}},
		{`damage=1,effects={{when="played",op="damage",amount=2}}`, `gear = {`, []bool{false, true}},
		{`damage=1`, thorn, []bool{true, false}},
		{`damage=1,hits=2`, thorn, []bool{true, false, true, false}},
		{`damage=1,effects={{when="hit",op="damage",amount=1}}`, `gear = {`, []bool{true, false}},
	} {
		a := busy(t, `damage=12, bonus=5`, c.card+`,bonus=5`, `gear = {`, c.gear, `ability="turn"}`, `ability="turn",gear={`+pick(c.gear == thorn, `"thorn"`, ``)+`}}`)
		a.jab(t)
		var got []bool
		for a.until != 0 {
			punched := a.people[0].jump != 0
			a.now = a.until
			a.advance()
			if a.current.Kind == "hit" {
				got = append(got, punched)
				a.people[0].jump = 0
			}
		}
		check.ErrorIf(t, !slices.Equal(got, c.punches), "%s: %v", c.card, got)
	}
}

// Damage from an effect alone has no attack animation to wait for.
func TestEffectWithoutAttack(t *testing.T) {
	a := busy(t, `damage=12, bonus=5, mark="ember"`, `effects={{when="played",op="damage",amount=2}}`)
	a.jab(t)
	for a.until != 0 {
		check.ErrorIf(t, a.people[0].jump != 0, "punched for an effect")
		a.now = a.until
		a.advance()
	}
}

// You can drop a card that attacks everyone on any enemy, as with every other
// attack.
func TestDropAnAttackOnEveryone(t *testing.T) {
	a := busy(t, `damage=12, bonus=5`, `damage=1,to="enemies",bonus=5`)
	b := a.view.Combat
	a.held = zone{kind: "card", id: b.Hand[0].ID}
	a.area("foe", b.Foes[1].ID, 600, 96, 200, 631)
	a.in = input{x: 700, y: 500, released: true}
	_, ok := a.considered()
	check.ErrorIf(t, !ok, "no preview over an enemy")
	a.handle()
	a.skip()
	for i, e := range a.view.Combat.Foes {
		check.ErrorIf(t, e.HP != b.Foes[i].HP-1, "%s has %d", e.Name, e.HP)
	}
}
