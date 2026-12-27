package sim

import (
	"slices"
)

// Person is you: everything about you that lasts from one fight to the next.
// A run and the fight you're in share one, so there's nothing to keep in step.
//
// A fight borrows what's in Lasting, Added, and Carried, and gives back what's left if you
// win. Until then, they're empty.
type Person struct {
	Adventurer AdventurerID `json:"adventurer,omitempty"`
	Toughness  int          `json:"toughness"` // your maximum health, before any auras lower it
	Health     int          `json:"health"`
	Threat     int          `json:"threat"` // how close the Keeper is to coming for you

	Trees      []TreeID     `json:"trees"`                 // the ones you've opened
	Talents    []TalentID   `json:"talents"`               // what you've remembered, in order
	Class      ClassID      `json:"class,omitempty"`       // who you started as
	Second     ClassID      `json:"second,omitempty"`      // who else you were, once you've found out
	Fragments  []FragmentID `json:"fragments,omitempty"`   // the ones you haven't imbued a card with yet
	ImbueSlots int          `json:"imbue_slots,omitempty"` // how many you can use, counting those you already do
	Memories   int          `json:"memories"`              // you haven't spent yet
	Keepsakes  int          `json:"keepsakes"`             // you haven't opened a tree with yet

	Experience int `json:"experience,omitempty"` // towards your next memory

	Slots   int       `json:"slots"`          // for equipment you start each fight with
	Worn    []int     `json:"worn,omitempty"` // permanent copy numbers, in slot order
	Cards   []Card    `json:"cards"`          // your deck
	Added   []Card    `json:"added"`          // in it too, until you deal with them
	Carried []Placed  `json:"carried"`        // in the line when the last fight ended, and still going
	Lasting []Lasting `json:"lasting"`        // auras that outlast a fight

	Made int `json:"made"` // the last number given to a card, or to something in the line
}

// Lasting is an aura you still have when a fight is over.
type Lasting struct {
	Aura   AuraID `json:"aura"`
	From   string `json:"from,omitempty"` // what gave it to you
	Stacks int    `json:"stacks"`
	Until  Until  `json:"until"` // when it ends
}

// ForTheRun is an aura that you have in every fight, whatever happens.
func ForTheRun(id AuraID) Lasting {
	return Lasting{Aura: id, From: string(id), Stacks: 1, Until: atRunEnd}
}

// newPerson turns names into real things.
func newPerson(s Setup) *Person {
	p := &Person{Adventurer: s.Adventurer, Toughness: s.MaxHealth, Health: s.Health, Threat: s.Threat, Lasting: slices.Clone(s.Lasting)}
	p.Class, p.Second, p.Fragments, p.ImbueSlots = s.Class, s.Second, slices.Clone(s.Fragments), s.ImbueSlots
	p.Memories, p.Keepsakes, p.Experience = s.Memories, s.Keepsakes, s.Experience
	for _, id := range s.Trees {
		p.open(id)
	}
	for _, id := range s.Talents {
		p.recall(id)
	}
	p.Cards = append(p.Cards, p.newCards(s.Deck)...)
	if s.Exactly != nil {
		p.Cards = p.newCards(s.Exactly)
	}
	gear := p.newCards(s.Equipped)
	p.Worn = gearNumbers(gear)
	p.Slots = max(p.Adventurer.startingSlots(), len(gear))
	p.Cards = append(p.Cards, gear...)
	p.Added = p.newCards(s.Added)
	for _, g := range s.Grown {
		p.grow(g)
	}
	return p
}

// grow does something to the first copy of a card that hasn't had anything done to it.
func (p *Person) grow(g Grown) {
	i := slices.IndexFunc(p.Cards, func(c Card) bool { return c.ID == g.Card && c.Growth == Growth{} })
	if i >= 0 {
		p.Cards[i].Growth = g.Growth
	}
}

// Dealt is the deck you'd start with.
func (s Setup) Dealt() []CardID { return idsOf(newPerson(s).Cards) }

func (p *Person) newCard(id CardID) Card {
	p.Made++
	return Card{ID: id, Num: p.Made}
}

func (p *Person) newCards(ids []CardID) []Card {
	var made []Card
	for _, id := range ids {
		made = append(made, p.newCard(id))
	}
	return made
}

// clone shares nothing with the original.
func (p *Person) clone() *Person {
	c := *p
	c.Trees, c.Talents, c.Cards, c.Carried = slices.Clone(p.Trees), slices.Clone(p.Talents), slices.Clone(p.Cards), slices.Clone(p.Carried)
	c.Worn, c.Fragments = slices.Clone(p.Worn), slices.Clone(p.Fragments)
	c.Added = slices.Clone(p.Added)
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

// outsideAuras is what you have between fights.
func (p *Person) outsideAuras() []AuraOn {
	f := &Fight{Person: p}
	f.bringAuras()
	return f.Auras(You)
}

// forget ends everything that only lasts until some moment, and says which they were.
func (p *Person) forget(when Until) []AuraID {
	var ended []AuraID
	p.Lasting = slices.DeleteFunc(p.Lasting, func(l Lasting) bool {
		if l.Until != when {
			return false
		}
		if !slices.Contains(ended, l.Aura) {
			ended = append(ended, l.Aura)
		}
		return true
	})
	return slices.DeleteFunc(ended, func(id AuraID) bool { // or there's still some from something else
		return slices.ContainsFunc(p.Lasting, func(l Lasting) bool { return l.Aura == id })
	})
}

// These are for between fights, when nothing of yours is in one.

func (p *Person) strains() int { return countOf(Strain, p.Added) }

func (p *Person) mostHealth() int { return p.maxHealth(p.outsideAuras()) }

// exhaust swaps five Strains for something that never goes away. That gives you your hand
// back, so that being tired doesn't only ever make you more tired. Any others stay.
func (p *Person) exhaust() {
	for range ExhaustedAt {
		takeOut(&p.Added, indexOf(p.Added, Strain))
	}
	i := slices.IndexFunc(p.Lasting, func(l Lasting) bool { return l.Aura == Exhausted })
	if i < 0 {
		i = len(p.Lasting)
		p.Lasting = append(p.Lasting, Lasting{Aura: Exhausted, Until: Exhausted.Kind().usual.Until})
	}
	p.Lasting[i].Stacks++
	p.Health = min(p.Health, p.mostHealth())
}
