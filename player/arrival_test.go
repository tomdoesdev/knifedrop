package player_test

import (
	"slices"
	"testing"

	"knifedrop/internal/check"
	"knifedrop/player"
	"knifedrop/sim"
)

// The tooltip and status coin share the list in the player view. Verify
// that passing removes the status even though the route was a tired one.
func TestTiredArrivalExpiresInView(t *testing.T) {
	cat := testCatalog(t)
	trial := sim.Trial{Opening: sim.OpeningAuras{Yours: []sim.AuraStack{{Aura: "arriving_tired", Stacks: 1}}}}
	f := trial.Fight(cat, 1, sim.Setup{Adventurer: "debug_pip", Health: 50, MaxHealth: 50, Deck: []sim.CardID{"debug_tap"}},
		[]sim.Enemy{cat.NewEnemy("debug_target", 0)})
	r := sim.SingleFight(f)
	tired := func(a player.Aura) bool { return a.ID == "arriving_tired" }
	v := player.Look(r)
	i := slices.IndexFunc(v.Auras, tired)
	check.FatalIf(t, i < 0 || v.Auras[i].Left != 1 || v.Left() != 7, "opening: %v, %d left", v.Auras, v.Left())
	for turn := 2; turn <= 3; turn++ {
		check.FatalIf(t, v.Next().Left() != 10, "turn %d preview: %+v", turn, v.Next())
		_, err := r.Apply(sim.Command{Kind: sim.EndTurn})
		check.NoError(t, err)
		v = player.Look(r)
		check.FatalIf(t, v.Left() != 10 || slices.ContainsFunc(v.Auras, tired), "turn %d: %v, %d left", turn, v.Auras, v.Left())
	}
}
