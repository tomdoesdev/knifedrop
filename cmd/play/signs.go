package main

import (
	"fmt"
	"strings"

	"knifedrop/player"
	"knifedrop/sim"
)

// signs is everything you can see, said the way the real game says it: with symbols, and
// not sentences. Each thing's name comes first, then each line of signs.
func (s screen) signs() {
	if s.v.Between {
		s.classSigns()
		s.boardSigns(s.v.Row)
		return
	}
	s.fightSigns()
}

func (s screen) fightSigns() {
	s.say("Enemies:")
	for _, e := range s.v.Enemies {
		s.signed(fmt.Sprintf("%s %s", e.At, e.Name), e.Signs)
		for _, a := range e.Auras {
			s.say("  %-26s has %s", "", a.Sign.String(s.catalog))
		}
	}
	s.say("Hand:")
	for _, c := range s.v.Hand {
		s.signed(c.Name, c.Signs)
	}
	s.say("Equipped:")
	for _, c := range s.v.Equipped {
		s.signed(c.Name, c.Signs)
	}
}

func (s screen) boardSigns(row *player.Row) {
	if row == nil {
		return
	}
	for _, c := range everyCard(row) {
		s.signed(c.Name, c.Signs)
	}
	for _, g := range row.Grids {
		for _, c := range g.Ends {
			s.signed(c.Name, c.Signs)
		}
	}
}

// signed is one thing, and what it does.
func (s screen) signed(name string, lines []sim.Signs) {
	var all []string
	for _, line := range lines {
		all = append(all, line.String(s.catalog))
	}
	s.say("  %-26s %s", name, strings.Join(all, " / "))
}
