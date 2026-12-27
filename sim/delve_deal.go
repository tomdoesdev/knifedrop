package sim

import "slices"

// Gear goes straight into the combat deck, so every board draw is a place.
const DelveHand = 5

func (v *delver) drawHand() {
	d := v.Delve
	for len(d.Hand) < DelveHand {
		d.Hand = append(d.Hand, v.drawNext())
	}
}

// drawNext takes the next card from the deck. The map decides how long a level is, so
// if the deck runs out before the end of it, the dungeon has more.
//
// A monster that wouldn't turn up yet stays where it is, and you get the one after it.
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
	for i, c := range slices.Backward(d.Deck) {
		if c.Kind().Appears(d.Seen) {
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

// findItems rolls once per reward. Each offer can be skipped independently.
func (v *delver) findItems(n int) {
	d := v.Delve
	for range n {
		id := pickOne(v.luck(), d.Plan().Finds)
		d.Found = append(d.Found, Found{Cards: []CardID{id}, Picks: 1})
		v.emit(Event{Kind: ItemFound, Name: id.Kind().Name})
	}
}
