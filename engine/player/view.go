// Package player contains the information a client may show. No private piles or random streams travel with a view.
package player

import (
	"knifedrop/engine/internal/model"
	"knifedrop/internal/fit"
)

type ID = model.ID
type Decision = model.Decision
type Shape = fit.Shape
type Cell = fit.Cell
type Place = model.Place

// Item is one owned piece of gear. Its place names no container while it's
// in the backpack. Turns holds its shape each way round, from its own top left.
type Item struct {
	ID                    ID
	Name, Text, Art, Kind string
	Turns                 []Shape
	Place                 Place
}

// Cells are the parts of its container that the item covers.
func (i Item) Cells() Shape { return i.Turns[i.Place.Turn].At(i.Place.X, i.Place.Y) }

// A Container is somewhere to put gear. A slot is one cell and holds anything
// of the right kind. Without any containers, all gear works.
type Container struct {
	Key, Name     string
	Slot          bool
	Columns, Rows int
	Cells         Shape
}

// Tool is one visible exploration item. Its ID distinguishes copies
// even when their icons and effects match. An empty slot has ID zero.
type Tool struct {
	ID                 ID
	Name, Text, Art    string
	Remaining, Charges int
}

// Inventory is the window that a class uses, and what it has to show.
type Inventory struct {
	Class, Window string
	Containers    []Container
}

type Merge struct {
	Left, Right ID
	Name, Text  string
	NoRoom      bool // the result would go in the backpack
}

// View contains only disclosed facts, with no references into writable
// storage. In particular neither draw order nor a seed reaches the client.
type View struct {
	Threat, MaxThreat                        int
	NextDanger                               string
	Merges                                   []Merge
	Coins                                    int
	Title, LastEnemy                         string
	Gear                                     []Item
	Containers                               []Container
	Inventory                                string // the window that shows the containers
	Belt                                     []Tool
	Heal                                     int
	Active                                   Room
	Below                                    [3]Room
	Offers                                   []Card
	Number                                   int
	Decision                                 Decision
	Name, Art, Chapter, Hall                 string
	HP, MaxHP, Wins, Phase, Phases, Upgrades int
	Stacks                                   [3]Room
	Deck                                     []Card
	Combat                                   *Combat
}

// Container is empty if nothing has that key.
func (v View) Container(key string) Container {
	for _, box := range v.Containers {
		if box.Key == key {
			return box
		}
	}
	return Container{}
}

func (v View) Item(id ID) Item {
	for _, item := range v.Gear {
		if item.ID == id {
			return item
		}
	}
	return Item{}
}

// Displaced is the item that a legal move would swap out. Items in the backpack are
// never in each other's way.
func (v View) Displaced(c model.Command) (Item, bool) {
	item := v.Item(c.Source)
	if item.ID == 0 || c.Place.Container == "" {
		return Item{}, false
	}
	item.Place = c.Place
	for _, other := range v.Gear {
		if other.ID != c.Source && v.collide(item, other) {
			return other, true
		}
	}
	return Item{}, false
}

// A slot holds one item, so anything already there is in the way.
func (v View) collide(a, b Item) bool {
	if a.Place.Container != b.Place.Container {
		return false
	}
	return v.Container(a.Place.Container).Slot || a.Cells().Overlaps(b.Cells())
}

type Room struct {
	MaxCost              int
	Danger               string
	Price                int
	Text, Prize, Benefit string
	Details              string // what the conditions in the benefit do
	ID                   ID
	Kind, Name           string
	Team                 []string
	Count                int
	NoRoom               bool // its gear would go in the backpack
}

// A Condition is an aura that players can see. No turns means that it has no
// time limit.
type Condition struct {
	ID            ID
	Name          string
	Turns, Stacks int
	Harmful       bool
	Effects       []string
}

// A die in the borrow chooser keeps its own identity and inherent faces
// after its result is spent. Temporary marks only appear on active rolls.
type Die struct {
	ID       ID
	Name     string
	Faces    [6]Roll
	Effects  []string    // what it does, and how far along that is
	Explains []Condition // what each condition it gives does
	// Why you have no roll of it to spend. It's neither if you still have one,
	// or if the die joined after your turn and is waiting for the next.
	Spent, Resting bool
}

type Ability struct {
	Name, Text, Hint, Action, Cost, Refresh string
	Remaining, Charges                      int
}

type Combat struct {
	Ability                    Ability
	LoanOpen                   bool
	Owned                      []Die // yours after the fight too, so you can borrow them
	Pool                       []Die // every die in this fight, even if you've spent it
	Auras                      []Condition
	NextDice                   int
	Hand                       []Card
	Foes                       []Enemy
	Rolls                      []Roll
	Turn, Block, Draw, Discard int
	Lasting                    int // block that stays until damage uses it up
	Gone                       int // cards that won’t come back in this fight
}

type Card struct {
	Explains                      []Condition // what each condition on it does
	EffectSigns                   []string
	Effects                       []string
	Delay                         int
	Interrupt, Dispel             bool
	Charged, RankBonus            int
	Enchant                       string
	Ranks, BonusRanks             []int
	Upgrades                      []Card
	ID                            ID
	Name, Art, Cost, Mark, MarkID string
	Damage, Block, Bonus          int
	ExtraDice, ThenBlock          int
	Reveals                       int // cards to keep one of
	Stays, Starts, Once           bool
	Hits                          int  // how often an attack hits
	Everyone                      bool // it attacks every enemy that it can reach
}

type Enemy struct {
	ProtectedRank                                 int
	Guarding                                      ID
	GuardTurns, Protection                        int
	Parts                                         []Plan      // what its move does, in order
	Explains                                      []Condition // what its move would give
	Attack                                        bool        // even one that something has reduced to nothing
	Preventable, Removable, Releases, Steady      bool
	ID                                            ID
	Name, Art, Intent                             string
	HP, MaxHP, Due, Damage, Break, Block, Lasting int // Damage is every hit together
	Effects                                       []string
	Auras                                         []Condition
}

// A Plan is one part of a move that an enemy prepares.
type Plan struct {
	Sign, Text string
	Ends       string // how to be rid of what it leaves behind, if it does
	Harm       bool   // it's aimed at you
	Hits       []int  // the size of each hit, before block
	Amount     int    // health that you'd lose without being attacked
	Rank       int    // the one place that it's for
	Protection int    // the percentage that a guard takes away
}

type Roll struct {
	// Value after the class action, if this roll is eligible. Zero otherwise.
	AbilityValue int
	ID, Die      ID
	Face, Value  int
	Faces        [6]int
	// MarkID identifies the current enchantment for artwork. Mark is
	// its player-facing name, which can change independently.
	MarkID, Mark string
}

type Event struct {
	Parts          Sum
	Parent         int // one-based public step causing a reaction, or zero for the command
	Kind           string
	Source, Target ID
	Amount         int
	Name           string // the aura that someone got or lost, or the move that begins
}

type Step struct {
	Event
	Then View
}

// Outcome is what one enemy would go through. Later is from the end of your
// turn to the start of the next, so it's too late to stop the enemy's move.
// A loss below zero is health gained.
type Outcome struct {
	ID                 ID
	Loss, Later, Delay int
	Kill, Falls        bool // dies from the play, or later
	Break, Interrupted bool
}

// Loss, Kill and the rest are about the target. Foes has everyone, in order.
// Incoming is the health the player would lose by ending the turn afterward.
// Uncertain leaves Incoming open. Open means that a roll could change it.
type Forecast struct {
	// Service forecasts disclose only the outcome of the current offer.
	// No newly exposed room or hidden order crosses this boundary.
	Coins, HP, MaxHP, Threat       int
	Released                       [model.MaxFoes]ID // one slot per defending rank, zero if its link stays
	Delay                          int
	Interrupted, UnknownTarget     bool
	Loss, Incoming                 int
	Kill, Lethal, Uncertain, Break bool
	Open                           bool
	Foes                           [model.MaxFoes]Outcome
}

// Foe gives the outcome for one enemy, and an empty one for anyone else.
func (f Forecast) Foe(id ID) Outcome {
	for _, o := range f.Foes {
		if o.ID == id {
			return o
		}
	}
	return Outcome{}
}
