package headless

import "testing"

func TestInvalidStackSetups(t *testing.T) {
	cat := testCatalog(t)
	fight := []string{"debug_pack"}
	for _, setup := range []DelveSetup{
		{ID: "debug_dungeon", Stacks: [][]string{fight, fight, fight, fight}},
		{ID: "debug_dungeon", Stacks: [][]string{fight}, Level: 99},
		{ID: "debug_dungeon", Stacks: [][]string{{""}}},
		{ID: "debug_dungeon", Stacks: [][]string{{"missing"}}},
		{ID: "debug_dungeon", Stacks: [][]string{{"debug_camp"}}},
		{ID: "debug_dungeon", Stacks: [][]string{{"debug_boss"}}},
		{ID: "debug_dungeon", Stacks: [][]string{{"debug_market[debug_rat]"}}},
		{ID: "missing", Stacks: [][]string{fight}},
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
