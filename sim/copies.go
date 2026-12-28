package sim

import (
	"errors"
	"slices"
)

// Equipment gets better from copies, and nothing else. Your deck only ever has 1 copy of each piece.
// The rest are spares in your inventory, which no fight can see. With enough of them, you can merge
// them into the piece in your deck to give it a star.

var (
	ErrFewCopies  = errors.New("you need more copies to merge that")
	ErrFinished   = errors.New("that already has the most stars it can have")
	ErrOnlyCopies = errors.New("equipment needs more copies to get a star")
	ErrNoSwap     = errors.New("that isn't how many spares you can swap for it")
	ErrSameSpare  = errors.New("you can't give up copies of the piece you want")
	ErrNoSpares   = errors.New("you don't have those spares")
)

// Loot is the equipment you can find in a dungeon, and how it works. All the numbers are from Lua.
type Loot struct {
	Finds   []CardID
	Choices int // how many pieces you choose between
	Owned   int // the chance that 1 of those is a piece you have, in percent
	Copies  int // how many it takes for each star after the first
	Salvage int // memories for a copy you couldn't use
}

// SparesOf is how many copies of a piece you have in your inventory.
func (p *Person) SparesOf(id CardID) int {
	return countWhere(p.Spares, func(spare CardID) bool { return spare == id })
}

// piece is where the copy of some equipment in your deck is, or -1.
func (p *Person) piece(id CardID) int {
	return slices.IndexFunc(p.Cards, func(c Card) bool { return c.ID == id && c.kind(p.Catalog).Item() })
}

// stow moves every extra copy of a piece out of your deck. It keeps the one you're wearing.
func (p *Person) stow() {
	seen := map[CardID]bool{}
	for _, c := range p.Loadout() {
		seen[c.ID] = true
	}
	p.Cards = slices.DeleteFunc(p.Cards, func(c Card) bool {
		if !c.kind(p.Catalog).Item() || slices.Contains(p.Worn, c.Num) {
			return false
		}
		if seen[c.ID] {
			p.Spares = append(p.Spares, c.ID)
			return true
		}
		seen[c.ID] = true
		return false
	})
}

// drop takes some spares out of your inventory.
func (p *Person) drop(spares []CardID) {
	left := slices.Clone(p.Spares) // whoever's looking ahead could share it
	for _, id := range spares {
		i := slices.Index(left, id)
		left = slices.Delete(left, i, i+1)
	}
	p.Spares = left
}

// merged is how many copies went into a piece with some stars.
func (l Loot) merged(stars int) int { return max(1, l.Copies*(stars-1)) }

// ToMerge is how many spares a piece needs for its next star, or 0 if it has the most it can.
func (l Loot) ToMerge(c Card) int {
	if c.Stars() >= MostStars {
		return 0
	}
	return l.merged(c.Stars()+1) - l.merged(c.Stars())
}

// CopiesOf is how many of a piece you've had, counting the ones you've merged.
func (l Loot) CopiesOf(p *Person, id CardID) int {
	i := p.piece(id)
	if i < 0 {
		return 0
	}
	return l.merged(p.Cards[i].Stars()) + p.SparesOf(id)
}

// enough is whether another copy of a piece would be no use to you.
func (l Loot) enough(p *Person, id CardID) bool { return l.CopiesOf(p, id) >= l.merged(MostStars) }

func (r *Run) canMerge(c Card) error {
	need := r.Delve.plan().Loot.ToMerge(c)
	switch {
	case need == 0:
		return ErrFinished
	case r.SparesOf(c.ID) < need:
		return ErrFewCopies
	}
	return nil
}

// merge turns spares into a star. The piece stays in its slot, if it's in one.
func (r *Run) merge(c gearInput) {
	i := r.ownCard(c.Num)
	card := r.Cards[i]
	r.drop(slices.Repeat([]CardID{card.ID}, r.Delve.plan().Loot.ToMerge(card)))
	r.Cards = slices.Clone(r.Cards) // the last fight's copies share it
	r.Cards[i].Upgrades++
	r.emit(starred(r.Catalog, r.Cards[i]))
}

func starred(cat *Catalog, c Card) Event {
	e := cardEvent(cat, CardStarred, c)
	e.Amount = c.Stars()
	return e
}

// pieces is some different equipment to choose from. At most 1 is a piece you have, unless there
// aren't enough others. "owned" is the chance of that, in percent. It never offers a copy you
// couldn't use.
func (v *delver) pieces(n, owned int) []CardID {
	loot := v.Delve.plan().Loot
	var yours, others []CardID
	for _, id := range loot.Finds {
		switch {
		case loot.enough(v.Person, id):
		case v.piece(id) >= 0:
			yours = append(yours, id)
		default:
			others = append(others, id)
		}
	}
	copies := max(oneIf(v.chance(owned)), n-len(others))
	some := someOf(v, yours, nil, copies)
	some = append(some, someOf(v, others, nil, n-len(some))...)
	shuffled(v.luck(), some)
	return some
}

// findItems leaves each choice until you get to it, because what you took from the last one matters.
func (v *delver) findItems(n int) {
	for range n {
		v.Delve.Found = append(v.Delve.Found, Found{Items: true, Picks: 1})
		v.emit(Event{Kind: ItemFound})
	}
}

// dealItems chooses what's in the next reward, if it's equipment. If there's nothing left that you
// could use, you get memories instead.
func (v *delver) dealItems() {
	d := v.Delve
	for len(d.Found) > 0 && d.Found[0].undealt() {
		loot := d.plan().Loot
		if d.Found[0].Cards = v.pieces(loot.Choices, loot.Owned); len(d.Found[0].Cards) > 0 {
			return
		}
		d.Found = d.Found[1:]
		v.recallSome(loot.Salvage)
	}
}

// keepPiece adds a new piece to your deck. Any other copy goes in your inventory, or turns into
// memories if you couldn't use it.
func (v *delver) keepPiece(id CardID) {
	loot := v.Delve.plan().Loot
	switch {
	case v.piece(id) < 0:
		v.keepCard(id)
	case loot.enough(v.Person, id):
		v.recallSome(loot.Salvage)
	default:
		v.Spares = append(slices.Clone(v.Spares), id)
		v.emit(Event{Kind: SpareKept, Name: id.kind(v.Catalog).Name})
	}
}

// canSwap is whether you could give up these spares for something on sale.
func (d *Delve) canSwap(p *Person, c purchase) error {
	ware, o := d.Visit.Wares[c.Index], d.Visit.Kind(d.Catalog, c.Index)
	if o.Swap == 0 || len(c.Give) != o.Swap {
		return ErrNoSwap
	}
	if slices.Contains(c.Give, ware.Card) {
		return ErrSameSpare
	}
	for _, id := range c.Give {
		if countWhere(c.Give, func(other CardID) bool { return other == id }) > p.SparesOf(id) {
			return ErrNoSpares
		}
	}
	return nil
}

// waysToSwap is every different lot of spares you could give for something on sale.
func (p *Person) waysToSwap(offer int, o Offer) []Command {
	if o.Swap == 0 {
		return nil
	}
	sets := chooseMore(nil, slices.Sorted(slices.Values(p.Spares)), o.Swap)
	return project(sets, func(give []CardID) Command { return Command{Kind: TakeOffer, Index: offer, Give: give} })
}

// checkSpares makes sure that a save has 1 copy of each piece, and no spares of a piece it doesn't have.
func (p *Person) checkSpares() error {
	if err := needs(p.Catalog, "a card", p.Spares); err != nil {
		return err
	}
	if slices.ContainsFunc(p.Cards, p.doubled) {
		return errors.New("this save has 2 copies of the same equipment in your deck")
	}
	orphan := slices.ContainsFunc(p.Spares, func(id CardID) bool { return p.piece(id) < 0 })
	return invalidIf(orphan, "this save has a spare of something you don't have")
}

func (p *Person) doubled(c Card) bool {
	return c.kind(p.Catalog).Item() && countWhere(p.Cards, func(other Card) bool { return other.ID == c.ID }) > 1
}
