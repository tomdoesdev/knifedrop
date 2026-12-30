package main

import (
	"fmt"

	"knifedrop/player"
)

// found is a reward before accepting it.
func (s screen) found(v *player.Row) {
	s.say("\nReward. Cards you can take: %d. You keep them for the rest of the run:", v.Picks)
	for _, c := range v.Found {
		s.row("pick "+string(c.ID), c.Name+". "+s.costing(c.Item, c.Cost, c.Dice)+withCritical(c.Text, c.Super)+having(&c))
	}
	for _, f := range v.FoundFragments {
		s.row("pick "+string(f.ID), fmt.Sprintf("%s, from the %s. %s", f.Name, f.Class, f.Text))
	}
	if v.Rerolls > 0 {
		s.row("reroll", "Swap them for different ones, once")
	}
	if v.Decline > 0 {
		s.row("pick none", fmt.Sprintf("Take %d memories instead", v.Decline))
	} else {
		s.row("pick none", "Take nothing more")
	}
	s.notes(notesIn(v.Found))
}
