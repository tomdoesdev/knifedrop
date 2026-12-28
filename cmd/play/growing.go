package main

import (
	"fmt"
	"strings"

	"knifedrop/player"
)

// growing is what you have to spend, and what you could do to your cards with it.
func (s screen) growing() {
	s.say("\nMemories: %d   Imbue slots: %d, with %d used", s.v.Memories, s.v.ImbueSlots, s.v.Imbued)
	for _, f := range s.v.Fragments {
		s.say("Memory fragment: %s (%s). %s", f.Name, f.Class, f.Text)
		if len(f.Into) > 0 {
			s.row(fmt.Sprintf("imbue %s into ...", f.ID), strings.Join(s.owned(f.Into), ", "))
		}
	}
}

// owned names some of your own cards, the way you'd type them.
func (s screen) owned(nums []int) []string {
	var all []string
	for _, c := range s.v.Own {
		for _, num := range nums {
			if c.Num == num {
				all = append(all, fmt.Sprintf("%s#%d", c.ID, num))
			}
		}
	}
	return all
}

// classes is every class there is, and its fragments.
func (s screen) classes() {
	for _, c := range player.Classes(s.catalog) {
		s.say("\n%s. %s", c.Name, c.Text)
		if c.Always != "" {
			s.say("  Always: %s", c.Always)
		}
		for _, f := range c.Fragments {
			s.say("  %-18s %s", f.Name, f.Text)
		}
	}
}

func (s screen) classSigns() {
	for _, c := range s.catalog.Classes() {
		s.signed(c.Name, c.Signs(s.catalog))
		for _, id := range c.ID.Fragments(s.catalog) {
			f := id.Kind(s.catalog)
			s.signed(f.Name, f.Signs(s.catalog))
		}
	}
}
