package sim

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
