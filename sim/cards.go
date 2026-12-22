package sim

import (
	"fmt"
	"io/fs"
	"slices"
)

type CardID string

// The rules name these themselves. Everything else is only in sim/content/.
const (
	Fumble CardID = "fumble"
	Daze   CardID = "daze"
	Potion CardID = "potion" // the reward for beating an ambush
	Ration CardID = "ration"
	Idol   CardID = "idol"
)

// Card is a gear card, an item, or a negative card.
type Card struct {
	Name     string
	Text     string
	Cost     int                           // exertion
	Reach    bool                          // ignores enemies in the way
	Targeted bool                          // needs an enemy to aim at
	Play     func(f *Fight, target Square) // nil if it can't be played

	Slot   Slot // the gear it comes from. Items and negative cards have none
	Blocks bool // whether it gives block, so a bandage can help it
	Loud   bool // adds 1 attention when played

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
func (c Card) Item() bool { return c.Weight > 0 }

// attack says whether this is a gear card you aim at an enemy.
func (c Card) attack() bool { return c.Targeted && !c.Item() }

var (
	cards map[CardID]Card

	Weapons, Offhands            []Gear
	leatherArmour, duellistsRing Gear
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
	cards, auras, effects = lib.cards, lib.auras, lib.effects
	for _, id := range slices.Concat([]CardID{Fumble, Daze, Potion, Ration, Idol}, StartingSatchel) {
		id.Card() // the rules need these to exist
	}
	Overexertion.Aura()
	in := func(s Slot) (gear []Gear) {
		for _, g := range lib.gear {
			if g.Slot == s {
				gear = append(gear, g)
			}
		}
		return gear
	}
	Weapons, Offhands = in(Weapon), in(Offhand)
	leatherArmour, duellistsRing = in(Armour)[0], in(Charm)[0]
	StartingDeck = Deck(Weapons[0], Offhands[0])
	Adventurers, enemyKinds = lib.adventurers, lib.enemies
	makeEncounters()
}

// Card looks up a card's definition. Every ID in play must be in the table.
func (id CardID) Card() Card {
	c, ok := cards[id]
	if !ok {
		panic("no such card: " + string(id))
	}
	return c
}

// Known says whether there's a card with this ID.
func (id CardID) Known() bool { _, ok := cards[id]; return ok }

// Gear is something you equip, and the cards it puts in your deck.
type Gear struct {
	ID    string
	Name  string
	Slot  Slot
	Cards []CardID
}

const StartingHealth = 50

// Deck is every card you start a fight with. Everyone wears the same armour
// and charm.
func Deck(weapon, offhand Gear) []CardID {
	return slices.Concat(weapon.Cards, offhand.Cards, leatherArmour.Cards, duellistsRing.Cards)
}
