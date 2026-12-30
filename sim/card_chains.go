package sim

import "slices"

// A chain is a few particular cards that earn you another when you play them in order,
// in one turn. A consecutive chain resets on any other card. It belongs to the cards, and not to
// the class that brought them, so whatever puts them in your deck brings the chain too.
//
// Ending the turn or clearing a Fumble also discards any unused reward.

type ChainID string

type Chain struct {
	ID          ChainID
	Name        string
	Cards       []CardID // in order
	Consecutive bool     // a different card interrupts this chain
	Earns       CardID   // gone when your turn ends, and never in your deck
}

// ChainOn is a chain you've started.
type ChainOn struct {
	Chain
	Done int // how many of its cards you've played
}

// done is how far along it you are, after playing some cards. Finishing it starts it again.
func (c Chain) done(played []CardID) int {
	n := 0
	for _, id := range played {
		if id == c.Cards[n] {
			n = (n + 1) % len(c.Cards)
		} else if c.Consecutive {
			n = 0
			if id == c.Cards[0] {
				n = 1
			}
		}
	}
	return n
}

// Chains is every one you've started this turn, and not finished.
func (f *Fight) Chains() []ChainOn {
	return collect(f.Catalog.chains, func(c Chain) (ChainOn, bool) {
		n := c.done(f.played)
		if n > 0 {
			c = c.copy()
		}
		return ChainOn{c, n}, n > 0
	})
}

// Continues says whether a card is the next one in a chain you've started.
func (f *Fight) Continues(card Card) bool {
	return slices.ContainsFunc(f.Chains(), func(c ChainOn) bool { return c.Cards[c.Done] == card.ID })
}

// follow moves your chains along, once you've played a card. Equipment never breaks one.
func (f *Fight) follow(card Card) {
	if card.kind(f.Catalog).Item() {
		return
	}
	on := f.Chains()
	f.played = append(f.played, card.ID)
	for _, c := range on {
		if c.Cards[c.Done] == card.ID && c.Done == len(c.Cards)-1 {
			earned := f.newCard(c.Earns)
			f.Hand = append(f.Hand, earned)
			f.emit(cardEvent(f.Catalog, CardEarned, earned))
			f.happens(You, onChain, moment{})
		}
	}
	if card.Fleeting(f.Catalog) {
		f.happens(You, onFinisher, moment{earned: card.ID})
	}
}

// startChains counts as playing the first card of every one.
func (f *Fight) startChains() {
	for _, c := range f.Catalog.chains {
		f.played = append(f.played, c.Cards[0])
	}
}

// startAgain makes a card you earned count as the first one of the chain it came from.
func (f *Fight) startAgain(earned CardID) {
	for _, c := range f.Catalog.chains {
		if c.Earns == earned {
			f.played = append(f.played, c.Cards[0])
		}
	}
}

// breakChains is what a Fumble does. You lose what you've earned too, if you haven't
// used it.
func (f *Fight) breakChains() {
	if len(f.Chains()) > 0 || slices.ContainsFunc(f.Hand, func(c Card) bool { return c.Fleeting(f.Catalog) }) {
		f.emit(Event{Kind: ChainBroken})
	}
	f.endChains()
}

// endChains also puts away whatever you've earned.
func (f *Fight) endChains() {
	f.played = nil
	var kept []Card
	for _, card := range f.Hand {
		if card.Fleeting(f.Catalog) {
			f.Graveyard = append(f.Graveyard, card)
		} else {
			kept = append(kept, card)
		}
	}
	f.Hand = kept
}

// Fleeting is whether a chain earned you it, so it's gone when your turn ends.
func (c Card) Fleeting(cat *Catalog) bool { return c.kind(cat).earned }
