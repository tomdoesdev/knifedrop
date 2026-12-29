package sim

import (
	"testing"

	"knifedrop/internal/check"
)

// Use the real route rule with fixed test cards so balance changes can't
// change the costs, the contents of the hand or the enemy's response.
func arrivalFight(cat *Catalog, rule string, who AdventurerID, deck ...CardID) *Fight {
	o := OpeningAuras{Yours: ruled(cat, rule, 1, "")}
	return Trial{Opening: o}.Fight(cat, 1, Setup{Adventurer: who, Health: 50, MaxHealth: 50, Deck: deck},
		[]Enemy{cat.NewEnemy("debug_target", 0)})
}

func TestArrivalPreservesSpending(t *testing.T) {
	for _, test := range []struct {
		rule  string
		start int
	}{{"", 0}, {onRested, 0}, {onTired, 3}} {
		f := arrivalFight(testCatalog(), test.rule, "debug_pip", "debug_big_block", "debug_block", "debug_block")
		check.FatalIf(t, f.Exertion != test.start, "%q starts with %d used", test.rule, f.Exertion)
		for len(f.Hand) > 0 {
			mustApply(t, f, Command{Kind: PlayCard, Num: f.Hand[0].Num})
		}
		// Four spent, only two recovered. The remaining two still count.
		check.FatalIf(t, f.PreviewTurn().NextBar != 2, "%q forecast lost real costs", test.rule)
		f.pass(t)
		check.FatalIf(t, f.Exertion != 2 || f.Locked != 0, "%q: used %d, locked %d", test.rule, f.Exertion, f.Locked)
	}
}

// Clearing part or all of the opening cost before spending again must
// never turn the scheduled refund into a discount on later cards.
func TestRecoveredOpeningCannotBeRefundedTwice(t *testing.T) {
	for _, how := range []string{"partial", "ability", "refresh"} {
		f := arrivalFight(testCatalog(), onTired, "debug_marta", "debug_big_block", "debug_big_block")
		switch how {
		case "partial":
			f.calm(2)
		case "ability":
			mustApply(t, f, Command{Kind: UseAbility})
		case "refresh":
			f.refresh()
		}
		for range 2 {
			playNamedCard(t, f, "debug_big_block", 0)
		}
		f.pass(t)
		check.FatalIf(t, f.Exertion != 3, "%s: four spent minus one base recovery left %d used", how, f.Exertion)
	}
}

func TestTiredOverexertionKeepsLocks(t *testing.T) {
	f := arrivalFight(testCatalog(), onTired, "debug_pip", "debug_big_block", "debug_big_block", "debug_huge_block")
	for range 2 {
		playNamedCard(t, f, "debug_big_block", 0)
	}
	// The last card costs exactly what remains. It still repeats and
	// forces the turn to end, with three locked and one already returned.
	card := f.Hand[0]
	check.FatalIf(t, !f.WouldOverexert(card), "first turn had more than seven available")
	cmd := Command{Kind: PlayCard, Num: card.Num}
	next := mustPredict(t, f, cmd).Then.Next
	check.FatalIf(t, next == nil || *next != (Bar{Used: 2, Locked: 2}), "forecast: %+v", next)
	mustApply(t, f, cmd)
	check.FatalIf(t, f.Round != 2 || f.Strains() != 1 || *f.barNow() != *next, "turn %d: %+v, strain %d", f.Round, f.barNow(), f.Strains())
	f.pass(t)
	check.FatalIf(t, f.Locked != 0 || f.Exertion != 0, "turn three: %+v", f.barNow())
}

func TestOpeningRefundPrecedesNextTurnCosts(t *testing.T) {
	cat := withContent(t, `aura { id="debug_upkeep", name="Upkeep", text="spend 4", on_turn={tire(4)} }`)
	f := arrivalFight(cat, onTired, "debug_pip", "debug_big_block", "debug_big_block")
	f.SetAura(You, AuraStack{Aura: "debug_upkeep", Stacks: 1})
	for range 2 {
		playNamedCard(t, f, "debug_big_block", 0)
	}
	// If the opening three still filled the bar at upkeep, only three
	// of its four would fit. All four must apply before ordinary recovery.
	f.pass(t)
	check.FatalIf(t, f.Exertion != 6 || f.Facts().Forced != 4, "used %d, forced %d", f.Exertion, f.Facts().Forced)
}

func TestOnlyTheOpeningCostThatFitIsReturned(t *testing.T) {
	cat := testCatalog()
	o := OpeningAuras{Yours: ruled(cat, onTired, 1, "")}
	f := Trial{Opening: o, Exertion: 8}.Fight(cat, 1, Setup{Health: 50, MaxHealth: 50, Adventurer: "debug_pip", Deck: []CardID{}},
		[]Enemy{cat.NewEnemy("debug_target", 0)})
	check.FatalIf(t, f.Exertion != BarSize, "used %d", f.Exertion)
	f.pass(t)
	check.FatalIf(t, f.Exertion != 6, "eight used before arrival minus two base recovery left %d", f.Exertion)
}
