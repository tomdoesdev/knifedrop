package main

import (
	"testing"

	"knifedrop/internal/check"
	"knifedrop/look"
	"knifedrop/sim"
)

// ailsAt is what you can see on whoever's at a rank, once everything's been shown.
func (a *app) ailsAt(at sim.Rank) []ailment {
	for _, e := range a.view.Enemies {
		if e.At == at {
			return a.people[e.Num].ails
		}
	}
	return nil
}

func (a *app) plays(t *testing.T, line string) {
	t.Helper()
	a.flared(t, line)
	for range 90 {
		a.move()
	}
}

// Whoever's guarded has a link back to whoever's guarding them, until the guard's lost.
func TestAGuardHasALink(t *testing.T) {
	a := fighting(t, `"hand":[],"draw":["debug_stun_hit","debug_stun_hit","debug_stun_hit","debug_stun_hit","debug_stun_hit"],"enemies":[{"id":"debug_guardian","at":"r1"},{"id":"debug_treasure","at":"r3"}]`)
	a.plays(t, `{"end":true}`)
	ails, by := a.ailsAt(2), a.view.Enemies[0].Num
	check.FatalIf(t, len(ails) != 1 || ails[0].by != by || ails[0].Link.Shader == "", "it shows %+v, and enemy %d is guarding it", ails, by)
	if got := a.people[by].usual; got != "guard" {
		t.Errorf("whoever's guarding stands in the %q pose", got)
	}
	a.plays(t, `{"play":"debug_stun_hit","at":"r1"}`)
	if ails := a.ailsAt(2); len(ails) != 0 {
		t.Errorf("the guard's gone, and it still shows %+v", ails)
	}
}

func TestMoreOfAnAuraLooksStronger(t *testing.T) {
	e := look.Effect{Full: 4}
	if one, some, most := strength(e, 1), strength(e, 3), strength(e, 40); one <= 0 || one >= some || some >= most || most != 1 {
		t.Errorf("1 looks %v, 3 look %v and 40 look %v", one, some, most)
	}
}
