package sim

import "slices"

// This is how the board says itself in signs. delve_text.go does the same in words.

// Signs is what a card on the board does at its level. A terrain's challenge is left out,
// because it can only be said in words.
func (c *DelveCard) Signs() []Signs {
	k := c.Kind()
	lines := k.own.at(0)
	if k.fights() {
		lines = append(lines, Signs{{Means: SignDanger, N: c.monsterDanger()}})
		lines = append(lines, oneLine(showsOf(k.gained(c.Level), c.Level))...)
	}
	lines = append(lines, showsOf(k.onReach, c.Level)...)
	lines = append(lines, showsOf(k.onPast, c.Level)...)
	lines = append(lines, k.holds(c.Level)...)
	lines = append(lines, k.fightSigns(c.Level)...)
	for _, near := range k.beside {
		lines = append(lines, after(means(SignNeighbours), showsOf(near.does, c.Level))...)
	}
	lines = append(lines, k.eventSigns(c.Level)...)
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

// after puts the same thing in front of every line.
func after(first Signs, lines []Signs) []Signs {
	var all []Signs
	for _, line := range lines {
		all = append(all, slices.Concat(first, line))
	}
	return all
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

// fightSigns is what it does to a fight, and to which side. Terrain spells out what each
// of its auras does, because the card's the only place you'd learn it.
func (k DelveCardKind) fightSigns(level int) []Signs {
	var lines []Signs
	for _, r := range k.onFight {
		who := means(SignThem)
		if r.yours {
			who = means(SignYou)
		}
		n := r.n.At(level)
		switch {
		case n == 0:
		case k.Kind == Terrain:
			lines = append(lines, after(who, r.aura.Kind().signs(loaded, n, r.on()))...)
		default:
			lines = append(lines, slices.Concat(who, r.show(n)))
		}
	}
	return lines
}

// eventSigns is for something that could go either way, or that looks after a card for you.
func (k DelveCardKind) eventSigns(level int) []Signs {
	var lines []Signs
	if k.Gamble != nil {
		well, badly := slices.Concat(showsOf(k.Gamble.onWell, level)...), slices.Concat(showsOf(k.Gamble.onBadly, level)...)
		lines = append(lines, slices.Concat(well, means(SignOr), badly))
	}
	if k.onGiven != nil {
		lines = append(lines, slices.Concat(means(SignAnyCard, SignThen), slices.Concat(showsOf(k.onGiven, level)...)))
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

// comesSigns is what meeting a floor's ask does, or not meeting it.
func (r Room) comesSigns(floor, level int) Signs {
	if r.onMet != nil {
		return r.onMet[floor].show(r.onMet[floor].n.At(level))
	}
	given := r.onUnmet[floor]
	return slices.Concat(means(SignNo, SignThen, SignThem), given.show(given.n.At(level)))
}
