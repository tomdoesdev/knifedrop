package sim

import (
	"slices"
)

// Person is you: everything about you that lasts from one fight to the next.
// The active fight and dungeon share this player. Only carryover is
// consumed on entering combat and rebuilt from the survivors on victory.
type Person struct {
	Catalog    *Catalog     `json:"-"` // bound at creation or resume
	Adventurer AdventurerID `json:"adventurer,omitempty"`
	Toughness  int          `json:"toughness"` // your maximum health, before any auras lower it
	Health     int          `json:"health"`
	Threat     int          `json:"threat"` // how close the Keeper is to coming for you

	Class      ClassID      `json:"class,omitempty"`       // who you started as
	Fragments  []FragmentID `json:"fragments,omitempty"`   // the ones you haven't imbued a card with yet
	ImbueSlots int          `json:"imbue_slots,omitempty"` // how many you can use, counting those you already do
	Memories   int          `json:"memories"`              // you haven't spent yet

	Slots  int      `json:"slots"`            // for equipment you start each fight with
	Worn   []int    `json:"worn,omitempty"`   // permanent copy numbers, in slot order
	Cards  []Card   `json:"cards"`            // your deck
	Spares []CardID `json:"spares,omitempty"` // other copies of your equipment. copies.go explains them
	Made   int      `json:"made"`             // the last number given to a card, or to something in the line
	carryover
}

// carryover describes the next encounter's starting conditions. Active
// piles, grants and placements are owned entirely by their current fight.
type carryover struct {
	Added   []Card    `json:"added"`   // in it too, until you deal with them
	Carried []Placed  `json:"carried"` // in the line when the last fight ended, and still going
	Lasting []Lasting `json:"lasting"` // auras that outlast a fight
}

// StartingHealth is the most health you have, before anything lowers it.
const StartingHealth = 50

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
func newPerson(cat *Catalog, s Setup) *Person {
	p := &Person{Catalog: cat, Adventurer: s.Adventurer, Toughness: s.MaxHealth, Health: s.Health, Threat: s.Threat}
	p.Lasting = slices.Clone(s.Lasting)
	p.Class, p.Fragments, p.ImbueSlots = s.Class, slices.Clone(s.Fragments), s.ImbueSlots
	p.Memories = s.Memories
	deck := s.Deck
	if deck == nil {
		deck = p.Class.Kind(cat).Deck
	}
	p.Cards = p.newCards(deck)
	gear := p.newCards(s.Equipped)
	p.Worn = project(gear, func(c Card) int { return c.Num })
	p.Slots = max(p.Adventurer.startingSlots(cat), len(gear))
	p.Cards = append(p.Cards, gear...)
	p.stow()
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
func (s Setup) Dealt(cat *Catalog) []CardID { return idsOf(newPerson(cat, s).Cards) }

func (p *Person) newCard(id CardID) Card {
	p.Made++
	return Card{ID: id, Num: p.Made}
}

func (p *Person) newCards(ids []CardID) []Card {
	return project(ids, p.newCard)
}

// clone shares nothing with the original.
func (p *Person) clone() *Person {
	c := *p
	c.Cards, c.Carried = slices.Clone(p.Cards), slices.Clone(p.Carried)
	c.Worn, c.Fragments, c.Spares = slices.Clone(p.Worn), slices.Clone(p.Fragments), slices.Clone(p.Spares)
	c.Added = slices.Clone(p.Added)
	c.Lasting = slices.Clone(p.Lasting)
	return &c
}

// maxHealth is the most health you can have with these auras. At nothing, you die.
func (p *Person) maxHealth(auras []AuraOn) int {
	lost := sumOf(auras, func(a AuraOn) int { return a.Adds(MaxHealthLost) })
	return p.Toughness - p.Toughness*min(lost, 100)/100
}

func (f *Fight) MaxHealth() int { return f.maxHealth(f.Auras(You)) }
func (r *Run) MaxHealth() int   { return r.maxHealth(r.Auras()) }

// FullHealth is the most health you'd start with.
func (s Setup) FullHealth(cat *Catalog) int {
	p := newPerson(cat, s)
	return p.maxHealth(p.outsideAuras())
}

// outsideAuras is what you have between fights.
func (p *Person) outsideAuras() []AuraOn {
	f := &Fight{fightState: fightState{Person: p}}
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
		p.Lasting = append(p.Lasting, Lasting{Aura: Exhausted, Until: Exhausted.Kind(p.Catalog).usual.Until})
	}
	p.Lasting[i].Stacks++
	p.Health = min(p.Health, p.mostHealth())
}
