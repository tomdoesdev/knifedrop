package player

import (
	"os"
	"testing"

	"knifedrop/internal/check"
	"knifedrop/sim"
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

// Your deck shows what a card costs with its memory fragment, and not only once you're in a fight.
func TestAFragmentsDiscountShowsInYourDeck(t *testing.T) {
	cat, err := sim.Compile(os.DirFS("../assets/content"), os.DirFS("../scenarios/content"))
	check.NoError(t, err)
	for fragment, want := range map[sim.FragmentID]int{"": 1, "debug_cheap": 0, "debug_heavy": 1} {
		grown := sim.Growth{Fragment: fragment}
		inDeck := display{cat}.viewDeck(sim.DeckEntry{Card: "debug_block", Growth: grown})
		printed := display{cat}.printed(sim.Card{ID: "debug_block", Growth: grown})
		check.ErrorIf(t, inDeck.Cost != want || printed.Cost != want, "with %q, it costs %d in your deck and %d printed, want %d", fragment, inDeck.Cost, printed.Cost, want)
	}
}
