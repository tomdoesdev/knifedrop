package sim

// addDungeonCards is everything of the dungeon's own on this level.
func (d *Delve) addDungeonCards() {
	for _, id := range d.plan().Levels[d.Level-1].Deck {
		d.Deck = append(d.Deck, d.newCard(id, 1))
	}
}

// refill is the same again, apart from any that are still waiting to turn up.
func (d *Delve) refill() {
	for _, id := range d.plan().Levels[d.Level-1].Deck {
		if id.kind(d.Catalog).Appears(d.Seen) {
			d.Deck = append(d.Deck, d.newCard(id, 1))
		}
	}
}
