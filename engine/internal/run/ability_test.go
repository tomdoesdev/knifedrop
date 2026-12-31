package run

import (
	"slices"
	"strings"
	"testing"

	"knifedrop/internal/check"
)

// Use a real fight so charge spending, queued facts, save, and replay all
// agree when a character uses the same physical roll more than once.
func TestAbilityCharges(t *testing.T) {
	p := ready(t).content
	start := p.First(7)
	start.Class = "shaman"
	r, err := p.New(start)
	check.NoError(t, err)
	enter(t, r, "fight")
	check.ErrorIf(t, r.View().Combat.Ability.Remaining != 4, "incorrect starting charges")
	spendCharge(t, r, 3)
	spendCharge(t, r, 2)
	r = restore(t, r)
	play(t, r, choice(t, r, "end"))
	check.ErrorIf(t, r.View().Combat.Ability.Remaining != 2, "refilled on the next turn")
	spendCharge(t, r, 1)
	spendCharge(t, r, 0)
	r = restore(t, r)
	reject(t, r, Command{Number: r.live.Number, Action: "ability", Roll: r.View().Combat.Rolls[0].ID})
	replay(t, r)
}

func spendCharge(t *testing.T, r *Run, remaining int) {
	t.Helper()
	d := r.View().Combat.Rolls[0]
	play(t, r, choice(t, r, "ability"))
	b := r.View().Combat
	after := b.Rolls[0]
	if after.Value != d.AbilityValue || after.ID != d.ID || after.Die != d.Die || b.Ability.Remaining != remaining {
		t.Fatalf("changed die or wrong forecast: %v -> %v, %v", d, after, b.Ability)
	}
}

// A pack can change the action, eligible dice and cadence independently
// of character identity. Two equal values with different marks must differ.
func TestLuaAbilityTargetAndRefresh(t *testing.T) {
	p := edited(t, func(s string) string {
		return strings.Replace(s, `action="flip",cost="any",charges=1`, `action="rotate",cost="mark:ember",charges=2`, 1)
	})
	r := begin(t, p)
	enter(t, r, "fight")
	rolls := r.View().Combat.Rolls
	selectDie := func(c Command) bool { return c.Action == "ability" }
	check.ErrorIf(t, rolls[0].AbilityValue != 0 || rolls[3].AbilityValue != 2, "unenforced socket")
	reject(t, r, Command{Number: r.live.Number, Action: "ability", Roll: rolls[0].ID})
	for range 2 {
		play(t, r, choice(t, r, "ability"))
	}
	check.ErrorIf(t, slices.ContainsFunc(r.Choices(), selectDie), "charges not spent")
	play(t, r, choice(t, r, "end"))
	check.ErrorIf(t, r.View().Combat.Ability.Remaining != 2, "turn did not refill")
	replay(t, r)
}
