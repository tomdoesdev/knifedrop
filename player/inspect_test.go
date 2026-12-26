package player

import (
	"slices"
	"testing"
)

func TestAbout(t *testing.T) {
	for _, tc := range []struct {
		name string
		e    Enemy
		want []string
	}{
		{"reeling", Enemy{}, []string{}},
		{"a quick attack", Enemy{Lands: 1}, []string{"Lands when you end your turn"}},
		{"a slow one you've delayed", Enemy{Lands: 3, Breaks: 14, Delays: 1}, []string{
			"Lands in 3 turns, counting this one", "14 more damage from hits breaks it, so it never lands", "You've delayed it, so it hits harder",
		}},
		{"behind someone who's taunting you", Enemy{Shelter: Shelter{75, "the Skeleton Warrior's Taunting"}}, []string{
			"Hits on it do 75% less damage, because of the Skeleton Warrior's Taunting",
		}},
	} {
		if got := about(tc.e); !slices.Equal(got, tc.want) {
			t.Errorf("%s: got %q, want %q", tc.name, got, tc.want)
		}
	}
}
