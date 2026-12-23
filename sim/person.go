package sim

import (
	"slices"
)

// Person is you: everything about you that lasts from one fight to the next.
// A run and the fight you're in share one, so there's nothing to keep in step.
//
// A fight borrows what's in Pack, Lasting, and Added, and gives back what's
// left if you win. Until then, they're empty.
type Person struct {
	Adventurer AdventurerID `json:"adventurer,omitempty"`
	Toughness  int          `json:"toughness"` // your maximum health, before any auras lower it
	Health     int          `json:"health"`
	Attention  int          `json:"attention"` // how much noise you've made

	Worn    []Gear    `json:"worn"`
	Added   []Card    `json:"added"`   // in your deck, but not on your gear, until you deal with them
	Pack    []Card    `json:"pack"`    // every combat item, apart from the belt
	Belt    []Card    `json:"belt"`    // ready to use, and never part of the deck
	Baggage []Card    `json:"baggage"` // things you carry that are no use in a fight
	Lasting []Lasting `json:"lasting"` // auras that outlast a fight

	Made int `json:"made"` // the last number given to a card or piece of gear
}

// Lasting is an aura you still have when a fight is over.
type Lasting struct {
	Aura   AuraID `json:"aura"`
	From   string `json:"from,omitempty"` // what gave it to you
	Stacks int    `json:"stacks"`
}

// newPerson turns names into real things.
func newPerson(s Setup) *Person {
	p := &Person{Adventurer: s.Adventurer, Toughness: s.MaxHealth, Health: s.Health, Attention: s.Attention, Lasting: slices.Clone(s.Lasting)}
	for _, kind := range s.Gear {
		p.Worn = append(p.Worn, p.newGear(kind))
	}
	if s.Deck != nil {
		p.Worn = append(p.Worn, Gear{Cards: p.newCards(s.Deck)})
	}
	p.Added = p.newCards(s.Added)
	p.Pack, p.Belt, p.Baggage = p.newCards(s.Pack), p.newCards(s.Belt), p.newCards(s.Baggage)
	return p
}

func (p *Person) newCard(id CardID) Card {
	p.Made++
	return Card{ID: id, Num: p.Made, Slot: id.Kind().Slot}
}

func (p *Person) newCards(ids []CardID) []Card {
	var made []Card
	for _, id := range ids {
		made = append(made, p.newCard(id))
	}
	return made
}

func (p *Person) newGear(kind GearKind) Gear {
	p.Made++
	g := Gear{ID: kind.ID, Num: p.Made, Slot: kind.Slot, Cards: p.newCards(kind.Cards)}
	for i := range g.Cards {
		if g.Cards[i].Kind().Play != nil { // negative cards don't work through your gear
			g.Cards[i].Slot = kind.Slot
		}
	}
	return g
}

func (g Gear) clone() Gear {
	g.Cards = slices.Clone(g.Cards)
	return g
}

// clone shares nothing with the original.
func (p *Person) clone() *Person {
	c := *p
	c.Worn = slices.Clone(p.Worn)
	for i, g := range c.Worn {
		c.Worn[i] = g.clone()
	}
	c.Added = slices.Clone(p.Added)
	c.Pack, c.Belt, c.Baggage = slices.Clone(p.Pack), slices.Clone(p.Belt), slices.Clone(p.Baggage)
	c.Lasting = slices.Clone(p.Lasting)
	return &c
}

// maxHealth is the most health you can have with these auras. At nothing, you die.
func (p *Person) maxHealth(auras []AuraOn) int {
	lost := 0
	for _, a := range auras {
		lost += a.Adds(MaxHealthLost)
	}
	return p.Toughness - p.Toughness*min(lost, 100)/100
}

func (f *Fight) MaxHealth() int { return f.maxHealth(f.Auras(You)) }
func (r *Run) MaxHealth() int   { return r.maxHealth(r.Auras()) }

// FullHealth is the most health you'd start with.
func (s Setup) FullHealth() int {
	p := newPerson(s)
	return p.maxHealth(p.outsideAuras())
}

// HasIdol says whether you're carrying it. If you win the run, you got it out.
func (p *Person) HasIdol() bool { return indexOf(p.Baggage, Idol) >= 0 }

// These are for any pile of cards.

func within(pile []Card, i int) bool { return i >= 0 && i < len(pile) }

// indexOf is where a kind of card is in a pile, or -1.
func indexOf(pile []Card, id CardID) int {
	return slices.IndexFunc(pile, func(c Card) bool { return c.ID == id })
}

// indexOfSame finds one particular card, however much of it has been used.
func indexOfSame(pile []Card, card Card) int {
	return slices.IndexFunc(pile, func(c Card) bool { return c.Num == card.Num })
}

// countOf is how many of a kind of card there are.
func countOf(id CardID, piles ...[]Card) int {
	n := 0
	for _, card := range slices.Concat(piles...) {
		if card.ID == id {
			n++
		}
	}
	return n
}

func takeOut(pile *[]Card, i int) Card {
	card := (*pile)[i]
	*pile = slices.Delete(*pile, i, i+1)
	return card
}

// outsideAuras is what you have between fights: whatever lasts, and whatever
// you're carrying gives you.
func (p *Person) outsideAuras() []AuraOn {
	f := &Fight{Person: p, Bag: p.Pack}
	f.bringAuras()
	return f.Auras(You)
}

// rest ends everything that only lasts until you do, and says which they were.
func (p *Person) rest() []AuraID {
	var ended []AuraID
	p.Lasting = slices.DeleteFunc(p.Lasting, func(l Lasting) bool {
		if l.Aura.Kind().ends != atRest {
			return false
		}
		if !slices.Contains(ended, l.Aura) {
			ended = append(ended, l.Aura)
		}
		return true
	})
	return ended
}
