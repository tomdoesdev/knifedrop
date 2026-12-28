package headless

import (
	"testing"

	"knifedrop/sim"
)

// Whoever you pick decides which class you start as.
func TestChoicesDecideYourClass(t *testing.T) {
	cat := testCatalog(t)
	for adventurer, class := range map[sim.AdventurerID]sim.ClassID{"debug_marta": "debug_first", "debug_pip": "debug_second_start"} {
		s, err := Choice{Adventurer: adventurer}.Setup(cat, 1)
		if err != nil {
			t.Fatal(err)
		}
		if s.Class != class {
			t.Errorf("%s starts as %q, want %s", adventurer, s.Class, class)
		}
	}
}
