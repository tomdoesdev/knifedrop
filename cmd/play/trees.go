package main

import (
	"fmt"
	"slices"
	"strings"

	"knifedrop/player"
)

// growing is what you could remember or open now.
func (s screen) growing() {
	if s.v.Undecided {
		s.say("\nWho were you? Remember that before you go anywhere. Type trees to see where each one leads")
	} else {
		s.say("\nMemories: %d   Keepsakes: %d. Type trees to look through everything you could remember", s.v.Memories, s.v.Keepsakes)
	}
	for _, t := range s.v.Trees {
		if t.Why == "" {
			s.row(fmt.Sprintf("unlock %s", t.ID), fmt.Sprintf("Open the %s tree, with a keepsake. %s", t.Name, t.Text))
		}
		s.grows(t)
	}
}

func (s screen) grows(t player.Tree) {
	for _, k := range t.Keystones {
		s.offers("who you were", k.Talent)
		if k.Taken { // the others would offer you the same majors again
			s.offers("major", slices.Concat(k.Steps...)...)
		}
	}
	s.offers("minor", t.Minors...)
}

func (s screen) offers(tier string, talents ...player.Talent) {
	for _, t := range talents {
		if t.Why == "" {
			s.offerTalent(tier, t)
		}
	}
}

func price(memories int) string {
	switch memories {
	case 0:
		return ""
	case 1:
		return ", for a memory"
	}
	return fmt.Sprintf(", for %d memories", memories)
}

// trees is every tree, whether you've opened it or not. Once you've chosen who you were in
// one, the others you could have been don't matter.
func (s screen) trees() {
	s.say("Memories: %d   Keepsakes: %d. A keepsake opens a tree", s.v.Memories, s.v.Keepsakes)
	for _, t := range s.v.Tiers {
		if t.Price > 0 {
			s.say("You have %d of %d %s talents%s each", t.Taken, t.Room, t.Tier, price(t.Price))
		}
	}
	for _, t := range s.v.Trees {
		s.tree(t)
	}
}

func (s screen) tree(t player.Tree) {
	shut := ""
	if !t.Open {
		shut = ", which you haven't opened"
	}
	s.say("\n%s%s. %s", t.Name, shut, t.Text)
	chosen := slices.ContainsFunc(t.Keystones, func(k player.Keystone) bool { return k.Taken })
	for _, k := range t.Keystones {
		if k.Taken || !chosen {
			s.keystone(k)
		}
	}
	if len(t.Minors) > 0 {
		s.say("\n Minor, for anyone here")
		s.talents(t.Minors)
	}
}

func (s screen) keystone(k player.Keystone) {
	s.say("")
	s.talents([]player.Talent{k.Talent})
	for i, step := range k.Steps {
		s.say("  Major %d", i+1)
		s.talents(step)
	}
}

func (s screen) talents(talents []player.Talent) {
	for _, t := range talents {
		mark := " "
		if t.Taken {
			mark = "*"
		}
		leads := ""
		if len(t.Leads) > 0 {
			leads = " (leads to " + strings.Join(t.Leads, ", ") + ")"
		}
		s.say(" %s %-18s %s: %s%s", mark, t.ID, t.Name, t.Text, leads)
		for _, c := range t.Cards {
			s.say("     %d %s [%d] %s", c.Count, c.Name, c.Cost, withCritical(c.Text, c.Super))
		}
		s.notes(notesIn(t.Cards))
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

// offerTalent prints a complete example for a trade, plus the other choices.
func (s screen) offerTalent(tier string, t player.Talent) {
	command := fmt.Sprintf("remember %s", t.ID)
	note := fmt.Sprintf("%s, %s%s: %s", t.Name, tier, price(t.Price), t.Text)
	if len(t.Trades) > 0 {
		var refs []string
		for _, c := range t.Trades {
			refs = append(refs, fmt.Sprintf("%s#%d", c.ID, c.Num))
		}
		command += " replace " + refs[0]
		note += " Choose one of " + strings.Join(refs, ", ")
	}
	s.row(command, note)
}
