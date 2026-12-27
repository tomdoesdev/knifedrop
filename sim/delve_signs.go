package sim

import "slices"

// This is how the board says itself in signs. delve_text.go does the same in words.

// Signs summarizes the card at its current level.
func (c *DelveCard) Signs() []Signs {
	k := c.Kind()
	lines := k.own.at(0)
	if k.fights() {
		lines = append(lines, Signs{{Means: SignDanger, N: c.Level}})
		lines = append(lines, oneLine(showsOf(k.gained(c.Level), c.Level))...)
	}
	lines = append(lines, showsOf(k.onReach, c.Level)...)
	lines = append(lines, showsOf(k.onPast, c.Level)...)
	lines = append(lines, k.holds(c.Level)...)
	lines = append(lines, showsOf(k.onNextFight, c.Level)...)
	if k.Becomes != "" {
		lines = append(lines, means(SignDying, SignThen, SignItems))
	}
	return lines
}

// showsOf is a line for each thing that happens at a level.
func showsOf(all []rowDeed, level int) []Signs {
	var lines []Signs
	for _, r := range all {
		if n := r.n.At(level); n > 0 && r.show != nil {
			lines = append(lines, r.show(n))
		}
	}
	return lines
}

// oneLine is nothing if there was nothing to join.
func oneLine(lines []Signs) []Signs {
	if len(lines) == 0 {
		return nil
	}
	return []Signs{slices.Concat(lines...)}
}

// holds is what's lying there to find.
func (k DelveCardKind) holds(level int) []Signs {
	var lines []Signs
	for _, s := range []Sign{{Means: SignItems, N: k.Items.At(level)}, {Means: SignCollar, N: k.Collars.At(level)}} {
		if s.N > 0 {
			lines = append(lines, Signs{s})
		}
	}
	return lines
}

// Signs is what a stop on the map has for you, on a level of the dungeon.
func (k StopKind) Signs(level int) []Signs {
	lines := slices.Concat(k.own.at(0), showsOf(k.onArrive, level), showsOf(k.onOpen, level))
	for _, o := range k.Offers {
		lines = append(lines, o.Signs(level)...)
	}
	return lines
}
