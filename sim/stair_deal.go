package sim

import (
	"errors"
	"slices"
)

// Validate dimensions before arithmetic on a user-supplied recording.
func (b Board) Validate() error {
	return invalidIf(b.Wide < 1 || b.Floors < 1 || b.Wide > 64 || b.Floors > 64, "board columns and rows must each be 1 to 64")
}

// CheckDeal makes sure that every card can be reached and leads on, and that no path
// goes to an empty square.
func (b Board) CheckDeal(cat *Catalog, row []*DelveCard, links [][]int) error {
	if err := b.Validate(); err != nil {
		return err
	}
	if len(row) != b.Places() || len(links) != b.Places()-b.Wide {
		return errors.New("wrong number of stair cards or forks")
	}
	if !cat.ValidStairCards(dealt(row)) {
		return errors.New("invalid stair card")
	}
	if len(dealt(row[:b.Wide])) == 0 {
		return errors.New("nowhere to start on the stair")
	}
	return b.checkForks(row, links)
}

// checkForks makes sure that paths go from every card to other cards, and to all of them.
func (b Board) checkForks(row []*DelveCard, links [][]int) error {
	filled, reached := make([]bool, len(row)), make([]bool, len(row))
	for i, c := range row {
		filled[i] = c != nil
	}
	copy(reached, filled[:b.Wide])
	for i, link := range links {
		if filled[i] != (len(link) > 0) || !b.validFork(link) {
			return errors.New("invalid or empty stair fork")
		}
		for _, j := range link {
			reached[b.Wide*(b.floorOf(i)+1)+j] = true
		}
	}
	return invalidIf(!slices.Equal(filled, reached), "unreachable or empty stair slot")
}

func (b Board) validFork(link []int) bool {
	seen := make([]bool, b.Wide)
	for _, j := range link {
		if j < 0 || j >= b.Wide || seen[j] {
			return false
		}
		seen[j] = true
	}
	return true
}

// dealt leaves out the empty squares.
func dealt(row []*DelveCard) []*DelveCard {
	return collect(row, func(c *DelveCard) (*DelveCard, bool) { return c, c != nil })
}

// ValidStairDeck also applies to scripted draws and saved decks, which
// bypass the Lua level checks.
func (cat *Catalog) ValidStairDeck(deck []*DelveCard) bool {
	return !slices.ContainsFunc(deck, func(c *DelveCard) bool { return c == nil || c.Fixed || !c.kind(cat).dealable() })
}

// ValidStairHand also leaves out anything that has to stay on the board.
func (cat *Catalog) ValidStairHand(cards []*DelveCard) bool {
	return cat.ValidStairCards(cards) && !slices.ContainsFunc(cards, func(c *DelveCard) bool { return c.kind(cat).anchored() })
}

// ValidStairCards checks loose cards in exact hands and rows.
func (cat *Catalog) ValidStairCards(cards []*DelveCard) bool {
	return !slices.ContainsFunc(cards, func(c *DelveCard) bool { return !stairCard(cat, c) })
}

func stairCard(cat *Catalog, c *DelveCard) bool {
	if c == nil {
		return false
	}
	k := c.kind(cat)
	return (!c.Fixed || k.anchored()) && (k.Kind == Treasure || k.dealable())
}

// Loot can appear in a scripted preview. Random draws exclude it, along
// with Keepers and the effects of surviving summons.
func (k DelveCardKind) dealable() bool {
	return k.Kind == Monsters || k.Kind == Prize || k.Kind == Stopping || k.Kind == Happening && k.StandsFor == ""
}

func (v *delver) enterStair(s DelveStart) {
	d := v.Delve
	if s.Shape == (Board{}) {
		s.Shape = DefaultBoard
	}
	d.Stair = &Stair{Shape: s.Shape}
	for _, link := range s.Links {
		d.Stair.Links = append(d.Stair.Links, slices.Clone(link))
	}
	if !s.Exact {
		v.descend()
		return
	}
	d.Grids = append([]Grid{}, s.Grids...)
	if len(d.Grids) == 0 {
		d.Grids = []Grid{{}} // and then the way down
	}
	d.Level = max(1, s.Level)
	v.startStair()
	for _, c := range s.Row {
		d.Row = append(d.Row, v.stairCopy(c))
	}
	for _, c := range s.Hand {
		d.Hand = append(d.Hand, v.stairCopy(c))
	}
	d.Deck = nil
	for _, id := range s.Deck {
		d.Deck = append(d.Deck, d.newCard(id.ID, id.Level))
	}
}

func (v *delver) stairCopy(c *DelveCard) *DelveCard {
	if c == nil {
		return nil
	}
	t := v.Delve.newCard(c.ID, c.Level)
	t.Band = slices.Clone(c.Band)
	if len(t.Band) == 0 {
		v.stairTeam(t)
	}
	return t
}

// Freeze visible teams for the whole deal. More alert changes the roles in
// the next deal rather than silently enlarging an already previewed fight.
func (v *delver) stairTeam(c *DelveCard) {
	k := c.kind(v.Catalog)
	c.Fixed = c.Fixed || k.anchored()
	if k.Kind == Stopping {
		c.Level = min(TopLevel, v.Delve.Level) // there's more there as you go down
	}
	if k.Kind != Monsters {
		return
	}
	if k.elite() {
		c.Level = max(c.Level, guardLevel(v.Delve.Level))
	}
	// Retained monsters only pay for levels gained outside alert upgrades.
	if more := leastLevel(v.Delve.Alert) - c.Level; more > 0 {
		c.Level += more
		c.Free += more
	}
	if !k.Hidden {
		c.Band = slices.Clone(k.Teams[min(v.Delve.Alert/2, len(k.Teams)-1)])
	}
}

func (v *delver) startStair() {
	d := v.Delve
	d.Round++
	d.SetOut = v.Health
	d.At, d.Phase, d.Alert, d.Row = -1, Placing, d.Seen, nil
	v.emit(Event{Kind: RoundBegan, Amount: d.Round})
	d.Stair.Ends = project(d.Grid().Ends, v.anchor)
	for _, c := range d.Hand {
		v.stairTeam(c)
	}
}

func (v *delver) dealStair() {
	d := v.Delve
	v.startStair()
	for len(d.Hand) < StairHand {
		monster := len(d.Hand) > 0 && d.Hand[0].kind(v.Catalog).Kind != Monsters
		c := v.drawSlot(func(k DelveCardKind) bool { return !k.anchored() && (k.Kind == Monsters) == monster })
		d.Hand = append(d.Hand, c)
	}
	p := d.plan().Levels[d.Level-1].Grids
	places, links := d.Stair.Shape.paths(p.Starts, p.Paths, v.luck())
	d.Stair.Links = links
	d.Row = make([]*DelveCard, d.Stair.Shape.Places())
	for _, i := range places {
		d.Row[i] = v.dealSlot(d.Stair.Shape.floorOf(i) + 1)
	}
}

// dealSlot draws a card that can be on this row, from 1. Loading a dungeon checks that there's always one.
func (v *delver) dealSlot(row int) *DelveCard {
	c := v.drawSlot(func(k DelveCardKind) bool { return k.fits(row) })
	if c == nil {
		panic("dungeon deck cannot fill the stair")
	}
	return c
}

// fits is whether it can be dealt on a row, from 1. The first row is only ordinary fights.
func (k DelveCardKind) fits(row int) bool {
	return row >= k.FromRow && (row > 1 || k.Kind == Monsters && !k.elite())
}

// drawSlot searches the remaining deck before refilling. Ineligible cards
// stay available for later threat tiers. Never reroll until a match appears.
func (v *delver) drawSlot(want func(DelveCardKind) bool) *DelveCard {
	d := v.Delve
	eligible := func(c *DelveCard) bool { return c.kind(v.Catalog).Appears(d.Seen) && want(c.kind(v.Catalog)) }
	i := slices.IndexFunc(d.Deck, eligible)
	if i < 0 {
		d.refill()
		shuffled(v.luck(), d.Deck)
		v.emit(Event{Kind: DeckRefilled})
		i = slices.IndexFunc(d.Deck, eligible)
	}
	if i < 0 {
		return nil
	}
	c := d.Deck[i]
	d.Deck = slices.Delete(d.Deck, i, i+1)
	v.stairTeam(c)
	return c
}
