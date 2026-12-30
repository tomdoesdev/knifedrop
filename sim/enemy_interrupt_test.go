package sim

import (
	"testing"

	"knifedrop/internal/check"
)

// If it's interrupted, nobody expects its guard. A guard that lands after the interrupt ends still counts.
func TestInterruptedGuardIsNotPredicted(t *testing.T) {
	cat := withContent(t, `enemy { id = "debug_slow_guardian", name = "Slow Guardian", health = 20,
		plan = { { prepare = "yells", turns = 2, breaks = 9, winds_up = "breathes in", on_land = { guard("debug_guarded") } } } }`)
	for id, want := range map[EnemyID]string{"debug_guardian": "", "debug_slow_guardian": "Debug Treasure"} {
		f := cat.fightWith(cat.NewEnemy(id, 0), cat.NewEnemy("debug_treasure", 2))
		check.ErrorIf(t, f.WillGuard(f.Enemies[0]) != "Debug Treasure", "%s would guard %q", id, f.WillGuard(f.Enemies[0]))
		f.SetAura(f.Enemies[0].Subject(), AuraStack{Aura: "debug_interrupted", Stacks: 1, Term: Term{Turns: 1}})
		check.ErrorIf(t, f.WillGuard(f.Enemies[0]) != want, "interrupted, %s would guard %q, want %q", id, f.WillGuard(f.Enemies[0]), want)
	}
}
