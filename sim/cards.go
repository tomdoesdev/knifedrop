package sim

import "fmt"

// CardID names a kind of card, such as "slash".
type CardID string

// Card is one particular card or item. Two Slashes are the same kind, but they
// aren't the same card.
type Card struct {
	ID   CardID `json:"id"`
	Num  int    `json:"num"`            // no two in a run are the same
	Slot Slot   `json:"slot,omitempty"` // the gear it's on. Items and negative cards have none

	Spent int `json:"spent,omitempty"` // how many times an item has been used, for good
	From  int `json:"from,omitempty"`  // which card in the row an item is, if it's one of those
}

// UsesLeft is how many more times you could use an item before it's gone.
func (c Card) UsesLeft() int { return max(1, c.Kind().Charges) - c.Spent }

func (c Card) Kind() CardKind { return c.ID.Kind() }

func (c Card) String() string { return string(c.ID) }

func idsOf(cards []Card) []CardID {
	var ids []CardID
	for _, c := range cards {
		ids = append(ids, c.ID)
	}
	return ids
}

// The rules name these themselves. Everything else is only in assets/content/.
const (
	Potion CardID = "potion"
	Ration CardID = "ration"
	Strain CardID = "strain" // what overexerting puts in your deck

	WellRested CardID = "well_rested" // what eating while you rest puts in it
)

// CardKind is what every card with the same ID has in common. It can be a gear
// card, an item, or a negative card.
type CardKind struct {
	Name     string
	Text     string
	Cost     int                         // exertion
	Pay      int                         // health, once, even if it happens twice
	Reach    bool                        // ignores enemies in the way
	Targeted bool                        // needs an enemy to aim at
	Play     func(f *Fight, target Rank) // nil if it can't be played

	Slot   Slot // where it usually goes, for a card that isn't on any gear yet
	Blocks bool // whether it gives block, so a bandage can help it
	Loud   bool // adds 1 threat when played
	Lasts  bool // stays in your deck from fight to fight, until you use it up or clear it
	Choose Choices

	Class     ClassID // whose it is, if only one class uses it
	Technique bool    // something they learn, and not what they start with

	// Only negative cards have these.
	NoBreath     bool // while you hold it, leaving cards unplayed recovers nothing
	Stuck        bool // stays in your hand, and takes up a draw, until you clear it
	clearCards   int  // how many cards you discard to clear it, or
	clearAttacks int  // the exertion worth of attacks you do, or
	clearHeld    int  // how many cards you leave unplayed as your turn ends

	// Only items have these.
	item      bool
	Charges   int          // how many uses it has, if it's more than one
	AppliesTo []Slot       // gear it can be applied to
	GearBonus int          // extra damage for that gear's attacks
	onBlock   func(*Fight) // happens whenever that gear's cards block

	Rested int // how many Well Rested cards you get for eating it
}

// Choices are what a card can do, if you choose one of several.
type Choices struct {
	Find  int // this many cards of your choice, from your draw pile
	Clear int // this many Strains, wherever they are
	Heal  int
}

// Way is the choice you make.
type Way string

const (
	Find  Way = "find"
	Clear Way = "clear"
	Heal  Way = "heal"
)

// Ways lists the choices a card gives you.
func (c Choices) Ways() []Way {
	var ways []Way
	for _, w := range []struct {
		way Way
		n   int
	}{{Find, c.Find}, {Clear, c.Clear}, {Heal, c.Heal}} {
		if w.n > 0 {
			ways = append(ways, w.way)
		}
	}
	return ways
}

// Describe says what a choice does.
func (c Choices) Describe(w Way) string {
	many := func(n int, what string) string {
		if n == 1 {
			return "a " + what
		}
		return fmt.Sprintf("%d %ss", n, what)
	}
	switch w {
	case Find:
		return "find " + many(c.Find, "card") + " in your draw pile"
	case Clear:
		return "clear " + many(c.Clear, "Strain")
	}
	return fmt.Sprintf("heal %d", c.Heal)
}

// fromGear says whether leaving this unplayed is a chance to breathe.
func (c CardKind) fromGear() bool { return !c.Item() && !c.Negative() && !c.Lasts }

// Item says whether this is something you carry, not part of your gear.
func (c CardKind) Item() bool { return c.item }

// ClearedByDiscarding says whether giving up other cards is what clears it.
func (c CardKind) ClearedByDiscarding() bool { return c.clearCards+c.clearAttacks > 0 }

// clearedBy says whether giving up some cards, and that much exertion worth of
// attacks, is what it asks for.
func (c CardKind) clearedBy(cards, attacks int) bool {
	return attacks >= c.clearAttacks && (c.clearCards == 0 || cards == c.clearCards)
}

// Negative says whether this only gets in your way.
func (c CardKind) Negative() bool { return c.clearCards+c.clearAttacks+c.clearHeld > 0 }

// attack says whether this is a gear card you aim at an enemy.
func (c CardKind) attack() bool { return c.Targeted && !c.Item() }

// Kind looks up a card's definition.
func (id CardID) Kind() CardKind { return lookup(loaded.cards, id, "card") }

// Known says whether there's a card with this ID.
func (id CardID) Known() bool { _, ok := loaded.cards[id]; return ok }
