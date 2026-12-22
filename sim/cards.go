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
	Fumble CardID = "fumble"
	Daze   CardID = "daze"
)

type Card struct {
	Name     string
	Text     string
	Cost     int                           // exertion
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
	Lunge: {Name: "Lunge", Text: "5 damage", Cost: 2, Targeted: true,
		Play: func(f *Fight, t Square) { f.damage(t, 5) }},
	Fumble: {Name: "Fumble", Text: "stays in your hand until cleared: discard attacks costing 3 or more"},
	Daze:   {Name: "Daze", Text: "clear it by discarding one other card"},
}

// The cards each piece of gear puts in your deck.
var (
	RustySword     = []CardID{Slash, Slash, Cleave, Fumble}
	Shield         = []CardID{Block, Block, Bash}
	LeatherArmour  = []CardID{Brace, Brace, Hunker}
	DuellistsRing  = []CardID{Focus, Lunge}
	StartingDeck   = slices.Concat(RustySword, Shield, LeatherArmour, DuellistsRing)
	StartingHealth = 50
)
