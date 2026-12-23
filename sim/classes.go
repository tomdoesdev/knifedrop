package sim

import "slices"

type ClassID string

// Class is how an adventurer uses their gear. The same sword is a different
// weapon in different hands.
type Class struct {
	ID   ClassID
	Name string
	Text string

	skills []skill // one for each type of gear
}

// skill is what a class does with one type of gear, such as swords.
type skill struct {
	gear string
	card CardID // what it always gives them

	techniques []CardID // what they can learn to do with it
}

// Kind looks a class up. Someone without one uses gear as it comes.
func (id ClassID) Kind() Class {
	c, _ := find(loaded.classes, func(c Class) bool { return c.ID == id })
	return c
}

// with is what a class does with a type of gear, or nothing.
func (c Class) with(gear string) skill {
	s, _ := find(c.skills, func(s skill) bool { return s.gear == gear })
	return s
}

// Techniques are what a class can learn to do with a type of gear.
func (c Class) Techniques(gear string) []CardID { return c.with(gear).techniques }

// CardsFor is what gear puts in your deck, which depends on your class. One of
// its plain cards makes way for one of yours.
func (g GearKind) CardsFor(id ClassID) []CardID {
	cards := slices.Clone(g.Cards)
	if own := id.Kind().with(g.Type).card; g.Type != "" && own != "" {
		cards[slices.Index(cards, g.MakesWay)] = own
	}
	return cards
}
