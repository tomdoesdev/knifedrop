package run

import (
	"reflect"
	"strings"
	"testing"

	"knifedrop/internal/check"
)

// A paid card creates an aura. It modifies the direct hit, prevents the
// impending attacks, then expires. The new stack is absent on the next turn.
func TestHookOrder(t *testing.T) {
	p := edited(t, func(s string) string {
		s = strings.Replace(s, `name="Jab"`, `name="Jab",effects={{when="played",op="aura",condition="focus",amount=2}}`, 1)
		return strings.Replace(s, "classes = {", `auras={focus={name="Focus",turns=1,effects={{when="power",op="add",amount=1},{when="prevent",op="stop"}}}}, classes = {`, 1)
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
		return strings.Replace(s, `effects={{when="hit",script="thorns"}}`, `effects={{when="hit",op="damage",amount=2}}`, 1)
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
