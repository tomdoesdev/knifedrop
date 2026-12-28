package main

import (
	"strings"
	"testing"

	"knifedrop/session"
)

func TestInspecting(t *testing.T) {
	setup := `{"setup":{"seed":1,"hand":["debug_chain_hit"],"draw":["debug_block"],"enemies":[{"id":"debug_skeleton","at":"r1","step":2},{"id":"debug_archer","at":"r3","step":1}],"equipped":["debug_gauntlet"]}}`
	s, err := session.Replay(testCatalog(t), t.TempDir(), "setup", strings.NewReader(setup))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := s.Close(); err != nil {
			t.Error(err)
		}
	})
	checkOnlyWorn(t, typed(t, s, "look"))
	typed(t, s, "play debug_fire")
	for _, tc := range []struct{ text, has, hasnt string }{
		{"signs", "has (", "%!"},
		{"inspect r1", "more damage with hits", "Archer"},
		{"inspect R1", "2 fire damage each turn", "Archer"},
		{"inspect r3", "2 fire damage each turn", "Skeleton at"},
		{"inspect", "Skeleton at r1", "no enemy"},
		{"inspect", "Archer at r3", "no enemy"},
		{"inspect r2", "no enemy there", "Skeleton"},
	} {
		got := typed(t, s, tc.text)
		if !strings.Contains(got, tc.has) || strings.Contains(got, tc.hasnt) {
			t.Errorf("%s: want %q and not %q in\n%s", tc.text, tc.has, tc.hasnt, got)
		}
	}
}

// checkOnlyWorn is for equipment you can't use, so there's nothing to type for it.
func checkOnlyWorn(t *testing.T, got string) {
	t.Helper()
	if !strings.Contains(got, "Wearing") || strings.Contains(got, "activate debug_gauntlet") {
		t.Errorf("there's nothing to activate, but it says\n%s", got)
	}
}

func typed(t *testing.T, s *session.Session, text string) string {
	t.Helper()
	var out strings.Builder
	if err := answer(s, &out, text); err != nil {
		t.Fatal(err)
	}
	return out.String()
}

func TestReadingTheLog(t *testing.T) {
	setup := `{"setup":{"seed":1,"hand":["debug_chain_hit"],"draw":["debug_block"],"enemies":[{"id":"debug_skeleton","at":"r1","step":1}]}}`
	s, err := session.Replay(testCatalog(t), t.TempDir(), "setup", strings.NewReader(setup))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := s.Close(); err != nil {
			t.Error(err)
		}
	})
	if got := typed(t, s, "log"); strings.Count(got, "Nothing yet") != 2 {
		t.Errorf("nothing's happened yet, but it says\n%s", got)
	}
	typed(t, s, "play debug_chain_hit r1")
	typed(t, s, "end")
	to, by, _ := strings.Cut(typed(t, s, "log"), "What you did:")
	if !strings.Contains(to, "The Debug Skeleton attacks") || !strings.Contains(by, "The Debug Skeleton takes 4 damage from Debug Chain Hit.") {
		t.Errorf("got\n%s\nand\n%s", to, by)
	}
}
