package sim

import "slices"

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

type Card struct {
	Name     string
	Text     string
	Cost     int                           // exertion
	Reach    bool                          // ignores enemies in the way
	Targeted bool                          // needs an enemy to aim at
	Play     func(f *Fight, target Square) // nil if it can't be played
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

// All names and numbers are examples, from docs/combat-prototype.md.
var cards = map[CardID]Card{
	Slash: {Name: "Slash", Text: "6 damage", Cost: 2, Targeted: true,
		Play: func(f *Fight, t Square) { f.damage(t, 6) }},
	Cleave: {Name: "Cleave", Text: "7 damage to a row", Cost: 4, Targeted: true,
		Play: func(f *Fight, t Square) { f.damageRow(t.Row, 7) }},
	Block: {Name: "Block", Text: "7 block", Cost: 2,
		Play: func(f *Fight, _ Square) { f.gainBlock(7) }},
	Bash: {Name: "Bash", Text: "3 damage, 3 block", Cost: 1, Targeted: true,
		Play: func(f *Fight, t Square) { f.damage(t, 3); f.gainBlock(3) }},
	Brace: {Name: "Brace", Text: "4 block", Cost: 1,
		Play: func(f *Fight, _ Square) { f.gainBlock(4) }},
	Hunker: {Name: "Hunker", Text: "11 block", Cost: 3,
		Play: func(f *Fight, _ Square) { f.gainBlock(11) }},
	Focus: {Name: "Focus", Text: "draw a card", Cost: 1,
		Play: func(f *Fight, _ Square) { f.draw(1) }},
	Lunge: {Name: "Lunge", Text: "5 damage, ignores enemies in the way", Cost: 2, Targeted: true, Reach: true,
		Play: func(f *Fight, t Square) { f.damage(t, 5) }},
	Smash: {Name: "Smash", Text: "12 damage", Cost: 4, Targeted: true,
		Play: func(f *Fight, t Square) { f.damage(t, 12) }},
	Crush: {Name: "Crush", Text: "8 damage", Cost: 3, Targeted: true,
		Play: func(f *Fight, t Square) { f.damage(t, 8) }},
	Barge: {Name: "Barge", Text: "4 damage, push back a row", Cost: 2, Targeted: true,
		Play: func(f *Fight, t Square) { f.damage(t, 4); f.push(t) }},
	Jab: {Name: "Jab", Text: "4 damage", Cost: 1, Targeted: true,
		Play: func(f *Fight, t Square) { f.damage(t, 4) }},
	Sweep: {Name: "Sweep", Text: "5 damage to a row", Cost: 3, Targeted: true,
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
