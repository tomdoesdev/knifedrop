// Package player contains the information a client may show. No private piles or random streams travel with a view.
package player

import (
	"knifedrop/engine/internal/model"
)

type ID = model.ID
type Decision = model.Decision
type Item struct {
	ID         ID
	Name, Text string
}

// Tool is one visible exploration item. Its ID distinguishes copies
// even when their icons and effects match. An empty slot has ID zero.
type Tool struct {
	ID                 ID
	Name, Text, Art    string
	Remaining, Charges int
}

type Merge struct {
	Left, Right ID
	Name, Text  string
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

type Room struct {
	MaxCost              int
	Danger               string
	Price                int
	Text, Prize, Benefit string
	ID                   ID
	Kind, Name           string
	Team                 []string
	Count                int
}

type Condition struct {
	ID            ID
	Name          string
	Turns, Stacks int
}

// A die in the borrow chooser keeps its own identity and inherent faces
// after its result is spent. Temporary marks only appear on active rolls.
type Die struct {
	ID    ID
	Name  string
	Faces [6]Roll
}

type Ability struct {
	Name, Text, Hint, Action, Cost, Refresh string
	Remaining, Charges                      int
}

type Combat struct {
	Ability                    Ability
	LoanOpen                   bool
	Owned                      []Die
	Auras                      []Condition
	NextDice                   int
	Hand                       []Card
	Foes                       []Enemy
	Rolls                      []Roll
	Turn, Block, Draw, Discard int
}

type Card struct {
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
	Reveals                       bool
}

type Enemy struct {
	ProtectedRank                                              int
	Guarding                                                   ID
	GuardTurns, Protection, GuardRank, PlannedProtection, Heal int
	Summon                                                     string
	Preventable, Removable, Releases                           bool
	ID                                                         ID
	Name, Art, Intent                                          string
	HP, MaxHP, Due, Damage, Break                              int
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
}

type Step struct {
	Event
	Then View
}

// Loss is health lost by the target. Incoming is the health the player
// would lose by ending the turn afterward. Uncertain leaves Incoming open.
type Forecast struct {
	// Service forecasts disclose only the outcome of the current offer.
	// No newly exposed room or hidden order crosses this boundary.
	Coins, HP, MaxHP, Threat       int
	Released                       [6]ID // one slot per defending rank, zero if its link stays
	Delay                          int
	Interrupted, UnknownTarget     bool
	Loss, Incoming                 int
	Kill, Lethal, Uncertain, Break bool
}
