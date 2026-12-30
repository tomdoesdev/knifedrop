package sim

import (
	"testing"

	"knifedrop/internal/check"
)

// How you arrive never changes what your cards cost, or what you get back.
func TestArrivalPreservesSpending(t *testing.T) {
	cat := testCatalog()
	for _, rule := range []string{"", onRested} {
		you := Setup{Adventurer: "debug_pip", Health: 50, MaxHealth: 50, Deck: []CardID{"debug_big_block", "debug_block", "debug_block"}}
		f := Trial{Opening: OpeningAuras{Yours: ruled(cat, rule, 1, "")}}.Fight(cat, 1, you, []Enemy{cat.NewEnemy("debug_target", 0)})
		check.FatalIf(t, f.Exertion != 0, "%q starts with %d used", rule, f.Exertion)
		for len(f.Hand) > 0 {
			mustApply(t, f, Command{Kind: PlayCard, Num: f.Hand[0].Num})
		}
		// Four spent, only two recovered. The remaining two still count.
		check.FatalIf(t, f.PreviewTurn().NextBar != 2, "%q forecast lost real costs", rule)
		f.pass(t)
		check.FatalIf(t, f.Exertion != 2 || f.Locked != 0, "%q: used %d, locked %d", rule, f.Exertion, f.Locked)
	}
}
