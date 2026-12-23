package sim

import (
	"maps"
	"math/rand/v2"
	"slices"
)

// Copy is an exact copy, except for what future shuffles will do.
func (f *Fight) Copy(seed uint64) *Fight {
	c, you := *f, *f.Person // your gear is shared, because nothing changes it during a fight
	c.Person = &you
	c.rng = rand.New(rand.NewPCG(seed, 0))
	c.events = nil
	c.Applied = maps.Clone(f.Applied)
	c.Enemies, c.grants = slices.Clone(f.Enemies), slices.Clone(f.grants)
	for _, pile := range []*[]Card{&c.Belt, &c.Hand, &c.Draw, &c.Discard, &c.Graveyard} {
		*pile = slices.Clone(*pile)
	}
	return &c
}

// Forecast is how much health each enemy would lose to a card or item, before
// anyone else acts. It's worked out by really doing it, to a copy.
func (f *Fight) Forecast(card Card, target Rank) map[Rank]int {
	g := f.Copy(0) // enemies' health never depends on what you'd draw
	g.carryOut(card, target)
	lost := map[Rank]int{}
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

// WouldBreak says if a card or item would break what the enemy there is doing.
func (f *Fight) WouldBreak(card Card, target Rank) bool {
	i := f.enemyAt(target)
	if i < 0 || f.Enemies[i].ToBreak() == 0 {
		return false
	}
	g := f.Copy(0)
	g.carryOut(card, target)
	now := g.enemyNumbered(f.Enemies[i].num)
	return now >= 0 && g.Enemies[now].reeling
}

// IfYouStop is how much health you'd lose if you ended your turn now, up to when
// you could act again, and whether that would kill you. It gives nothing away,
// because enemies have already chosen, and your health doesn't depend on what you'd
// draw.
func (f *Fight) IfYouStop() (lost int, dies bool) {
	if f.Outcome != Ongoing {
		return 0, false
	}
	g := f.Copy(0)
	g.endTurn()
	return max(0, f.Health-g.Health), g.Outcome == Lost
}
