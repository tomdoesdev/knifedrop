package sim

import "slices"

// This is how the board says itself in signs. dungeon_text.go does the same in words.

// Signs says the same as Text.
func (c *DelveCard) Signs(cat *Catalog) []Signs {
	k := c.kind(cat)
	switch k.Kind {
	case Stopping:
		return StopID(c.ID).kind(cat).Signs(cat, c.Level)
	case Prize:
		return c.PrizeSigns(cat, 1)
	}
	lines := k.own.at(0)
	if k.fights() {
		lines = append(lines, Signs{{Means: SignDanger, N: c.Level}})
		lines = append(lines, oneLine(showsOf(cat, k.gained(c.Level), c.Level))...)
	}
	lines = append(lines, showsOf(cat, k.onReach, c.Level)...)
	lines = append(lines, showsOf(cat, c.promised(cat), c.Level)...)
	lines = append(lines, k.holds(c.Level)...)
	lines = append(lines, showsOf(cat, k.onNextFight, c.Level)...)
	if k.Becomes != "" {
		lines = append(lines, k.Becomes.kind(cat).holds(c.Level)...)
	}
	return lines
}

// showsOf is a line for each thing that happens at a level.
func showsOf(cat *Catalog, all []rowDeed, level int) []Signs {
	var lines []Signs
	for r, n := range cat.shownAtLevel(all, level) {
		lines = append(lines, r.show(cat, n))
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

// Signs is what a stop has for you, on a level of the dungeon.
func (k StopKind) Signs(cat *Catalog, level int) []Signs {
	lines := slices.Concat(k.own.at(0), showsOf(cat, k.onArrive, level))
	for _, o := range k.Offers {
		lines = append(lines, o.Signs(cat, level)...)
	}
	return lines
}
