package sim

import (
	"maps"
	"slices"
)

type CardID string

const (
	Slash  CardID = "slash"
	Cleave CardID = "cleave"
	Block  CardID = "block"
	Bash   CardID = "bash"
	Brace  CardID = "brace"
	Hunker CardID = "hunker"
	Focus  CardID = "focus"
	Lunge  CardID = "lunge"
	Smash  CardID = "smash"
	Crush  CardID = "crush"
	Barge  CardID = "barge"
	Jab    CardID = "jab"
	Sweep  CardID = "sweep"
	Fumble CardID = "fumble"
	Daze   CardID = "daze"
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
	Noise     int    // attention it costs to take from the satchel
	Reusable  bool   // goes to the discard pile, not the graveyard
	AppliesTo []Slot // gear it can be applied to
}

// Item says whether this is something you carry, not part of your gear.
func (c Card) Item() bool { return c.Weight > 0 }

func init() { maps.Copy(cards, items) }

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

// All names and numbers are examples, from docs/combat-prototype.md.
var cards = map[CardID]Card{
	Slash: {Name: "Slash", Text: "6 damage", Slot: Weapon, Cost: 2, Targeted: true,
		Play: func(f *Fight, t Square) { f.damage(t, 6) }},
	Cleave: {Name: "Cleave", Text: "7 damage to a row", Slot: Weapon, Cost: 4, Targeted: true,
		Play: func(f *Fight, t Square) { f.damageRow(t.Row, 7) }},
	Block: {Name: "Block", Text: "7 block", Slot: Offhand, Blocks: true, Cost: 2,
		Play: func(f *Fight, _ Square) { f.gainBlock(7) }},
	Bash: {Name: "Bash", Text: "3 damage, 3 block", Slot: Offhand, Blocks: true, Cost: 1, Targeted: true,
		Play: func(f *Fight, t Square) { f.damage(t, 3); f.gainBlock(3) }},
	Brace: {Name: "Brace", Text: "4 block", Slot: Armour, Blocks: true, Cost: 1,
		Play: func(f *Fight, _ Square) { f.gainBlock(4) }},
	Hunker: {Name: "Hunker", Text: "11 block", Slot: Armour, Blocks: true, Cost: 3,
		Play: func(f *Fight, _ Square) { f.gainBlock(11) }},
	Focus: {Name: "Focus", Text: "draw a card", Slot: Charm, Cost: 1,
		Play: func(f *Fight, _ Square) { f.draw(1) }},
	Lunge: {Name: "Lunge", Text: "5 damage, ignores enemies in the way", Slot: Charm, Cost: 2, Targeted: true, Reach: true,
		Play: func(f *Fight, t Square) { f.damage(t, 5) }},
	Smash: {Name: "Smash", Text: "12 damage", Slot: Weapon, Loud: true, Cost: 4, Targeted: true,
		Play: func(f *Fight, t Square) { f.damage(t, 12) }},
	Crush: {Name: "Crush", Text: "8 damage", Slot: Weapon, Cost: 3, Targeted: true,
		Play: func(f *Fight, t Square) { f.damage(t, 8) }},
	Barge: {Name: "Barge", Text: "4 damage, push back a row", Slot: Weapon, Cost: 2, Targeted: true,
		Play: func(f *Fight, t Square) { f.damage(t, 4); f.push(t) }},
	Jab: {Name: "Jab", Text: "4 damage", Slot: Offhand, Cost: 1, Targeted: true,
		Play: func(f *Fight, t Square) { f.damage(t, 4) }},
	Sweep: {Name: "Sweep", Text: "5 damage to a row", Slot: Offhand, Loud: true, Cost: 3, Targeted: true,
		Play: func(f *Fight, t Square) { f.damageRow(t.Row, 5) }},
	Fumble: {Name: "Fumble", Text: "stuck in your hand. Clear it with attacks costing 3+"},
	Daze:   {Name: "Daze", Text: "clear it with any card you could play"},
}

// Gear is something you equip, and the cards it puts in your deck.
type Gear struct {
	ID    string
	Name  string
	Cards []CardID
}

var (
	Weapons = []Gear{
		{"rusty_sword", "Rusty sword", []CardID{Slash, Slash, Cleave, Fumble}},
		{"hammer", "Hammer", []CardID{Smash, Smash, Crush, Barge}},
	}
	Offhands = []Gear{
		{"shield", "Shield", []CardID{Block, Block, Bash}},
		{"torch", "Torch", []CardID{Jab, Jab, Sweep}},
	}
	leatherArmour = []CardID{Brace, Brace, Hunker}
	duellistsRing = []CardID{Focus, Lunge}

	StartingDeck   = Deck(Weapons[0], Offhands[0])
	StartingHealth = 50
)

// Deck is every card you start a fight with. Everyone wears the same armour
// and charm.
func Deck(weapon, offhand Gear) []CardID {
	return slices.Concat(weapon.Cards, offhand.Cards, leatherArmour, duellistsRing)
}
