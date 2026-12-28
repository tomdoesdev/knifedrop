package player

import (
	"cmp"
	"slices"

	"knifedrop/sim"
)

// Catalogue is everything there is, whatever you've found. It's for the test menu.
type Catalogue struct {
	Cards       []DeckCard
	Gear        []DeckCard
	Fragments   []Fragment
	Auras       []Aura
	Adventurers []Adventurer
	Classes     []Class
}

// Everything is the whole game, with each card at some number of stars, or the most it can have.
func Everything(stars int) Catalogue {
	var all Catalogue
	for _, id := range sim.EveryCard() {
		if card := cardWith(id, stars); card.Item {
			all.Gear = append(all.Gear, card)
		} else {
			all.Cards = append(all.Cards, card)
		}
	}
	slices.SortStableFunc(all.Cards, func(a, b DeckCard) int {
		return cmp.Or(cmp.Compare(a.From, b.From), cmp.Compare(a.Cost, b.Cost), cmp.Compare(a.Name, b.Name))
	})
	all.Fragments = list(sim.EveryFragment(), func(f sim.Fragment) Fragment { return fragmentOf(f.ID) })
	all.Auras = aurasOf(list(sim.EveryAura(), func(id sim.AuraID) sim.AuraOn { return sim.AuraOn{Aura: id.Kind(), Stacks: 1} }))
	slices.SortStableFunc(all.Auras, func(a, b Aura) int { return cmp.Compare(a.Name, b.Name) })
	all.Adventurers = list(sim.Adventurers(), viewAdventurer)
	all.Classes = Classes()
	return all
}

func cardWith(id sim.CardID, stars int) DeckCard {
	stars = max(1, min(stars, id.Kind().MostStars()))
	from := (&sim.Person{}).Source(sim.Card{ID: id, Found: true})
	return viewDeck(sim.DeckEntry{Card: id, Growth: sim.Growth{Upgrades: stars - 1}, From: from, Count: 1})
}
