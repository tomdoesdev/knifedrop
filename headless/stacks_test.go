package headless

import (
	"testing"

	"knifedrop/sim"
)

// Reject a mixed setup instead of silently interpreting it as one layout
// and discarding the author's other constraints.
func TestInvalidStackSetups(t *testing.T) {
	cat := testCatalog(t)
	three := [][]string{{"rats"}, {"merchant"}, {"chest"}}
	board := sim.TheBoard()
	for _, setup := range []DelveSetup{
		{ID: "crown", Stacks: three[:2]},
		{ID: "crown", Stacks: three, Shape: &board},
		{ID: "crown", Stacks: three, Grids: []sim.Grid{}},
		{ID: "crown", Stacks: three, Level: 99},
		{ID: "crown", Stacks: [][]string{{""}, {"rats"}, {"rats"}}},
		{ID: "crown", Stacks: [][]string{{"missing"}, {"rats"}, {"rats"}}},
		{ID: "debug_dungeon", Stacks: three},
	} {
		if _, err := setup.build(cat); err == nil {
			t.Errorf("accepted invalid stacks: %+v", setup)
		}
	}
}

func TestInvalidStackLines(t *testing.T) {
	for _, text := range []string{
		`{"pass":1,"tool":"hook"}`,
		`{"stack":1,"pass":1}`,
		`{"stack":-1}`,
		`{"stack":1,"source":-1}`,
		`{"leave":true,"source":2}`,
		`{"keeper":true,"tool":"lantern"}`,
	} {
		if _, err := Parse([]byte(text)); err == nil {
			t.Errorf("accepted invalid action: %s", text)
		}
	}
}
