package words

import (
	"fmt"
	"strings"

	"knifedrop/engine/player"
)

// Shows is the number and the mark on a face.
func Shows(r player.Roll) string { return strings.TrimSpace(fmt.Sprintf("%d %s", r.Value, r.Mark)) }

// Besides goes after that: its enchant, and in brackets what it gained and
// whether you hold it. It isn't part of a roll's name.
func Besides(r player.Roll) string {
	text := pick(r.Enchant == "", "", " with "+r.Enchant)
	var state []string
	if r.Growth > 0 {
		state = append(state, fmt.Sprintf("+%d", r.Growth))
	}
	if r.Held {
		state = append(state, "held")
	}
	if len(state) > 0 {
		text += " (" + strings.Join(state, ", ") + ")"
	}
	return text
}

// Face is everything about one of them.
func Face(r player.Roll) string { return Shows(r) + Besides(r) }

// DieOut says why you can't spend a die, if you can't.
func DieOut(d player.Die) string {
	switch {
	case d.Resting:
		return "Sits out this turn"
	case d.Spent:
		return "Spent this turn"
	}
	return ""
}
