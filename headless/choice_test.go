package headless

import (
	"slices"
	"testing"

	"knifedrop/sim"
)

// Whoever you pick decides which tree you wake up with.
func TestChoicesDecideYourTree(t *testing.T) {
	for adventurer, tree := range map[sim.AdventurerID]sim.TreeID{"debug_marta": "debug_brawler", "debug_pip": "debug_shaman"} {
		s, err := Choice{Adventurer: adventurer}.Setup(1)
		if err != nil {
			t.Fatal(err)
		}
		if got := s.Trees; !slices.Equal(got, []sim.TreeID{tree}) {
			t.Errorf("%s starts with %v, want %s", adventurer, got, tree)
		}
	}
}
