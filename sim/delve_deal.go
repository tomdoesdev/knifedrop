package sim

// The deck only has things that take a place in the row, so everything you draw is
// something to face or to make use of. You never draw a tool. You find them, and carry
// them until you use them.

const (
	DelveHand = 7 // the most cards you're dealt up to, or can carry away from a row
	mostDrawn = 5 // of them that aren't tools
	mostTools = 4 // so there's always room to draw a few things to face
)

func (d *Delve) handTools() int {
	return countWhere(d.Hand, func(c *DelveCard) bool { return c.Kind().Kind == Tool })
}

func (v *delver) drawHand() {
	d := v.Delve
	n := min(mostDrawn-(len(d.Hand)-d.handTools()), DelveHand-len(d.Hand))
	for range max(0, n) {
		d.Hand = append(d.Hand, v.drawNext())
	}
}

// canCarry is whether you have room for another tool in your hand.
func (d *Delve) canCarry() bool { return len(d.Hand) < DelveHand && d.handTools() < mostTools }

// drawNext takes the next card from the deck. The map decides how long a level is, so
// if the deck runs out before the end of it, the dungeon has more. You don't.
func (v *delver) drawNext() *DelveCard {
	d := v.Delve
	if len(d.Deck) == 0 {
		d.addDungeonCards()
		shuffled(v.luck(), d.Deck)
		v.emit(Event{Kind: DeckRefilled})
	}
	last := len(d.Deck) - 1
	c := d.Deck[last]
	d.Deck = d.Deck[:last]
	return c
}

// addDungeonCards is everything of the dungeon's own on this level.
func (d *Delve) addDungeonCards() {
	for _, id := range d.Plan().Levels[d.Level-1].Deck {
		d.Deck = append(d.Deck, d.newCard(id, 1))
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
