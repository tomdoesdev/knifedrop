package sim

import (
	"maps"
	"math/rand/v2"
	"slices"
)

// Imagine copies a fight for planning ahead. Everything you couldn't know is
// dealt again, so what you learn from trying a move is only ever a guess.
func (f *Fight) Imagine(seed uint64) *Fight {
	c := f.Copy(seed)
	c.shuffle(c.Draw)
	// You can see what you're choosing from, and you've seen what you turned down.
	c.shuffle(c.Bag[c.OnShow:max(c.OnShow, len(c.Bag)-c.Passed)])
	return c
}

// Copy is an exact copy, except for what future shuffles will do.
func (f *Fight) Copy(seed uint64) *Fight {
	c, you := *f, *f.Person // your gear is shared, because nothing changes it during a fight
	c.Person = &you
	c.rng = rand.New(rand.NewPCG(seed, 0))
	c.events = nil
	c.Applied = maps.Clone(f.Applied)
	c.Enemies, c.grants = slices.Clone(f.Enemies), slices.Clone(f.grants)
	for _, pile := range []*[]Card{&c.Bag, &c.Belt, &c.Baggage, &c.Dropped,
		&c.Hand, &c.Aside, &c.Draw, &c.Discard, &c.Graveyard} {
		*pile = slices.Clone(*pile)
	}
	return &c
}

// Forecast is how much health each enemy would lose to a card or item, before
// anyone else acts. It's worked out by really doing it, to a copy.
func (f *Fight) Forecast(card Card, target Square) map[Square]int {
	g := f.Copy(0) // enemies' health never depends on what you'd draw
	g.carryOut(card, target)
	lost := map[Square]int{}
	for _, e := range f.Enemies {
		now := 0
		if i := g.enemyNumbered(e.num); i >= 0 {
			now = g.Enemies[i].Health
		}
		if now < e.Health {
			lost[e.At] = e.Health - now
		}
	}
	return lost
}
