package fit

import (
	"testing"

	"knifedrop/internal/check"
)

func TestTurns(t *testing.T) {
	for want, rows := range map[int][]string{1: {"##", "##"}, 2: {"###"}, 4: {"##", "#.", "#."}} {
		s, err := Read(rows)
		check.NoError(t, err)
		check.ErrorIf(t, !s.Tidy() || len(s.Turns()) != want, "%v has %d ways round, want %d", rows, len(s.Turns()), want)
	}
	for _, rows := range [][]string{{}, {".."}, {"#", "##"}, {"x"}} {
		_, err := Read(rows)
		check.ErrorIf(t, err == nil, "accepted %q", rows)
	}
	for _, rows := range [][]string{{".#"}, {"#.", ".#"}} {
		s, _ := Read(rows)
		check.ErrorIf(t, s.Tidy(), "accepted %q", rows)
	}
}
