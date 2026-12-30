package run

import "testing"

// Only the die that actually paid supplies the bonus. Overkill is clipped
// in the same calculation and a client cannot change the private account.
func TestPaymentExplanation(t *testing.T) {
	r := startFight(t)
	c := attack(t, r)
	die := r.View().Combat.Rolls[3]
	c.Roll = die.ID
	steps := play(t, r, c)
	p := steps[1].Parts
	if len(p) != 3 || p.Total() != 15 || p[1].Source != die.Die || p[1].Amount != 5 || p[2].Amount != -2 {
		t.Fatal(p)
	}
	p[1].Amount = 500
	if r.last[1].Cause.Parts.Total() != 15 {
		t.Fatal("shared breakdown")
	}
}
