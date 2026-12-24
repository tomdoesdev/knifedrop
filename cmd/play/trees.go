package main

import (
	"fmt"
	"strings"

	"knifedrop/player"
	"knifedrop/sim"
)

// growing is what you could remember or open now.
func (s screen) growing() {
	s.say("\nMemories: %d   Keepsakes: %d. Type trees to look through everything you could remember", s.v.Memories, s.v.Keepsakes)
	for _, t := range s.v.Trees {
		if t.Why == "" {
			s.row(fmt.Sprintf("unlock %s", t.ID), fmt.Sprintf("Open the %s tree, with a keepsake. %s", t.Name, t.Text))
		}
		for _, step := range t.Steps {
			s.offers(step)
		}
	}
}

func (s screen) offers(step []player.Talent) {
	for _, t := range step {
		if t.Why == "" {
			s.row(fmt.Sprintf("remember %s", t.ID), fmt.Sprintf("%s, for %d memories: %s", t.Name, t.Price, t.Text))
		}
	}
}

// trees is every tree, whether you've opened it or not.
func (s screen) trees() {
	s.say("Memories: %d   Keepsakes: %d. A talent costs %d memories, and a keepsake opens a tree. Choose one talent at each step", s.v.Memories, s.v.Keepsakes, sim.TalentPrice)
	for _, t := range s.v.Trees {
		shut := ""
		if !t.Open {
			shut = ", which you haven't opened"
		}
		s.say("\n%s%s. %s", t.Name, shut, t.Text)
		for i, step := range t.Steps {
			s.say(" Step %d", i+1)
			s.step(step)
		}
	}
}

func (s screen) step(talents []player.Talent) {
	for _, t := range talents {
		mark := " "
		if t.Taken {
			mark = "*"
		}
		s.say(" %s %-18s %s: %s", mark, t.ID, t.Name, t.Text)
		for _, c := range t.Cards {
			s.say("     %d %s [%d] %s", c.Count, c.Name, c.Cost, c.Text)
		}
	}
}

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
