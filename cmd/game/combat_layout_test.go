package main

import (
	"math"
	"testing"

	"knifedrop/engine"
	"knifedrop/internal/check"
)

// A taller window uses the available height without moving the die out
// from under the pointer, including after a second monitor changes scale.
func TestCombatWindow(t *testing.T) {
	a := openingHand(t)
	for _, tc := range []struct {
		height int
		scale  float64
		pixels int
	}{
		{720, 1, 720}, {800, 2, 1600}, {960, 1.25, 1200}, {1100, 2, 1920}, {720, 2, 1440},
	} {
		w, h := a.resolution(1280, tc.height, tc.scale)
		if h != tc.pixels {
			t.Fatal(tc, w, h)
		}
		a.fitScreen(w, h)
		a.zones = nil
		a.paymentAreas()
		x, _ := a.dieSlot(3)
		ratio := float64(w) / wide
		a.in.x, a.in.y = a.stagePoint(int(x*ratio), int(a.diceY()*ratio))
		assertBadgeHit(t, a, a.view.Combat.Rolls[3])
		if a.abilityY()+abilityHeight != float64(h)/ratio-bottomMargin {
			t.Fatal("wrong bottom margin")
		}
	}
}

// A loan replaces the slot without recentering the other four rolls.
func TestLoanSlot(t *testing.T) {
	a := openingHand(t)
	var original [5]float64
	for i := range original {
		original[i], _ = a.dieSlot(i)
	}
	a.click(zone{kind: "loan"})
	a.cancel()
	if len(a.view.Combat.Rolls) != 4 || !a.view.Combat.LoanOpen {
		t.Fatal("opening the chooser spent a die")
	}
	chosen := a.view.Dice[3]
	a.click(zone{kind: "loan"})
	a.click(zone{kind: "borrow", id: chosen.ID})
	a.skip()
	b := a.view.Combat
	check.ErrorIf(t, b.LoanOpen || b.NextDice != 3, "loan did not register")
	check.ErrorIf(t, len(b.Rolls) != 5 || b.Rolls[4].Die != chosen.ID, "wrong loan")
	for i, want := range original {
		x, _ := a.dieSlot(i)
		check.ErrorIf(t, x != want, "tray moved at slot %d", i)
	}
}

// A real ability drop should end on the same face it previewed and a
// second drag must not consume another use once the turn supply is gone.
func TestAbilityDrop(t *testing.T) {
	a := openingHand(t)
	d := a.view.Combat.Rolls[0]
	a.held = zone{kind: "die", id: d.ID}
	a.in = input{x: abilityX, y: a.abilityY() + 30, released: true}
	a.paymentAreas()
	c, ok := a.considered()
	check.FatalIf(t, !ok || c.Action != "ability" || c.Roll != d.ID, "wrong preview before drawing the tray %+v", c)
	a.handle()
	a.skip()
	b := a.view.Combat
	if b.Rolls[0].Value != d.AbilityValue || b.Ability.Remaining != 0 || a.available("ability") {
		t.Fatal("drop disagreed with preview")
	}
	if got := engine.AbilitySocket(b.Ability); got.Label != "1–6" {
		t.Fatal(got.Label)
	}
}

// An ability can require a particular mark. A mistaken click must leave
// the ability selected so the next eligible die still activates it.
func TestAbilityWaitsForAnEligibleDie(t *testing.T) {
	a := combatInput{choices: []engine.Command{{Action: "ability", Roll: 2}}, aim: selection{ability: true}}
	plain, marked := zone{kind: "die", id: 1}, zone{kind: "die", id: 2}
	miss := a.resolve(plain, plain, -1)
	check.ErrorIf(t, miss != (proposal{next: a.aim}), "ineligible die changed selection %+v", miss)
	a.aim = miss.next
	check.ErrorIf(t, a.resolve(marked, marked, -1).command != a.choices[0], "lost ability selection")
}

// A half turn needs a stable axis even for exactly opposite faces.
func TestDieMotion(t *testing.T) {
	for i := 1; i <= 6; i++ {
		for j := 1; j <= 6; j++ {
			pose := turnDie(i, j, .5)
			checkPose(t, i, j, pose)
		}
	}
}

func checkPose(t *testing.T, i, j int, pose attitude) {
	t.Helper()
	for _, axis := range pose {
		n := axis.dot(axis)
		check.ErrorIf(t, math.IsNaN(n) || math.Abs(n-1) > 1e-6, "invalid rotation %d -> %d %v", i, j, pose)
	}
}
