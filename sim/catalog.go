package sim

import "slices"

// Client and builder lookups own every mutable field they can reach.
// Resolution uses the private kind methods to borrow frozen definitions
// without copying a card's text, signs and equipment on every hit.
func (id CardID) Kind(cat *Catalog) CardKind           { return id.kind(cat).copy() }
func (c Card) Kind(cat *Catalog) CardKind              { return c.kind(cat).copy() }
func (p Placed) Kind(cat *Catalog) CardKind            { return p.kind(cat).copy() }
func (f *Fight) Kind(card Card) CardKind               { return f.kind(card).copy() }
func (id AdventurerID) Kind(cat *Catalog) Adventurer   { return id.kind(cat).copy() }
func (id FragmentID) Kind(cat *Catalog) Fragment       { return id.kind(cat).copy() }
func (id DelveCardID) Kind(cat *Catalog) DelveCardKind { return id.kind(cat).copy() }
func (c *DelveCard) Kind(cat *Catalog) DelveCardKind   { return c.kind(cat).copy() }
func (id StopID) Kind(cat *Catalog) StopKind           { return id.kind(cat).copy() }

// A copy of the outer slice would still let a draft edit an individual
// sign or change a monster in an encounter band.
func copyRows[S ~[]E, E any](rows []S) []S { return project(rows, slices.Clone[S]) }

func (c CardKind) copy() CardKind {
	c.Description, c.Critical = slices.Clone(c.Description), slices.Clone(c.Critical)
	c.Signs, c.Range, c.Keywords = copyRows(c.Signs), slices.Clone(c.Range), slices.Clone(c.Keywords)
	c.OnlyRanks, c.Sockets = slices.Clone(c.OnlyRanks), slices.Clone(c.Sockets)
	c.Acts = slices.Clone(c.Acts)
	// Valuation acts and executable deeds share formulas in the compiled
	// catalog. A public copy must break those links all the way down.
	for i := range c.Acts {
		act := &c.Acts[i]
		act.Says = slices.Clone(act.Says)
		q := &act.Deed.Amount
		q.By = slices.Clone(q.By)
		if q.Formula != nil {
			formula := *q.Formula
			q.Formula = &formula
		}
	}
	if c.Gear != nil {
		gear := *c.Gear
		gear.Active = gear.Active.copy()
		c.Gear = &gear
	}
	return c
}

func (f Fragment) copy() Fragment {
	f.Keywords, f.Fits = slices.Clone(f.Keywords), slices.Clone(f.Fits)
	return f
}

func (c Class) copy() Class {
	c.Deck = slices.Clone(c.Deck)
	return c
}

func (a Adventurer) copy() Adventurer {
	a.Description, a.Signs, a.Active = slices.Clone(a.Description), copyRows(a.Signs), a.Active.copy()
	a.OwnDice = slices.Clone(a.OwnDice)
	return a
}

func (c Chain) copy() Chain {
	c.Cards = slices.Clone(c.Cards)
	return c
}

func (s StopKind) copy() StopKind {
	s.Offers, s.OneOf = slices.Clone(s.Offers), slices.Clone(s.OneOf)
	return s
}

func (c DelveCardKind) copy() DelveCardKind {
	c.Teams, c.Classes, c.KeeperTeam = copyRows(c.Teams), slices.Clone(c.Classes), slices.Clone(c.KeeperTeam)
	c.tiers = slices.Clone(c.tiers)
	return c
}

// Levels are shared between seeds, including who you could meet on them.
func (p DelvePlan) copy() DelvePlan {
	p.Stacks = p.Stacks.clone()
	p.Loot.Finds = slices.Clone(p.Loot.Finds)
	p.Levels, p.Fights = slices.Clone(p.Levels), slices.Clone(p.Fights)
	for i := range p.Levels {
		level := &p.Levels[i]
		level.Deck, level.Meets, level.Grids.LedBy = slices.Clone(level.Deck), slices.Clone(level.Meets), slices.Clone(level.Grids.LedBy)
	}
	p.Early.Meets = slices.Clone(p.Early.Meets)
	return p
}
