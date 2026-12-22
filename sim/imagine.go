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
	known := len(c.Draw) - f.knownTop
	c.shuffle(c.Draw[:known])
	c.shuffle(c.Bag)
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
	for _, pile := range []*[]Card{&c.Satchel, &c.Bag, &c.Belt, &c.Baggage, &c.Dropped,
		&c.Hand, &c.Draw, &c.Discard, &c.Graveyard} {
		*pile = slices.Clone(*pile)
	}
	return &c
}
