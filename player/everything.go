package player

import (
	"cmp"
	"slices"

	"knifedrop/sim"
)

// Catalogue is everything there is, whatever you've found. It's for the test menu.
type Catalogue struct {
	Cards        []DeckCard
	Gear         []DeckCard
	Fragments    []Fragment
	Auras        []Aura
	Adventurers  []Adventurer
	Classes      []Class
	Dice         []sim.DieNet
	Enchantments []sim.DieMark
	Places       []RowCard // that you could be taken straight to
}

// Everything is the whole game, with each card at some number of stars, or the most it can have.
func Everything(cat *sim.Catalog, stars int) Catalogue {
	d := display{cat}
	var all Catalogue
	for _, id := range cat.EveryCard() {
		if card := d.cardWith(id, stars); card.Item {
			all.Gear = append(all.Gear, card)
		} else {
			all.Cards = append(all.Cards, card)
		}
	}
	slices.SortStableFunc(all.Cards, func(a, b DeckCard) int {
		return cmp.Or(cmp.Compare(a.From, b.From), cmp.Compare(a.Dice.Size(), b.Dice.Size()), cmp.Compare(a.Name, b.Name))
	})
	all.Fragments = list(cat.EveryFragment(), func(f sim.Fragment) Fragment { return d.fragmentOf(f.ID) })
	all.Auras = aurasOf(list(cat.EveryAura(), func(id sim.AuraID) sim.AuraOn { return sim.AuraOn{Aura: id.Kind(cat), Stacks: 1} }))
	slices.SortStableFunc(all.Auras, func(a, b Aura) int { return cmp.Compare(a.Name, b.Name) })
	all.Dice = cat.EveryDie()
	all.Enchantments = list(cat.Enchantments(false), func(e sim.Enchantment) sim.DieMark { return e.Mark(cat) })
	all.Adventurers = list(cat.Adventurers(), viewAdventurer)
	all.Classes = Classes(cat)
	for _, id := range cat.EveryDelveCard() {
		if id.Kind(cat).CanMeet() {
			all.Places = append(all.Places, d.rowCard(&sim.DelveCard{ID: id, Level: 1}))
		}
	}
	return all
}

// cardWith shows a reward before it belongs to anyone, both in the menu and in a delve.
func (d display) cardWith(id sim.CardID, stars int) DeckCard {
	stars = max(1, min(stars, id.Kind(d.Catalog).MostStars()))
	from := (&sim.Person{Catalog: d.Catalog}).Source(sim.Card{ID: id, Found: true})
	return d.viewDeck(sim.DeckEntry{Card: id, Growth: sim.Growth{Upgrades: stars - 1}, From: from, Count: 1})
}
