package sim

import "slices"

// The deck only has things that take a place in the board, so everything you draw is
// something to face or to make use of. You never draw a tool. You find them, and carry
// them until you use them.

const (
	DelveHand = 7 // the most cards you're dealt up to, or can carry away from a board
	mostDrawn = 5 // of them that aren't tools
	mostItems = 2 // tools, and what you packed to use in the board, so the rest is there to face
)

func (d *Delve) handTools() int {
	return countWhere(d.Hand, func(c *DelveCard) bool { return c.Kind().Kind == Tool })
}

// useful is whether a card is an item: a tool, or something like a Camping Kit, which takes
// up a place.
func (k DelveCardKind) useful() bool { return k.Kind == Tool || k.Kind == Supply }

// roomForItem is whether you could hold another. Taking cards back can leave you with more
// than this, and you keep them.
func (d *Delve) roomForItem() bool {
	return countWhere(d.Hand, func(c *DelveCard) bool { return c.Kind().useful() }) < mostItems
}

func (v *delver) drawHand() {
	d := v.Delve
	n := min(mostDrawn-(len(d.Hand)-d.handTools()), DelveHand-len(d.Hand))
	for range max(0, n) {
		d.Hand = append(d.Hand, v.drawNext())
	}
}

// canCarry is whether you have room for another tool in your hand.
func (d *Delve) canCarry() bool { return len(d.Hand) < DelveHand && d.roomForItem() }

// drawNext takes the next card from the deck. The map decides how long a level is, so
// if the deck runs out before the end of it, the dungeon has more. You don't.
//
// If you've no room for an item, it stays where it is, and you get the one after it. So does
// a monster that wouldn't turn up yet.
func (v *delver) drawNext() *DelveCard {
	d := v.Delve
	if d.nextCard() < 0 {
		d.refill()
		shuffled(v.luck(), d.Deck)
		v.emit(Event{Kind: DeckRefilled})
	}
	i := max(0, d.nextCard())
	c := d.Deck[i]
	d.Deck = slices.Delete(d.Deck, i, i+1)
	v.rouse(c)
	return c
}

// nextCard is the nearest to the top of the deck that you could draw, or -1. The top is
// the end.
func (d *Delve) nextCard() int {
	room := d.roomForItem()
	for i, c := range slices.Backward(d.Deck) {
		k := c.Kind()
		if (room || !k.useful()) && k.Appears(d.Seen) {
			return i
		}
	}
	return -1
}

// addDungeonCards is everything of the dungeon's own on this level.
func (d *Delve) addDungeonCards() {
	for _, id := range d.Plan().Levels[d.Level-1].Deck {
		d.Deck = append(d.Deck, d.newCard(id, 1))
	}
}

// refill is the same again, apart from any that are still waiting to turn up.
func (d *Delve) refill() {
	for _, id := range d.Plan().Levels[d.Level-1].Deck {
		if id.Kind().Appears(d.Seen) {
			d.Deck = append(d.Deck, d.newCard(id, 1))
		}
	}
}

// unpack takes this level's share of what you brought.
func (d *Delve) unpack() {
	n := len(d.Packed) / (len(d.Plan().Levels) - d.Level + 1) // with this one
	d.Deck = append(d.Deck, d.Packed[:n]...)
	d.Packed = d.Packed[n:]
}

// findItems puts some tools in your hand, and leaves behind any you've no room for.
func (v *delver) findItems(n int) {
	for i := range n {
		if !v.Delve.canCarry() {
			v.emit(Event{Kind: ItemsLeft, Amount: n - i})
			return
		}
		v.pickUp(v.Delve.newCard(pickOne(v.luck(), v.Delve.Plan().Finds), 1))
	}
}

func (v *delver) pickUp(c *DelveCard) {
	v.Delve.Hand = append(v.Delve.Hand, c)
	v.emit(Event{Kind: ItemFound, Name: c.Kind().Name})
}
