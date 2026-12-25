package main

import (
	"slices"

	"knifedrop/player"
)

// inspect shows everything you know about an enemy, or about all of them.
func (s screen) inspect(at string) {
	seen := slices.DeleteFunc(slices.Clone(s.v.Enemies), func(e player.Enemy) bool { return at != "" && e.At.String() != at })
	if len(seen) == 0 {
		s.say("there's no enemy there to inspect.")
	}
	for _, e := range seen {
		s.closely(e)
	}
}

func (s screen) closely(e player.Enemy) {
	s.say("\n%s at %s   Health %d/%d", e.Name, e.At, e.Health, e.MaxHealth)
	s.say("  Now: %s", e.Plan)
	for _, line := range e.About {
		s.say("       %s", line)
	}
	s.notes(e.Notes)
	for _, a := range e.Auras {
		s.say("  %s: %s", aura(a), a.Text)
	}
	if len(e.Auras) == 0 {
		s.say("  Nothing's affecting it")
	}
}
