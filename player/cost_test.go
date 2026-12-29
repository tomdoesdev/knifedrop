package player

import (
	"testing"

	"knifedrop/internal/check"
)

// A card whose cost depends on the enemy says so, and each target has its own price.
func TestEachTargetHasItsOwnCost(t *testing.T) {
	c := Card{Cost: 1, CostVaries: true}
	aimed := c.Aimed(&Target{Cost: 4, Over: true})
	check.ErrorIf(t, aimed.Cost != 4 || !aimed.Overexerts || aimed.CostVaries, "aimed, it costs %d", aimed.Cost)
	check.ErrorIf(t, c.Aimed(nil).Cost != 1 || !c.Aimed(nil).CostVaries, "it changed before you aimed it")
	same := Card{Cost: 2}.Aimed(&Target{Cost: 0})
	check.ErrorIf(t, same.Cost != 2, "a card with one price now costs %d", same.Cost)
}
