package sim

import (
	"fmt"
	"io/fs"
	"slices"
)

// CardID names a kind of card, such as "slash".
type CardID string

// Card is one particular card or item. Two Slashes are the same kind, but they
// aren't the same card.
type Card struct {
	ID   CardID `json:"id"`
	Num  int    `json:"num"`            // no two in a run are the same
	Slot Slot   `json:"slot,omitempty"` // the gear it's on. Items and negative cards have none
}

func (c Card) Kind() CardKind { return c.ID.Kind() }

func (c Card) String() string { return string(c.ID) }

// The rules name these themselves. Everything else is only in sim/content/.
const (
	Potion CardID = "potion" // the reward for beating an ambush
	Ration CardID = "ration"
	Idol   CardID = "idol"
)

// CardKind is what every card with the same ID has in common. It can be a gear
// card, an item, or a negative card.
type CardKind struct {
	Name     string
	Text     string
	Cost     int                           // exertion
	Reach    bool                          // ignores enemies in the way
	Targeted bool                          // needs an enemy to aim at
	Play     func(f *Fight, target Square) // nil if it can't be played

	Slot   Slot // where it usually goes, for a card that isn't on any gear yet
	Blocks bool // whether it gives block, so a bandage can help it
	Loud   bool // adds 1 attention when played

	// Only negative cards have these.
	Stuck        bool // stays in your hand, and takes up a draw, until you clear it
	clearCards   int  // how many cards you discard to clear it, or
	clearAttacks int  // the exertion worth of attacks you do

	// Only items have these.
	Weight    int
	Noise     int          // attention it costs to take from the satchel
	Reusable  bool         // goes to the discard pile, not the graveyard
	AppliesTo []Slot       // gear it can be applied to
	GearBonus int          // extra damage for that gear's attacks
	onBlock   func(*Fight) // happens whenever that gear's cards block

	whileCarried AuraID // you have this for as long as you carry it
}

// Item says whether this is something you carry, not part of your gear.
func (c CardKind) Item() bool { return c.Weight > 0 }

// Negative says whether this only gets in your way.
func (c CardKind) Negative() bool { return c.clearCards+c.clearAttacks > 0 }

// attack says whether this is a gear card you aim at an enemy.
func (c CardKind) attack() bool { return c.Targeted && !c.Item() }

var (
	cards map[CardID]CardKind
	gear  []GearKind

	Weapons, Offhands            []GearKind
	leatherArmour, duellistsRing GearKind
	StartingDeck                 []CardID
)

// The content is built in, so a mistake in it stops the game from starting.
func init() {
	files, err := fs.Sub(contentFiles, "content")
	if err != nil {
		panic(err)
	}
	lib, err := loadLibrary(files)
	if err != nil {
		panic(fmt.Sprintf("sim/content: %v", err))
	}
	cards, gear, auras, effects = lib.cards, lib.gear, lib.auras, lib.effects
	for _, id := range slices.Concat([]CardID{Potion, Ration, Idol}, StartingSatchel) {
		id.Kind() // the rules need these to exist
	}
	Overexertion.Aura()
	in := func(s Slot) (found []GearKind) {
		for _, g := range gear {
			if g.Slot == s {
				found = append(found, g)
			}
		}
		return found
	}
	Weapons, Offhands = in(Weapon), in(Offhand)
	leatherArmour, duellistsRing = in(Armour)[0], in(Charm)[0]
	StartingDeck = Deck(Weapons[0], Offhands[0])
	Adventurers, enemyKinds = lib.adventurers, lib.enemies
	makeEncounters()
}

// Kind looks up a card's definition. Every ID in play must be in the table.
func (id CardID) Kind() CardKind {
	c, ok := cards[id]
	if !ok {
		panic("no such card: " + string(id))
	}
	return c
}

// Known says whether there's a card with this ID.
func (id CardID) Known() bool { _, ok := cards[id]; return ok }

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
	Cards []CardID
}

const StartingHealth = 50

// Outfit is everything you wear. Everyone has the same armour and charm.
func Outfit(weapon, offhand GearKind) []GearKind {
	return []GearKind{weapon, offhand, leatherArmour, duellistsRing}
}

// Deck is every card you start a fight with.
func Deck(weapon, offhand GearKind) []CardID {
	var deck []CardID
	for _, g := range Outfit(weapon, offhand) {
		deck = append(deck, g.Cards...)
	}
	return deck
}

// FindGear looks up any gear by its ID.
func FindGear(id string) (GearKind, bool) {
	i := slices.IndexFunc(gear, func(g GearKind) bool { return g.ID == id })
	if i < 0 {
		return GearKind{}, false
	}
	return gear[i], true
}
