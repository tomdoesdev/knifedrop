package words

import (
	"fmt"
	"strings"

	"knifedrop/engine/internal/model"
	"knifedrop/engine/player"
)

// NoRoom is a promise the rules keep, so both clients use the same words.
const NoRoom = "No free place. It would go in your backpack, and do nothing there."

var turned = []string{"", "turned once", "turned twice", "turned three times"}

// Move names where an item would go, counting columns and rows from one.
func Move(v player.View, c model.Command) string {
	if c.Action == "unequip" {
		return "Put it in your backpack. It does nothing there."
	}
	box := v.Container(c.Place.Container)
	parts := []string{box.Name}
	if !box.Slot {
		parts = append(parts, fmt.Sprintf("column %d, row %d", c.Place.X+1, c.Place.Y+1))
	}
	if c.Place.Turn > 0 {
		parts = append(parts, turned[c.Place.Turn])
	}
	if other, ok := v.Displaced(c); ok {
		parts = append(parts, "in place of "+other.Name)
	}
	return strings.Join(parts, ", ")
}
