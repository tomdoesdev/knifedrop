package sim

import (
	"fmt"
	"slices"
	"strings"
)

// Sum is a hit, and everything that made it as hard as it was. What's done is always the total
// of what's said, so the log can't disagree with the rules.
type Sum []Part

// Part is one of the numbers in it.
type Part struct {
	N    int
	What string // what added it or took it away. It's nothing for the number the hit starts from
}

func (s Sum) total() int {
	return sumOf(s, func(p Part) int { return p.N })
}

// with is a new sum, because several blows can start from the same one. Anything that makes no
// difference is left out, and the same thing twice only counts as one.
func (s Sum) with(parts ...Part) Sum {
	all := slices.Clone(s)
	for _, p := range parts {
		if p.N != 0 {
			all = all.and(p)
		}
	}
	return all
}

func (s Sum) and(p Part) Sum {
	i := slices.IndexFunc(s, func(o Part) bool { return o.What == p.What })
	if i < 0 {
		return append(s, p)
	}
	s[i].N += p.N
	return s
}

// whose puts a word in front of everything in it, to say who had it.
func (s Sum) whose(word string) Sum {
	all := slices.Clone(s)
	for i := range all {
		all[i].What = word + " " + all[i].What
	}
	return all
}

func (s Sum) names() string {
	return strings.Join(project(s, func(p Part) string { return p.What }), " and ")
}

// words is nothing if the hit did just what it says, because there's nothing to explain.
func (s Sum) words() string {
	if len(s) == 0 || len(s) == 1 && s[0].What == "" {
		return ""
	}
	said := []string{strings.TrimSpace(fmt.Sprintf("%d %s", s[0].N, s[0].What))}
	for _, p := range s[1:] {
		said = append(said, p.signed())
	}
	return strings.Join(said, ", ")
}

func (p Part) signed() string {
	if p.N < 0 {
		return fmt.Sprintf("−%d %s", -p.N, p.What)
	}
	return fmt.Sprintf("+%d %s", p.N, p.What)
}

// Combine static modifiers by aura name for the combat log. Keep the
// individual contributors to retaliation before a lethal hit removes them.
func (f *Fight) adding(who Subject, s Stat) Sum {
	var all Sum
	for _, id := range f.activeAuras(who) {
		a := id.Kind(f.Catalog)
		if n := a.addsFor(s, who.side()); n != 0 {
			stacks := f.Stacks(who, id)
			all = all.and(Part{n * stacks, a.label()})
			if f.trace != nil && s == DamageReturned {
				f.traceReturn(a, who, stacks)
			}
		}
	}
	return all
}
