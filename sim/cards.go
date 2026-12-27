package sim

import (
	"fmt"
)

// CardID names a kind of card, such as "punch".
type CardID string

// Card is one particular card or item. Two Punches are the same kind, but they
// aren't the same card.
type Card struct {
	ID  CardID `json:"id"`
	Num int    `json:"num"` // no two in a run are the same
	Growth
	Talent TalentID `json:"talent,omitempty"` // what taught it to you, if anything did

	Found bool `json:"found,omitempty"` // you accepted it as loot or from an unknown memory

	Spent int `json:"spent,omitempty"` // how many times an item has been used, this combat

	held    int  // complete turns in this hand, reset whenever it leaves
	fresh   bool // you were handed it once your turn was over, so you still have it next turn
	Given   bool `json:"given,omitempty"` // you were handed it in the middle of a fight, so it's a bonus card until the end
	Extra   bool `json:"-"`               // another card drew it, so it's a bonus card for as long as you hold it
	Cheaper int  `json:"-"`               // how much less it costs until then
}

// afterHolding is the same card once it's left your hand, and back to normal.
func (c Card) afterHolding() Card {
	c.Extra, c.Cheaper, c.held, c.fresh = false, 0, 0, false
	return c
}

// Bonus says whether a card is on top of what you'd usually hold. It doesn't count towards how
// many cards you can hold, but it can't pay for anything, or get you any breath, either.
func (c Card) Bonus() bool { return c.Given || c.Extra || c.Fleeting() }

// Spare says whether you can discard it when you choose to.
func (c Card) Spare() bool { return !c.Bonus() && c.Kind().spare() }

// UsesLeft is how many more times you could use an item this fight.
func (c Card) UsesLeft() int { return c.Kind().Charges - c.Spent }

// Kind is what this copy does, with its stars, and what its memory fragment gives it.
func (c Card) Kind() CardKind { return c.of(c.ID) }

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
	Strain CardID = "strain" // what overexerting puts in your deck

	WellRested CardID = "well_rested" // what a good rest puts in it
)

// CardKind is what every card with the same ID has in common. It can be one of yours,
// an item, or a negative card.
type CardKind struct {
	Description Description // optional, compiled from the Lua description
	Critical    Description // conditional effect below the position divider
	ChainText   string      // extra detail for the tooltip, kept off the small card face
	Name        string
	Text        string
	Signs       []Signs                     // the same, without words. signs.go explains them
	Cost        int                         // exertion
	Range       []Rank                      // where it's super effective, or nil. super.go explains it
	Super       string                      // what else it does there
	Keywords    []Keyword                   // keywords.go explains them
	Targeted    bool                        // needs an enemy to aim at
	Play        func(f *Fight, target Rank) // nil if it can't be played

	timed  bool // only Blinds someone for this turn. dodging.go explains it
	passes bool // gets you to someone who isn't at the front. dodging.go explains it
	evades bool // it's about where you are, so it isn't hitting anyone, even if you aim it
	draws  bool
	hits   bool // does damage
	guards bool // blocks, or makes you harder to hit
	reach  int  // how many ranks it reaches at once, or 0 if you aim it
	Loud   bool // adds threat when played
	Lasts  bool // stays in your deck from fight to fight, until you use it up or rest it off
	Choose Choices

	// Cards from the ground you're fighting on have these.
	Ground  bool   // only for this fight
	catches []deed // what it does to you if you don't

	// Cards you can put in the line have one of these. placed.go explains them.
	springs, strikes, stands *blow

	handed bool     // something puts it in your hand
	debug  bool     // it's only for testing, so there's no way to get it
	Class  ClassID  // whose card it is, so you can be offered it, or nothing if it isn't anyone's
	taught bool     // a talent gives it to you
	suits  callback // how likely you are to find it in an unknown memory, or nil if you never do
	earned bool     // you only get it from a chain, for the rest of the turn. chains.go explains them

	better []CardKind // what it is with 2 stars, and then 3. growth.go explains them
	own    AuraID     // what it changes about everything it does, or nothing. It's an aura you have while you use it

	// These are nil if it does nothing then.
	onPlay     hook // once you've played it, however many times it happened
	onWait     hook // you're still holding it as your turn ends
	onFightEnd hook // you've won, and it's still in your deck

	// Only negative cards have these.
	beforeBreath question[int] // while you hold it, how many unplayed cards still get you some breath, or nil if they all do
	onClear      hook          // what else clearing it does, or nil
	clearCards   int           // how many cards you discard to clear it, or
	clearAttacks int           // how many attacks you discard
	stuck        bool          // nothing you do in a fight clears it

	// Only items have these.
	Gear    *Equipment
	deals   CardID // what its quick action puts in your hand
	step    Rank   // signed single-rank movement
	wide    bool   // a direct attack against several ranks at once
	Charges int    // how many uses it has, if it's more than one
}

// Choices are what a card can do, if you choose one of several.
type Choices struct {
	Find int // this many cards of your choice, from your draw pile
	Heal int
}

// Way is the choice you make.
type Way string

const (
	Find Way = "find"
	Heal Way = "heal"

	Absorb Way = "absorb" // take in a strike yourself, if you can
)

// Ways lists the choices a card gives you.
func (c Choices) Ways() []Way {
	var ways []Way
	for _, w := range []struct {
		way Way
		n   int
	}{{Find, c.Find}, {Heal, c.Heal}} {
		if w.n > 0 {
			ways = append(ways, w.way)
		}
	}
	return ways
}

// Describe says what a choice does.
func (c Choices) Describe(w Way) string {
	switch {
	case w == Heal:
		return fmt.Sprintf("heal %d health", c.Heal)
	case c.Find == 1:
		return "find 1 card in your draw pile"
	}
	return fmt.Sprintf("find %d cards in your draw pile", c.Find)
}

// Signs is the same, without words.
func (c Choices) Signs(w Way) Signs {
	if w == Heal {
		return Signs{{Means: SignHealing, N: c.Heal}}
	}
	return Signs{{Means: SignFinding, N: c.Find}}
}

// yours identifies ordinary permanent cards eligible for talent changes.
func (c CardKind) yours() bool {
	return !c.Item() && !c.Negative() && !c.Lasts && !c.Ground && !c.earned
}

// Item says whether this is equipment.
func (c CardKind) Item() bool { return c.Gear != nil }

// ClearedByDiscarding says whether giving up other cards is what clears it.
func (c CardKind) ClearedByDiscarding() bool { return c.clearCards+c.clearAttacks > 0 }

// spare has to be a good card you could play, or you could be rid of a bad one by throwing it
// away.
func (c CardKind) spare() bool { return c.Play != nil && !c.Catches() }

// Negative says whether this only gets in your way.
func (c CardKind) Negative() bool { return c.stuck || c.ClearedByDiscarding() }

// Calls says whether it's on everyone at once, so you don't aim it.
func (c CardKind) Calls() bool { return c.reach > 0 }

// Reach is how many ranks it reaches, if you don't aim it.
func (c CardKind) Reach() int { return c.reach }

// Shape is what sort of card it is, so that you can tell them apart at a glance.
type Shape string

const (
	Attack Shape = "attack"
	Defend Shape = "defend"
	Trick  Shape = "trick"
	Ground Shape = "ground"
	Storm  Shape = "storm" // something you call down, or leave in the line
	Junk   Shape = "junk"  // it only gets in your way
	Carry  Shape = "item"
)

// Shape is worked out from what the card does, so nothing has to say it.
func (c CardKind) Shape() Shape {
	for _, s := range []struct {
		is    bool
		shape Shape
	}{{c.Item(), Carry}, {c.Negative() || c.Catches(), Junk}, {c.Ground, Ground}, {c.Calls() || c.Sets(), Storm}, {c.hits, Attack}, {c.evades || c.guards, Defend}} {
		if s.is {
			return s.shape
		}
	}
	return Trick
}

// attack says whether this is you hitting an enemy yourself.
func (c CardKind) attack() bool {
	return (c.Targeted || c.wide) && !c.Item() && !c.Ground && !c.Sets() && !c.evades
}

// Kind looks up a card's definition.
func (id CardID) Kind() CardKind { return lookup(loaded.cards, id, "card") }

// Known says whether there's a card with this ID.
func (id CardID) Known() bool { _, ok := loaded.cards[id]; return ok }
