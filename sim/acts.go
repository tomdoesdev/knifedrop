package sim

import "slices"

// Act is one thing a card does, for working out what the card's worth. Nearly all of them are a
// deed. A script can't be looked into, and nor can a bonus that the rules know about, so those
// only have 1 sign that says what they do.
type Act struct {
	When string // what has to happen first, as a sign, or nothing
	Deed Deed   // or nothing, if there's only a sign
	N    int    // how much of it there is, or 0 if that isn't known until it happens
	Says Signs  // how to say it, or nothing if it has no signs
}

// acts is everything in a list of deeds, for whenever they happen.
func (s signing) acts(when string, all []Deed) []Act {
	return project(all, func(d Deed) Act {
		a := Act{When: when, Deed: d, N: s.amount(d.Amount)}
		if lines := d.signs(s); len(lines) > 0 {
			a.Says = lines[0]
		}
		return a
	})
}

// actsIn is for lines of signs that don't come from a deed. Whatever's before a "then" says when the rest
// happens.
func actsIn(lines []Signs) []Act {
	var all []Act
	for _, line := range lines {
		when := ""
		if at := slices.IndexFunc(line, func(s Sign) bool { return s.Means == SignThen }); at > 0 {
			when, line = line[0].Means, line[at+1:]
		}
		for _, sign := range line {
			all = append(all, Act{When: when, N: sign.N, Says: Signs{sign}})
		}
	}
	return all
}

// acts is everything an effect does for whoever has it.
func (p part) acts(c *content, stacks int, on holder) []Act {
	if !p.only.counts(on) {
		return nil
	}
	s := signing{c, p.strength * stacks}
	all := actsIn(p.steady(s, on))
	if p.explained() {
		return all
	}
	for _, k := range moments {
		if when, ok := momentSigns[k.when]; ok && len(when) > 0 {
			all = append(all, s.acts(when[0].Means, p.does[k.when])...)
		}
	}
	return all
}

func (a Aura) acts(c *content, stacks int, on holder) []Act {
	var all []Act
	for _, p := range a.parts {
		all = append(all, p.acts(c, min(stacks, a.MaxStacks), on)...)
	}
	return all
}
