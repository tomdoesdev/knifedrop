package sim

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
)

// Lasts is how long someone has an aura for, or nothing if it's for the rest of the fight. If
// it doesn't all end at once, it says how much of it ends when. It never says what gave it to
// them, because that doesn't change what they can do about it.
func (a AuraOn) Lasts() string {
	ends := a.endings()
	if len(ends) == 1 {
		return strings.TrimSpace(ends[0].words())
	}
	var all []string
	for _, e := range ends {
		all = append(all, fmt.Sprintf("%d%s", e.Stacks, cmp.Or(e.words(), " for the rest of the fight")))
	}
	if a.more == lastsLonger {
		return strings.Join(all, ", then ")
	}
	return strings.Join(all, ", ")
}

// endings is every part of it, first to last, with any that end together added up.
func (a AuraOn) endings() []Share {
	if a.more == lastsLonger {
		return a.takingTurns()
	}
	var all []Share
	for _, p := range a.Parts {
		if i := slices.IndexFunc(all, func(o Share) bool { return o.Term == p.Term }); i >= 0 {
			all[i].Stacks += p.Stacks
			continue
		}
		all = append(all, p)
	}
	slices.SortStableFunc(all, func(p, o Share) int { return cmp.Compare(p.goesAfter(), o.goesAfter()) })
	if a.MaxStacks == 1 {
		return all[max(0, len(all)-1):] // there's only ever one, so only the last to end matters
	}
	return all
}

// takingTurns is for an aura where the strongest part goes first, and the next one waits for it.
func (a AuraOn) takingTurns() []Share {
	var all []Share
	for _, p := range a.Parts {
		i := slices.IndexFunc(all, func(o Share) bool { return o.Stacks == p.Stacks && o.Until == p.Until })
		switch {
		case i < 0:
			all = append(all, p)
		case all[i].Turns == 0 || p.Turns == 0:
			all[i].Turns = 0
		default:
			all[i].Turns += p.Turns
		}
	}
	slices.SortStableFunc(all, func(p, o Share) int { return cmp.Compare(o.Stacks, p.Stacks) })
	return all
}

// goesAfter puts things in the order they end: by time, then when something happens, then never.
func (t Term) goesAfter() int {
	const something, never = 1 << 20, 1 << 21
	switch {
	case t.Turns > 0:
		return t.Turns
	case t.Until != "":
		return something
	}
	return never
}
