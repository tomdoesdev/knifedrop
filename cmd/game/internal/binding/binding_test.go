package binding

import (
	"maps"
	"os"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/hajimehoshi/ebiten/v2"

	"knifedrop/internal/check"
)

// Give every action a key of its own, then make one mistake at a time.
func plain() map[string][]string {
	names := map[string][]string{}
	for i, a := range Actions() {
		names[string(a)] = []string{string(rune('A' + i))}
	}
	return names
}

func TestEachPlaceHasItsOwnMeaning(t *testing.T) {
	names := plain()
	maps.Copy(names, map[string][]string{"left": {"ArrowLeft"}, "turn_left": {"ArrowLeft", "F1"}, "inventory": {"F2"}, "end_turn": {"F2"}, "cancel": {"MouseRight"}})
	s, err := New(names)
	check.NoError(t, err)
	for _, tc := range []struct {
		place Place
		key   ebiten.Key
		want  Action
	}{
		{Dragging, ebiten.KeyArrowLeft, TurnLeft}, {Moving, ebiten.KeyArrowLeft, Left}, {Moving, ebiten.KeyF1, TurnLeft},
		{Menu, ebiten.KeyArrowLeft, Left}, {Menu, ebiten.KeyF1, ""}, {Table, ebiten.KeyF2, Inventory}, {Fight, ebiten.KeyF2, EndTurn},
		{Menu, ebiten.KeyF2, ""}, {Table, MouseRight, Cancel}, {Table, ebiten.KeyF9, ""},
	} {
		check.ErrorIf(t, s.At(tc.place, tc.key) != tc.want, "%s in %s: got %q, want %q", Name(tc.key), tc.place, s.At(tc.place, tc.key), tc.want)
	}
	check.ErrorIf(t, s.Label(Dragging, TurnLeft) != "←" || s.Label(Moving, TurnLeft) != "F1", "labels should name a key that works here")
	check.ErrorIf(t, Set{}.At(Menu, ebiten.KeyEnter) != "" || Set{}.Label(Menu, Back) != "", "an empty set did something")
}

func TestInvalidBindings(t *testing.T) {
	for _, tc := range []struct {
		action string
		keys   []string
		want   string
	}{
		{"deck", nil, "deck needs a key"},
		{"dance", []string{"F1"}, "no action called dance"},
		{"deck", []string{"Hyperspace"}, `no key called "Hyperspace"`},
		{"deck", []string{"MouseLeft"}, `no key called "MouseLeft"`},
		{"deck", []string{"Shift"}, "ShiftLeft or ShiftRight"},
		{"deck", plain()["inventory"], "is both"},
		{"end_turn", plain()["deck"], "in a fight"},
		{"turn_left", plain()["left"], "turn_left needs a key that does nothing else in moving an item"},
		{"peek", plain()["next"], "peek needs a key that does nothing else in the table"},
	} {
		names := plain()
		names[tc.action] = tc.keys
		_, err := New(names)
		check.ErrorIf(t, err == nil || !strings.Contains(err.Error(), tc.want), "want %q, got %v", tc.want, err)
	}
	names := plain()
	names["end_turn"] = names["inventory"]
	_, err := New(names)
	check.NoError(t, err)
}

func TestLoadBindings(t *testing.T) {
	_, err := Load(os.DirFS("../../../../assets/look"))
	check.NoError(t, err)
	_, err = Load(fstest.MapFS{file: {Data: []byte(`return { deck = "D" }`)}})
	check.ErrorIf(t, err == nil || !strings.Contains(err.Error(), "controls.lua.deck"), "got %v", err)
}

func TestKeyNames(t *testing.T) {
	for name, want := range map[string]string{"1": "1", "E": "E", "Escape": "Esc", "ArrowUp": "↑", "Space": "Space", "MouseMiddle": "Middle click", "Numpad1": "Numpad1"} {
		k, err := Key(name)
		check.NoError(t, err)
		check.ErrorIf(t, Name(k) != want, "%s reads as %s", name, Name(k))
	}
	all := Actions()
	check.ErrorIf(t, len(slices.Compact(slices.Sorted(slices.Values(all)))) != len(all), "an action is listed twice")
}
