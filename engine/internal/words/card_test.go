package words

import (
	"slices"
	"testing"

	"knifedrop/engine/player"
)

// The engine interrupts if it can and otherwise delays. Never promise both.
func TestTimingWords(t *testing.T) {
	for _, tc := range []struct {
		card player.Card
		want []string
	}{
		{player.Card{Interrupt: true, Delay: 2}, []string{"Interrupt, or delay 2"}},
		{player.Card{Interrupt: true}, []string{"Interrupt cast"}},
		{player.Card{Delay: 1}, []string{"Delay 1"}},
	} {
		if got := DescribeCard(tc.card).Lines; !slices.Equal(got, tc.want) {
			t.Errorf("got %q, want %q", got, tc.want)
		}
	}
}

func TestPlainWords(t *testing.T) {
	for _, tc := range []struct {
		card player.Card
		want string
	}{
		{player.Card{RankBonus: 7, BonusRanks: []int{3, 4, 5, 6}}, "+7 at ranks 3 to 6"},
		{player.Card{RankBonus: 7, BonusRanks: []int{2, 1}}, "+7 at ranks 1 and 2"},
		{player.Card{RankBonus: 7, BonusRanks: []int{1, 3, 6}}, "+7 at ranks 1, 3 and 6"},
		{player.Card{Ranks: []int{1}}, "Only rank 1"},
		{player.Card{ExtraDice: 1}, "Roll 1 extra die for this fight"},
		{player.Card{ExtraDice: 2}, "Roll 2 extra dice for this fight"},
		{player.Card{Starts: true}, "Starts in hand"},
		{player.Card{Stays: true}, "Stays in hand"},
		{player.Card{Once: true}, "Use once a fight"},
		{player.Card{Cover: "Ember"}, "Cover a die · Ember"},
	} {
		if got := DescribeCard(tc.card).Lines; !slices.Equal(got, []string{tc.want}) {
			t.Errorf("got %q, want %q", got, tc.want)
		}
	}
}
