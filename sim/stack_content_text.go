package sim

import "slices"

// Grid prizes can reach higher danger. The optional tiers let a stack show
// its exact, fixed payout without calling an effectful Lua reward hook.
type prizeTier struct {
	text string
	own  ownSigns
}

func readPrizeTiers(d *definition) []prizeTier {
	var tiers []prizeTier
	for _, t := range d.records("tiers", "tier") {
		t.need("text", "signs")
		tiers = append(tiers, prizeTier{t.text("text"), t.signsIn("signs")})
		t.finish()
	}
	d.reject(len(tiers) != 0 && len(tiers) != TopLevel, "tiers needs one entry per danger level")
	return tiers
}

// stackReach lets an ordinary event reuse its rules unless they refer to
// grid-specific state such as health lost since setting out.
func (k DelveCardKind) stackReach() []rowDeed {
	if k.onStack != nil {
		return k.onStack
	}
	return k.onReach
}

// Browsing an offer is free. The purchase or action owns the noise instead.
func (k StopKind) stackArrival() []rowDeed {
	return slices.DeleteFunc(slices.Clone(k.onArrive), func(a rowDeed) bool { return a.name == "threat" })
}

func (c *DelveCard) stackStop(cat *Catalog) StopKind {
	k := StopID(c.ID).kind(cat)
	k.onArrive = k.stackArrival()
	return k
}

// StackText describes the revealed team and the original slot's rewards.
// Neither requires simulating a fight or peeking at a hidden card.
func (c *DelveCard) StackText(cat *Catalog) string {
	k := c.kind(cat)
	switch k.Kind {
	case Stopping:
		return c.stackStop(cat).Text(cat, c.Level)
	case Prize:
		return c.StackPrize(cat, 1)
	}
	var s sentences
	s.monsters(cat, c)
	s.tell(cat, k.stackReach(), c.Level, cat.happening)
	s.tell(cat, c.stackPast(cat), c.Level, cat.happening)
	if k.Becomes != "" {
		s.say(true, "earn %s", article(k.Becomes.kind(cat).Name))
	}
	return s.text()
}

func (c *DelveCard) stackPast(cat *Catalog) []rowDeed {
	if c.Was != "" {
		return c.Was.kind(cat).onPast
	}
	return c.kind(cat).onPast
}

// StackSigns uses the same effective deeds as StackText.
func (c *DelveCard) StackSigns(cat *Catalog) []Signs {
	k := c.kind(cat)
	switch k.Kind {
	case Stopping:
		return c.stackStop(cat).Signs(cat, c.Level)
	case Prize:
		return c.StackPrizeSigns(cat, 1)
	}
	lines := k.own.at(0)
	if k.fights() {
		lines = append(lines, Signs{{Means: SignDanger, N: c.Level}})
		lines = append(lines, oneLine(showsOf(cat, k.gained(c.Level), c.Level))...)
	}
	lines = append(lines, showsOf(cat, k.stackReach(), c.Level)...)
	lines = append(lines, showsOf(cat, c.stackPast(cat), c.Level)...)
	if k.Becomes != "" {
		lines = append(lines, k.Becomes.kind(cat).holds(c.Level)...)
	}
	return lines
}

func (k DelveCardKind) prizeAt(danger int) prizeTier {
	if len(k.tiers) == 0 {
		return prizeTier{k.Says, k.own}
	}
	return k.tiers[min(TopLevel, max(1, danger))-1]
}

// StackPrize uses the danger recorded when the prize became known.
func (c *DelveCard) StackPrize(cat *Catalog, danger int) string {
	return capital(c.kind(cat).prizeAt(danger).text)
}

func (c *DelveCard) StackPrizeSigns(cat *Catalog, danger int) []Signs {
	return c.kind(cat).prizeAt(danger).own.at(0)
}
