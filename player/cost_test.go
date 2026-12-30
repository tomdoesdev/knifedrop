package player

import (
	"os"
	"testing"

	"knifedrop/internal/check"
	"knifedrop/sim"
)

// A card whose cost depends on the enemy says so, and each target has its own price.
func TestEachTargetHasItsOwnCost(t *testing.T) {
	low, high := sim.DiceCost{Sockets: []sim.Socket{{From: 1}}}, sim.DiceCost{Sockets: []sim.Socket{{From: 4}}}
	c := Card{Dice: low, CostVaries: true}
	aimed := c.Aimed(&Target{Dice: high})
	check.ErrorIf(t, aimed.Dice.String() != high.String() || aimed.CostVaries, "aimed, it costs %s", aimed.Dice)
	check.ErrorIf(t, c.Aimed(nil).Dice.String() != low.String() || !c.Aimed(nil).CostVaries, "it changed before you aimed it")
}

// Your deck shows what a card costs with its memory fragment, and not only once you're in a fight.
func TestAFragmentsDiscountShowsInYourDeck(t *testing.T) {
	cat, err := sim.Compile(os.DirFS("../assets/content"), os.DirFS("../scenarios/content"))
	check.NoError(t, err)
	for fragment, want := range map[sim.FragmentID]string{"": "4 or higher", "debug_cheap": "3 or higher", "debug_heavy": "4 or higher"} {
		grown := sim.Growth{Fragment: fragment}
		inDeck := display{cat}.viewDeck(sim.DeckEntry{Card: "debug_loud_hit", Growth: grown})
		printed := display{cat}.printed(sim.Card{ID: "debug_loud_hit", Growth: grown})
		check.ErrorIf(t, inDeck.Dice.String() != want || printed.Dice.String() != want, "with %q, it costs %s in your deck and %s printed, want %s", fragment, inDeck.Dice, printed.Dice, want)
	}
}
