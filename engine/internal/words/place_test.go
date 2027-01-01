package words

import (
	"testing"

	"knifedrop/engine/internal/model"
	"knifedrop/engine/player"
	"knifedrop/internal/check"
)

// A move names the place the way a player would count it, and the item in the way.
func TestPlaceWords(t *testing.T) {
	v := player.View{
		Containers: []player.Container{{Key: "hand", Name: "Hand", Slot: true}, {Key: "sack", Name: "Sack", Columns: 3, Rows: 3}},
		Gear:       []player.Item{{ID: 1, Name: "Long hook", Place: player.Place{Container: "hand"}}, {ID: 2, Name: "Bead"}},
	}
	for want, c := range map[string]model.Command{
		"Hand, in place of Long hook":                     {Action: "stow", Source: 2, Place: model.Place{Container: "hand"}},
		"Sack, column 2, row 3":                           {Action: "stow", Source: 2, Place: model.Place{Container: "sack", X: 1, Y: 2}},
		"Sack, column 1, row 1, turned once":              {Action: "stow", Source: 1, Place: model.Place{Container: "sack", Turn: 1}},
		"Put it in your backpack. It does nothing there.": {Action: "unequip", Source: 1},
	} {
		check.ErrorIf(t, Move(v, c) != want, "got %q, want %q", Move(v, c), want)
	}
}
