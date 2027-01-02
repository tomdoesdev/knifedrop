package words

import (
	"testing"

	"knifedrop/engine/internal/model"
	"knifedrop/engine/player"
	"knifedrop/internal/check"
)

func TestIncomingWords(t *testing.T) {
	for _, tc := range []struct {
		f    player.Forecast
		want string
	}{
		{player.Forecast{}, "0 incoming"},
		{player.Forecast{Incoming: 7}, "7 incoming"},
		{player.Forecast{Incoming: -3}, "Recover 3 health"},
		{player.Forecast{Incoming: 50, Lethal: true}, "50 incoming · Lethal"},
		{player.Forecast{Incoming: 7, Open: true}, "7 incoming · Hidden cards, dice or moves could change this"},
		{player.Forecast{Incoming: 7, Lethal: true, Uncertain: true}, "Incoming unknown"},
	} {
		got := Incoming(tc.f)
		check.ErrorIf(t, got != tc.want, "got %q, want %q", got, tc.want)
	}
}

func TestSocketWords(t *testing.T) {
	for cost, want := range map[string]string{
		"even": "Accepts a 2, 4 or 6.", "odd": "Accepts a 1, 3 or 5.", "high": "Accepts any die from 4 to 6.",
		"any": "Accepts any die from 1 to 6.", "mark:a": "Requires a die marked a.",
	} {
		sockets := Sockets(player.Card{Cost: cost})
		check.ErrorIf(t, len(sockets) != 1 || sockets[0].Hint != want, "%s: %+v", cost, sockets)
	}
	paying := Sockets(player.Card{Cost: "charge:8", Charged: 3})
	check.ErrorIf(t, len(paying) != 1 || paying[0].Label != "3/8", "%+v", paying)
}

// Everything that a choice names has to be there, above all who it hits.
func TestChoiceWords(t *testing.T) {
	names := Names{1: "Jab", 2: "die 1 (6)", 3: "rank 1 Rat"}
	got := names.Describe(model.Command{Action: "play", Source: 1, Roll: 2, Target: 3})
	want := "play Jab#1 die 1 (6)#2 → rank 1 Rat#3"
	check.ErrorIf(t, got != want, "got %q, want %q", got, want)
}
