package sim

import (
	"cmp"
	"slices"
)

// DeckEntry is every copy of one card in your deck that came from the same place.
type DeckEntry struct {
	Card    CardID
	From    string // the gear or aura that put it there, or nothing if this fight did
	Count   int
	Cleared int // how many of those you've dealt with, until the next fight
}

// Deck is what your deck is made of, sorted so that it gives nothing away about
// the order. During a fight, that includes anything the fight has added.
func (r *Run) Deck() []DeckEntry {
	var gear, others, cleared []Card
	for _, g := range r.Worn {
		gear = append(gear, g.Cards...)
	}
	if f := r.Fight; f.Outcome == Won { // it's given everything back
		others = append(others, r.Added...)
		for _, id := range r.auraCards() {
			others = append(others, Card{ID: id})
		}
	} else {
		cleared = slices.DeleteFunc(slices.Clone(f.Graveyard), func(c Card) bool { return c.Kind().Item() })
		for _, card := range slices.Concat(f.Hand, f.Aside, f.Draw, f.Discard, cleared) {
			if !slices.Contains(gear, card) {
				others = append(others, card)
			}
		}
	}
	slices.SortFunc(others, func(a, b Card) int { return cmp.Compare(a.ID, b.ID) })

	var deck []DeckEntry
	add := func(card Card, from string) {
		i := slices.IndexFunc(deck, func(e DeckEntry) bool { return e.Card == card.ID && e.From == from })
		if i < 0 {
			i = len(deck)
			deck = append(deck, DeckEntry{Card: card.ID, From: from})
		}
		deck[i].Count++
		if slices.Contains(cleared, card) {
			deck[i].Cleared++
		}
	}
	for _, g := range r.Worn {
		kind, _ := FindGear(g.ID)
		for _, card := range g.Cards {
			add(card, kind.Name)
		}
	}
	auras := r.Auras()
	for _, card := range others {
		from := ""
		if card.Kind().Lasts {
			from = "How you're feeling"
		} else if i := slices.IndexFunc(auras, func(a AuraOn) bool { return a.card == card.ID }); i >= 0 {
			from = auras[i].Name
		}
		add(card, from)
	}
	return deck
}

// auraCards are the ones your auras put in your deck as a fight starts.
func (p *Person) auraCards() []CardID {
	var added []CardID
	for _, a := range p.outsideAuras() {
		if a.card != "" {
			added = append(added, slices.Repeat([]CardID{a.card}, a.Stacks)...)
		}
	}
	return added
}

// Together counts each kind of card in a pile, sorted so it gives nothing away
// about the order.
func Together(pile []Card) []DeckEntry {
	var kinds []DeckEntry
	for _, card := range pile {
		if i := slices.IndexFunc(kinds, func(e DeckEntry) bool { return e.Card == card.ID }); i >= 0 {
			kinds[i].Count++
		} else {
			kinds = append(kinds, DeckEntry{Card: card.ID, Count: 1})
		}
	}
	slices.SortFunc(kinds, func(a, b DeckEntry) int { return cmp.Compare(a.Card, b.Card) })
	return kinds
}
