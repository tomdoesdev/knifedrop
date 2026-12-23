package headless

import (
	"slices"
	"testing"

	"knifedrop/sim"
)

// Your class changes the gear you start with, and any you could find.
func TestChoicesSuitYourClass(t *testing.T) {
	for adventurer, card := range map[sim.AdventurerID]sim.CardID{"marta": "guarded_slash", "pip": "drain"} {
		c := Choice{Fight: PracticeFight() + 1, Adventurer: adventurer, Weapon: "rusty_sword", Offhand: "shield"}
		s, err := c.Setup(1)
		if err != nil {
			t.Fatal(err)
		}
		if got := s.Gear[0].Cards; !slices.Contains(got, card) {
			t.Errorf("%s starts with %v, without %s", adventurer, got, card)
		}
		found := 0
		for _, f := range s.Dungeon.Floors {
			for _, thing := range f.Legend {
				if g := thing.Gear; g != nil && g.ID == "longsword" {
					found++
					if !slices.Contains(g.Cards, card) {
						t.Errorf("%s would find a longsword with %v, without %s", adventurer, g.Cards, card)
					}
				}
			}
		}
		if found == 0 {
			t.Errorf("%s has no longsword to find", adventurer)
		}
	}
}
