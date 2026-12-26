package main

import (
	"strings"
	"testing"

	"knifedrop/session"
)

func TestInspecting(t *testing.T) {
	setup := `{"setup":{"seed":1,"hand":["jab"],"draw":["brace"],"enemies":[{"id":"skeleton","at":"r1","step":2},{"id":"archer","at":"r3","step":1}],"equipped":["burning_gauntlet"]}}`
	s, err := session.Replay(t.TempDir(), "setup", strings.NewReader(setup))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := s.Close(); err != nil {
			t.Error(err)
		}
	})
	typed(t, s, "activate burning_gauntlet")
	typed(t, s, "play flamethrower")
	for _, tc := range []struct{ text, has, hasnt string }{
		{"inspect r1", "more damage from hits breaks it", "Archer"},
		{"inspect R1", "2 fire damage a turn", "Archer"},
		{"inspect r3", "2 fire damage a turn", "Skeleton at"},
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

func typed(t *testing.T, s *session.Session, text string) string {
	t.Helper()
	var out strings.Builder
	if err := answer(s, &out, text); err != nil {
		t.Fatal(err)
	}
	return out.String()
}
