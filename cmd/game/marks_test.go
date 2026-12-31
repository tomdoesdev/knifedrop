package main

import (
	"testing"

	"knifedrop/engine"
)

// A badge is part of the die's hit area. Check the key supplied by the
// engine before and after selecting the roll and using the class ability.
func TestEnchantmentBadgesFollowTheRoll(t *testing.T) {
	for _, tc := range []struct {
		start     int
		key, icon string
		count     int
	}{{0, "ember", "coins/burning", 1}, {1, "wolf", "coins/wolf", 2}} {
		a := sandboxGame(t)
		a.origin = tc.start
		a.newRun()
		a.useRoom(a.view.Stacks[1].ID)
		a.skip()
		a.paymentAreas()
		marked := checkedBadges(t, a, tc.key, tc.icon)
		if len(marked) != tc.count {
			t.Fatalf("%s badges: %d", tc.key, len(marked))
		}
		chosen := marked[0]
		a.selectRoll(chosen.ID)
		a.useAbility()
		a.skip()
		assertMarkedDie(t, a, chosen)
	}
}

// Probe the bottom edge of every badge, where the coin extends past
// the original die. Clicking there must select the same physical roll.
func checkedBadges(t *testing.T, a *app, key, icon string) []engine.Roll {
	t.Helper()
	var marked []engine.Roll
	for i, d := range a.view.Combat.Rolls {
		if d.MarkID == "" {
			continue
		}
		got, _ := badgeArt(d.MarkID)
		if d.MarkID != key || got != icon {
			t.Fatal("wrong badge", d)
		}
		x, size := a.dieSlot(i)
		a.in = input{x: x, y: a.diceY() + .71*size}
		assertBadgeHit(t, a, d)
		marked = append(marked, d)
	}
	return marked
}

func assertBadgeHit(t *testing.T, a *app, d engine.Roll) {
	t.Helper()
	if z := a.under(); z.kind != "die" || z.id != d.ID {
		t.Fatal("badge missed its die")
	}
}

func assertMarkedDie(t *testing.T, a *app, old engine.Roll) {
	t.Helper()
	for _, d := range a.view.Combat.Rolls {
		if d.Die == old.Die && d.Face != old.Face && d.MarkID == old.MarkID {
			return
		}
	}
	t.Fatal("turning a marked die lost its badge or did not change the result")
}
