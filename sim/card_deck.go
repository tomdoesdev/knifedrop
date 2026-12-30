package sim

import (
	"cmp"
	"slices"
)

// DeckEntry is every copy of one card in your deck that came from the same place.
type DeckEntry struct {
	Card    CardID
	Growth         // what you've done to them, which is the same for each
	From    string // the class or aura that put it there, or nothing if this fight did
	Numbers []int  // searchable copies, always in number order
	Count   int
	Charge  int // from dice, on each of them
	Cleared int // how many of those you've dealt with, until the next fight
}

// Deck is what your deck is made of, sorted so that it gives nothing away about
// the order. During a fight, that includes anything the fight has added.
func (r *Run) Deck() []DeckEntry {
	others, cleared := r.looseCards()
	slices.SortFunc(others, func(a, b Card) int { return cmp.Compare(a.ID, b.ID) })

	var deck []DeckEntry
	add := func(card Card, from string) {
		deck = tally(deck, card, from, slices.ContainsFunc(cleared, func(c Card) bool { return c.Num == card.Num }))
	}
	for _, card := range r.Cards {
		add(card, r.Source(card))
	}
	auras := r.Auras()
	for _, card := range others {
		add(card, whatAdded(r.Catalog, card, auras))
	}
	return deck
}

// Source is what put a card of your own in your deck.
func (p *Person) Source(c Card) string {
	switch class := c.kind(p.Catalog).Class; {
	case c.kind(p.Catalog).Item():
		return "Equipment"
	case !c.Found:
		return p.Class.Kind(p.Catalog).Name // you started with it
	case class != "":
		return class.Kind(p.Catalog).Name
	}
	return UnknownMemory
}

// Kind is what each of them does.
func (e DeckEntry) Kind(cat *Catalog) CardKind { return e.of(cat, e.Card).copy() }

// tally adds a card to the entry for others like it.
func tally(deck []DeckEntry, card Card, from string, cleared bool) []DeckEntry {
	i := slices.IndexFunc(deck, func(e DeckEntry) bool { return e.Card == card.ID && e.Growth == card.Growth && e.From == from })
	if i < 0 {
		i = len(deck)
		deck = append(deck, DeckEntry{Card: card.ID, Growth: card.Growth, From: from})
	}
	deck[i].Count++
	if cleared {
		deck[i].Cleared++
	}
	return deck
}

// looseCards is everything in your deck that isn't yours to keep, and every card
// you've cleared this fight, wherever it came from. What a chain earned was never in it.
func (r *Run) looseCards() (others, cleared []Card) {
	f := r.Fight
	if f.Outcome == Won {
		others = slices.Clone(r.Added)
		for _, id := range r.auraCards() {
			others = append(others, Card{ID: id})
		}
		return others, nil
	}
	cleared = slices.Clone(f.Graveyard)
	for _, card := range slices.Concat(f.Hand, f.Draw, f.Discard, cleared) {
		mine := slices.ContainsFunc(r.Cards, func(c Card) bool { return c.Num == card.Num })
		if !mine && !card.passing(r.Catalog) {
			others = append(others, card)
		}
	}
	return others, cleared
}

// passing is whether a card is only here for a moment, so it was never in your deck.
func (c Card) passing(cat *Catalog) bool { return c.Fleeting(cat) || c.Given && c.kind(cat).goes() }

// whatAdded is what put a card that isn't yours in your deck, or nothing if
// this fight did.
func whatAdded(cat *Catalog, card Card, auras []AuraOn) string {
	if card.kind(cat).Lasts {
		return "How you're feeling"
	}
	if i := slices.IndexFunc(auras, func(a AuraOn) bool { return slices.Contains(a.shuffled(), card.ID) }); i >= 0 {
		return pick(auras[i].Hidden, "", auras[i].Name)
	}
	return ""
}

// auraCards are the ones your auras put in your deck as a fight starts.
func (p *Person) auraCards() []CardID {
	var added []CardID
	for _, a := range p.outsideAuras() {
		added = append(added, slices.Repeat(a.shuffled(), a.Stacks)...)
	}
	return added
}

// Together counts each kind of card in a pile, sorted so it gives nothing away
// about the order.
func Together(pile []Card) []DeckEntry {
	var kinds []DeckEntry
	for _, card := range pile {
		if i := slices.IndexFunc(kinds, func(e DeckEntry) bool { return e.Card == card.ID && e.Growth == card.Growth && e.Charge == card.Charge }); i >= 0 {
			kinds[i].Count++
			kinds[i].Numbers = append(kinds[i].Numbers, card.Num)
		} else {
			kinds = append(kinds, DeckEntry{Card: card.ID, Growth: card.Growth, Charge: card.Charge, Count: 1, Numbers: []int{card.Num}})
		}
	}
	for _, kind := range kinds {
		slices.Sort(kind.Numbers)
	}
	slices.SortFunc(kinds, func(a, b DeckEntry) int {
		return cmp.Or(cmp.Compare(a.Card, b.Card), cmp.Compare(a.Upgrades, b.Upgrades), cmp.Compare(a.Fragment, b.Fragment), cmp.Compare(a.Charge, b.Charge))
	})
	return kinds
}
