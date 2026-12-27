package main

import (
	"fmt"
	"strings"

	"knifedrop/player"
)

// placed is a card in the line, and what you'd type to move it.
func (s screen) placed(p player.Placed) {
	s.say("  %s  your %s: %s", p.At, p.Name, p.Text)
	if len(p.Moves) == 0 {
		return
	}
	var to []string
	for _, at := range p.Moves {
		to = append(to, at.String())
	}
	s.row(fmt.Sprintf("move %s#%d ...", p.ID, p.Num), "to "+strings.Join(to, ", "))
}
