package sim

import (
	"slices"
)

// Slot is where a piece of gear is worn.
type Slot string

const (
	Weapon  Slot = "weapon"
	Offhand Slot = "offhand"
	Armour  Slot = "armour"
	Charm   Slot = "charm"
)

// Gear is one particular thing you equip, and the cards it puts in your deck.
// They belong to it, so changing them doesn't change any other gear.
type Gear struct {
	ID    string `json:"id,omitempty"` // empty for cards that aren't on any gear
	Num   int    `json:"num,omitempty"`
	Slot  Slot   `json:"slot,omitempty"`
	Cards []Card `json:"cards"`
}

// GearKind is what gear is like when you find it.
type GearKind struct {
	ID    string
	Name  string
	Slot  Slot
	Cards []CardID // before your class changes any

	// Only gear that classes use differently has these.
	Type      string // such as sword
	Signature CardID // what makes it what it is, so it can't be replaced
	MakesWay  CardID // for a card from your class

	Found bool // only in a dungeon, so nobody starts with it
}

func (g Gear) Name() string {
	kind, _ := FindGear(g.ID)
	return kind.Name
}

const StartingHealth = 50

// gearFor is all the gear for a slot that you could start with. The first is what
// you do start with, unless you choose.
func gearFor(s Slot) []GearKind {
	return slices.DeleteFunc(slices.Clone(loaded.gear), func(g GearKind) bool { return g.Slot != s || g.Found })
}

func Weapons() []GearKind { return gearFor(Weapon) }

func Offhands() []GearKind { return gearFor(Offhand) }

// Outfit is everything you wear. Everyone has the same armour and charm.
func Outfit(weapon, offhand GearKind) []GearKind {
	return []GearKind{weapon, offhand, gearFor(Armour)[0], gearFor(Charm)[0]}
}

// Deck is every card you start a fight with.
func Deck(weapon, offhand GearKind) []CardID {
	var deck []CardID
	for _, g := range Outfit(weapon, offhand) {
		deck = append(deck, g.Cards...)
	}
	return deck
}

func StartingDeck() []CardID { return Deck(Weapons()[0], Offhands()[0]) }

// FindGear looks up any gear by its ID.
func FindGear(id string) (GearKind, bool) {
	return find(loaded.gear, func(g GearKind) bool { return g.ID == id })
}

// find is the first thing in a list that matches.
func find[T any](all []T, matches func(T) bool) (found T, ok bool) {
	if i := slices.IndexFunc(all, matches); i >= 0 {
		return all[i], true
	}
	return found, false
}
