package run

import (
	"errors"
	"reflect"
	"slices"
	"strings"
	"testing"

	"knifedrop/internal/check"
)

// A paid card creates an aura. It modifies the direct hit, prevents the
// impending attacks, then expires. The new stack is absent on the next turn.
func TestHookOrder(t *testing.T) {
	p := edited(t, func(s string) string {
		s = strings.Replace(s, `name="Jab"`, `name="Jab",effects={{when="played",op="aura",aura="focus",amount=2}}`, 1)
		return strings.Replace(s, "classes = {", `auras={focus={name="Focus",turns=1,effects={{when="power",op="add",amount=1},{when="incoming",op="stop"}}}}, classes = {`, 1)
	})
	r := begin(t, p)
	enter(t, r, "fight")
	c := attack(t, r)
	f, err := r.Forecast(c)
	check.NoError(t, err)
	check.ErrorIf(t, f.Loss != 14 || f.Incoming != 0, "forecast %+v", f)
	events(t, play(t, r, c), "paid", "aura", "hit")
	r = restore(t, r)
	check.ErrorIf(t, r.View().Combat.Auras[0].Stacks != 2, "missing stacks")
	play(t, r, choice(t, r, "end"))
	check.ErrorIf(t, len(r.View().Combat.Auras) != 0 || r.View().HP != 50, "expiry or prevention")
	replay(t, r)
}

// Named functions and data return the same request. Both carry the
// physical gear source and the original hit through forecast and play.
func TestHookParity(t *testing.T) {
	alt := edited(t, func(s string) string {
		return strings.Replace(s, `effects={{when="hit",script="thorns",text="After a direct hit, deal 2 more damage"}}`, `effects={{when="hit",op="damage",amount=2,text="After a direct hit, deal 2 more damage"}}`, 1)
	})
	run := func(r *Run) []Step {
		enter(t, r, "chest")
		play(t, r, choice(t, r, "claim"))
		enter(t, r, "fight")
		steps := play(t, r, attack(t, r))
		check.ErrorIf(t, steps[2].Parent != 2, "missing direct hit cause")
		replay(t, r)
		return steps
	}
	if !reflect.DeepEqual(run(ready(t)), run(begin(t, alt))) {
		t.Fatal("changed result for the same operation")
	}
}

// A known turn-start effect still applies after the hidden draw boundary.
// With no block the incoming 14 is followed by two points of healing.
func TestKnownAfterHiddenDraw(t *testing.T) {
	p := edited(t, func(s string) string {
		return strings.Replace(s, `effects={{when="hit",script="thorns",text="After a direct hit, deal 2 more damage"}}`, `effects={{when="turn",op="heal",amount=2}}`, 1)
	})
	r := begin(t, p)
	enter(t, r, "chest")
	play(t, r, choice(t, r, "claim"))
	enter(t, r, "fight")
	preview := r.begin(true)
	if slices.ContainsFunc(preview.Combat.Draw, func(x copyID) bool { return x != copyID{} }) || preview.Draws != 0 || preview.start.Seed != 0 {
		t.Fatal("private forecast input")
	}
	c := choice(t, r, "end")
	f, err := r.Forecast(c)
	check.NoError(t, err)
	check.ErrorIf(t, f.Incoming != 12, "lost known effect: %+v", f)
	checkForecastCopy(t, r, c)
}

// A replacement granted while a cure is running gets a new identity.
// It survives this removal but cannot hear the already-started play.
func TestCureAndRenewal(t *testing.T) {
	p := edited(t, func(s string) string {
		return strings.NewReplacer(`name="Jab"`, `name="Jab",effects={{when="played",op="aura",aura="focus"},{when="played",op="cleanse",aura="focus"}}`,
			"classes = {", `auras={focus={name="Focus",turns=1,effects={
   {when="ending",op="aura",aura="focus"},
   {when="timeout",op="block",amount=2},
   {when="ended",op="block",amount=3},
   {when="cured",op="block",amount=4},
   {when="expire",op="block",amount=5},
   {when="played",op="block",amount=6}}}},classes = {`).Replace(s)
	})
	r := begin(t, p)
	enter(t, r, "fight")
	steps := play(t, r, attack(t, r))
	events(t, steps, "paid", "aura", "aura", "cleanse", "block", "block", "hit")
	b := r.View().Combat
	if len(b.Auras) != 1 || b.Auras[0].ID == steps[1].Then.Combat.Auras[0].ID || b.Block != 7 {
		t.Fatalf("cure %+v", b)
	}
	r = restore(t, r)
	steps = play(t, r, choice(t, r, "end"))
	var blocks []int
	for _, s := range steps {
		if s.Kind == "block" {
			blocks = append(blocks, s.Amount)
		}
	}
	if !reflect.DeepEqual(blocks, []int{2, 3, 5}) || len(r.View().Combat.Auras) != 1 {
		t.Fatal(blocks)
	}
	replay(t, r)
}

// A regrant on removal can trigger the next cleanse forever. Name the
// entire chain for the author and roll back even the first payment.
func TestReactionLimit(t *testing.T) {
	p := edited(t, func(s string) string {
		return strings.NewReplacer(`name="Jab"`, `name="Jab",effects={{when="played",op="aura",aura="loop"},{when="played",op="cleanse",aura="loop"}}`,
			"classes = {", `auras={loop={name="Loop",turns=1,effects={
{when="ended",op="aura",aura="loop"},
{when="ended",op="cleanse",aura="loop"}}}}, classes = {`).Replace(s)
	})
	r := begin(t, p)
	enter(t, r, "fight")
	c := attack(t, r)
	f, err := r.Forecast(c)
	if err == nil || !f.Uncertain || !f.UnknownTarget {
		t.Fatalf("unexpected prediction %+v: %v", f, err)
	}
	for _, detail := range []string{"cards.jab effect 2 on played", "auras.loop effect 2 on ended", "too many reactions"} {
		if !strings.Contains(errors.Unwrap(err).Error(), detail) {
			t.Fatalf("missing reaction context %s", detail)
		}
	}
	reject(t, r, c)
	replay(t, r)
}
