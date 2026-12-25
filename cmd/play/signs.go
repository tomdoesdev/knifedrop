package main

import (
	"fmt"
	"slices"
	"strings"

	"knifedrop/player"
	"knifedrop/sim"
)

// signs is everything you can see, said the way the real game says it: with symbols, and
// not sentences. Each thing's name comes first, then each line of signs.
func (s screen) signs() {
	if s.v.Undecided || s.v.CanGrow {
		s.treeSigns()
	}
	if s.v.Between {
		s.boardSigns(s.v.Row)
		return
	}
	s.fightSigns()
}

func (s screen) fightSigns() {
	s.say("Enemies:")
	for _, e := range s.v.Enemies {
		s.signed(fmt.Sprintf("%s %s", e.At, e.Name), "", e.Signs)
		for _, a := range e.Auras {
			s.say("  %-26s has %s", "", a.Sign)
		}
	}
	s.say("Hand:")
	for _, c := range s.v.Hand {
		s.signed(c.Name, c.Reach, c.Signs)
	}
	s.say("Belt:")
	for _, c := range s.v.Belt {
		s.signed(c.Name, c.Reach, c.Signs)
	}
}

func (s screen) boardSigns(row *player.Row) {
	if row == nil {
		return
	}
	for _, a := range row.Asks {
		s.signed(fmt.Sprintf("Floor %d: %s", a.Floor, a.Text), "", []sim.Signs{a.Signs})
	}
	for _, c := range everyCard(row) {
		s.signed(c.Name, "", c.Signs)
	}
	s.stopSigns(row.Map.Stops)
}

// stopSigns is each kind of stop on the map, once.
func (s screen) stopSigns(all []player.Stop) {
	said := map[sim.StopID]bool{}
	for _, stop := range all {
		if !said[stop.ID] {
			s.signed(stop.Name, "", stop.Signs)
		}
		said[stop.ID] = true
	}
}

func (s screen) treeSigns() {
	for _, t := range s.v.Trees {
		for _, k := range t.Keystones {
			s.signed(k.Name, "", k.Signs)
			for _, m := range slices.Concat(k.Steps...) {
				s.signed(m.Name, "", m.Signs)
			}
		}
	}
}

// signed is one thing, and what it does. A reach is how many enemies deep.
func (s screen) signed(name, reach string, lines []sim.Signs) {
	var all []string
	for _, line := range lines {
		all = append(all, line.String())
	}
	text := strings.Join(all, " / ")
	if reach != "" {
		text += " [reach " + reach + "]"
	}
	s.say("  %-26s %s", name, text)
}
