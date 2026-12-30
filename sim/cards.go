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

	Found bool `json:"found,omitempty"` // you got it on the way, and didn't start with it

	Spent   int  `json:"spent,omitempty"` // how many times an item has been used, this combat
	fresh   bool // you were handed it once your turn was over, so you still have it next turn
	Given   bool `json:"given,omitempty"` // you were handed it in the middle of a fight, so it's a bonus card until the end
	Extra   bool `json:"-"`               // another card drew it, so it's a bonus card for as long as you hold it
	expires bool // a discount that ends even if retained
	Cheaper int  `json:"-"` // how much less it costs until then
	Charge  int  `json:"-"` // from dice you've put towards it. It stays on this copy until you play it, or the fight ends
}

// afterHolding is the same card once it's left your hand, and back to normal.
func (c Card) afterHolding() Card {
	c.Extra, c.Cheaper, c.fresh, c.expires = false, 0, false, false
	return c
}

// Bonus says whether a card is on top of what you'd usually hold. It doesn't count towards how
// many cards you can hold, but it can't pay for anything, or get you any breath, either.
func (c Card) Bonus(cat *Catalog) bool { return c.Given || c.Extra || c.Fleeting(cat) }

// Spare says whether you can discard it when you choose to.
func (c Card) Spare(cat *Catalog) bool { return !c.Bonus(cat) && c.kind(cat).spare() }

// UsesLeft is how many more times you could use an item this fight.
func (c Card) UsesLeft(cat *Catalog) int { return c.kind(cat).Charges - c.Spent }

// Name reads just the label for piles that display many copies together.
func (c Card) Name(cat *Catalog) string { return c.kind(cat).Name }

// Shape lets playback use the upgraded copy's fallback animation without
// copying its whole definition on each swing.
func (c Card) Shape(cat *Catalog) Shape { return c.kind(cat).Shape() }

// kind is what this copy does, with its stars, and what its memory fragment gives it.
func (c Card) kind(cat *Catalog) CardKind { return c.of(cat, c.ID) }

func (c Card) String() string { return string(c.ID) }

func idsOf(cards []Card) []CardID {
	return project(cards, func(c Card) CardID { return c.ID })
}

// The rules name these themselves. Everything else is only in assets/content/.
const (
	Strain CardID = "strain" // what overexerting puts in your deck until the fight ends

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
	Acts        []Act                       // the same, for adding up what it's worth. acts.go explains them
	Cost        int                         // exertion
	Sockets     []Socket                    // what it costs in dice instead, one for each. dice.go explains them
	Charge      int                         // or how much the dice have to add up to
	OnlyRanks   []Rank                      // the only ones it can be aimed at, or nil for all of them
	canTarget   func(*Fight, Rank) bool     // whether it can be aimed at whoever's there, or nil for anyone
	Range       []Rank                      // where it's super effective, or nil. super.go explains it
	Super       string                      // what else it does there
	Role        CombatRole                  // optional override for rules and card filters
	Keywords    []Keyword                   // keywords.go explains them
	Targeted    bool                        // needs an enemy to aim at
	Play        func(f *Fight, target Rank) // nil if it can't be played

	enchants *Deed // it enchants a die you choose. enchanting.go explains it
	bends    *Deed // it changes dice you choose. bending.go explains it

	dynamic bool // conditional amounts need a trial instead of a static budget
	timed   bool // only Blinds someone for this turn. dodging.go explains it
	passes  bool // requires the player to move past the front rank
	swaps   bool // exchanging places alone does not count as an attack
	draws   bool
	hits    bool // does damage
	guards  bool // blocks, or makes you harder to hit
	reach   int  // how many ranks it reaches at once, or 0 if you aim it
	Loud    bool // adds threat when played
	Lasts   bool // stays in your deck from fight to fight, until you use it up or rest it off
	Choose  Choices

	// Cards you can put in the line have one of these. placed.go explains them.
	strikes, stands *blow

	handed bool              // something puts it in your hand
	debug  bool              // it's only for testing, so there's no way to get it
	Class  ClassID           // whose card it is, so you can be offered it, or nothing if it isn't anyone's
	taught bool              // a class starts with it
	suits  func(*Person) int // nil outside the memory pool, zero when ineligible
	earned bool              // you only get it from a chain, for the rest of the turn. chains.go explains them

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
	deals   CardID // what using it puts in your hand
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

// yours identifies ordinary permanent cards that could be in your deck.
func (c CardKind) yours() bool {
	return !c.Item() && !c.Negative() && !c.Lasts && !c.earned
}

// Item says whether this is equipment.
func (c CardKind) Item() bool { return c.Gear != nil }

// ClearedByDiscarding says whether giving up other cards is what clears it.
func (c CardKind) ClearedByDiscarding() bool { return c.clearCards+c.clearAttacks > 0 }

// spare has to be a good card you could play, or you could be rid of a bad one by throwing it
// away.
func (c CardKind) spare() bool { return c.Play != nil }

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
	Storm  Shape = "storm" // something you call down, or leave in the line
	Junk   Shape = "junk"  // it only gets in your way
	Carry  Shape = "item"
)

// Shape chooses a single frame. Cards with both roles use the attack frame.
func (c CardKind) Shape() Shape {
	for _, s := range []struct {
		is    bool
		shape Shape
	}{
		{c.Item(), Carry}, {c.Negative(), Junk}, {c.Calls() || c.Sets(), Storm},
		{c.Role.includes(Offensive), Attack}, {c.Role == Defensive, Defend}, {c.Role == Neutral, Trick},
		{c.hits, Attack}, {c.timed || c.guards, Defend},
	} {
		if s.is {
			return s.shape
		}
	}
	return Trick
}

// attack controls attack bonuses and reactions. Existing targeted tricks
// still count as attacks, but exchanging positions alone is neutral.
func (c CardKind) attack() bool {
	if c.Role != "" {
		return c.Role.includes(Offensive)
	}
	return (c.Targeted || c.wide) && !c.Item() && !c.Sets() && (c.hits || !c.timed && !c.swaps)
}

// Kind looks up a card's definition.
func (id CardID) kind(cat *Catalog) CardKind { return lookup(cat.cards, id, "card") }

// Known says whether there's a card with this ID.
func (id CardID) Known(cat *Catalog) bool { _, ok := cat.cards[id]; return ok }

// cardNames is a list of cards, for the player.
func cardNames(ids []CardID, cards map[CardID]CardKind) string {
	return together(project(ids, func(id CardID) string { return cards[id].Name }))
}
