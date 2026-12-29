package sim

import (
	"testing"

	"knifedrop/internal/check"
)

// A cost can depend on who you aim at. Until you do, a card shows the least it could be.
func TestCostDependsOnTheTarget(t *testing.T) {
	cat := withContent(t, `
		effect { id = "debug_dear", name = "Dear", text = "costs 3 more against Vulnerability", signs = { "3 exertion" },
			before_cost = function(game, me, card) return card.target and game:stacks(card.target, "vulnerability") > 0 and -3 or 0 end }
		card { id = "debug_fussy_hit", name = "Dear Hit", cost = 1, on_use = { damage(1) }, while_used = { effects = { debug_dear = true } } }`)
	f := cat.fightWith(cat.NewEnemy("debug_target", 0), cat.NewEnemy("debug_target", 1))
	f.Hand = made("debug_fussy_hit")
	card := f.Hand[0]
	check.ErrorIf(t, f.Cost(card) != 1 || f.CostVaries(card), "nobody has it, so it should cost 1 whoever you aim at")
	f.SetAura(f.Enemies[1].Subject(), AuraStack{Aura: "vulnerability", Stacks: 1})
	check.ErrorIf(t, f.Cost(card) != 1 || !f.CostVaries(card), "it should cost at least 1, and depend on who you aim at")
	check.ErrorIf(t, f.CostAt(card, 0) != 1 || f.CostAt(card, 1) != 4, "it costs %d and %d", f.CostAt(card, 0), f.CostAt(card, 1))
	f.Exertion = f.Limit() - 4
	check.ErrorIf(t, f.WouldOverexert(card) || f.WouldOverexertAt(card, 0) || !f.WouldOverexertAt(card, 1), "only the dear one overexerts you")
	f.Exertion = 0
	playNamedCard(t, f, "debug_fussy_hit", 1)
	check.ErrorIf(t, f.Exertion != 4, "you paid %d", f.Exertion)
}
