package sim

import (
	"errors"
	"testing"

	"knifedrop/internal/check"
)

// A cost can depend on who you aim at.
func TestCostDependsOnTheTarget(t *testing.T) {
	cat := withContent(t, `
		effect { id = "debug_dear", name = "Dear", text = "costs 3 more against Vulnerability", signs = { "+3 die" },
			before_cost = function(game, me, card) return card.target and game:stacks(card.target, "vulnerability") > 0 and -3 or 0 end }
		card { id = "debug_fussy_hit", name = "Dear Hit", cost = "1-6", on_use = { damage(1) }, while_used = { effects = { debug_dear = true } } }`)
	f, _ := cat.NewFight(1, Setup{Adventurer: "debug_roller", Health: 50, MaxHealth: 50, Deck: testDeck()}, []Enemy{cat.NewEnemy("debug_target", 0), cat.NewEnemy("debug_target", 1)})
	f.Hand = made("debug_fussy_hit")
	card := f.Hand[0]
	check.NoError(t, f.SetDice(facesUp(3, 3, 5, 5)))
	check.ErrorIf(t, f.CostVaries(card), "nobody has it, so it should cost the same whoever you aim at")
	f.SetAura(f.Enemies[1].Subject(), AuraStack{Aura: "vulnerability", Stacks: 1})
	check.ErrorIf(t, !f.CostVaries(card), "it should depend on who you aim at")
	near, far := f.DiceCostAt(card, 0).String(), f.DiceCostAt(card, 1).String()
	check.ErrorIf(t, near != "1 to 6" || far != "4 to 6", "it costs %q and %q", near, far)
	low, high := f.Dice[0].Num, f.Dice[2].Num
	_, err := f.Apply(Command{Kind: PlayCard, Num: card.Num, Target: 1, Dice: []int{low}})
	check.ErrorIf(t, !errors.Is(err, ErrWrongDice), "a 3 was enough: %v", err)
	mustApply(t, f, Command{Kind: PlayCard, Num: card.Num, Target: 1, Dice: []int{high}})
}

// How you drew a card can make it cheaper, and that has to count for dice.
func TestDrawnDiscountLowersTheDie(t *testing.T) {
	cat := testCatalog()
	f, _ := cat.NewFight(1, Setup{Adventurer: "debug_roller", Health: 50, MaxHealth: 50, Deck: testDeck()}, []Enemy{cat.NewEnemy("debug_target", 0)})
	f.Hand = made("debug_sweep", "debug_sweep")
	f.Hand[0].Cheaper = 1
	first, second := f.DiceCost(f.Hand[0]).String(), f.DiceCost(f.Hand[1]).String()
	check.ErrorIf(t, first != "3 or higher" || second != "4 or higher", "they cost %q and %q", first, second)
}
