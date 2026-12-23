package headless

import (
	"slices"
	"testing"

	"knifedrop/sim"
)

// Your class changes the gear you start with.
func TestChoicesSuitYourClass(t *testing.T) {
	for adventurer, card := range map[sim.AdventurerID]sim.CardID{"marta": "guarded_slash", "pip": "drain"} {
		s, err := Choice{Adventurer: adventurer, Weapon: "rusty_sword"}.Setup(1)
		if err != nil {
			t.Fatal(err)
		}
		if got := s.Gear[0].Cards; !slices.Contains(got, card) {
			t.Errorf("%s starts with %v, without %s", adventurer, got, card)
		}
	}
}
