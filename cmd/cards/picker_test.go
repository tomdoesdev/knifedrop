package main

import (
	"strings"
	"testing"
)

// A raw Lua token in a menu is as unhelpful as a missing explanation.
func checkWording(t *testing.T, o pickerOption) {
	t.Helper()
	if o.Name == "" || strings.TrimSpace(o.Says) == "" || strings.Contains(o.Says, "{") || o.Says == o.ID {
		t.Errorf("missing picker wording for %s: %q", o.ID, o.Says)
	}
}

func TestPickerDescriptions(t *testing.T) {
	b := workshopCopy(t)
	for _, space := range []string{"game", "debug"} {
		t.Run(space, func(t *testing.T) {
			s := shelfOf(t, b, space)
			checkStatusOptions(t, s, space == "debug")
			checkOwnerOptions(t, s, space == "debug")
			checkTrialOptions(t, s)
		})
	}
}

// The status list should reflect the selected workspace even though trial
// fights always run against test content.
func checkStatusOptions(t *testing.T, s *effectShelf, debug bool) {
	t.Helper()
	byID := map[string]string{}
	for _, a := range s.Auras {
		checkWording(t, pickerOption{a.ID, a.Name, a.Says})
		byID[a.ID] = a.Says
	}
	if !strings.Contains(byID["immobilized"], "move") {
		t.Error("missing Immobilized in the status picker")
	}
	if !strings.Contains(byID["harrying"], "exertion") {
		t.Error("missing Harrying explanation")
	}
	if _, ok := byID["debug_coat"]; ok != debug {
		t.Error("wrong status library")
	}
}

func checkOwnerOptions(t *testing.T, s *effectShelf, debug bool) {
	t.Helper()
	for _, owner := range s.Owners {
		checkWording(t, owner.pickerOption)
		if !debug && strings.HasPrefix(owner.ID, "debug_") {
			t.Errorf("trial attachment in game: %s", owner.ID)
		}
	}
}

func checkTrialOptions(t *testing.T, s *effectShelf) {
	t.Helper()
	if len(s.TrialCards) != len(testHand) || len(s.Opponents) != len(testOpponents) {
		t.Fatal("missing trial choices")
	}
	for _, card := range s.TrialCards {
		checkWording(t, card)
	}
	for _, enemy := range s.Opponents {
		checkWording(t, enemy)
	}
}
