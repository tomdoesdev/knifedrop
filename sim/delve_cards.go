package sim

import (
	"math/rand/v2"
	"slices"

	lua "github.com/yuin/gopher-lua"
)

type (
	DelveCardID string
	DelveKind   string
)

const (
	Prize      DelveKind = "prize"
	Monsters   DelveKind = "monster"
	KeeperCard DelveKind = "keeper"
	Treasure   DelveKind = "treasure"
	Happening  DelveKind = "event"
	Stopping   DelveKind = "stop" // every delve_stop is one of these
)

var delveKinds = []DelveKind{Monsters, KeeperCard, Treasure, Happening, Prize, Stopping}

const (
	TopLevel   = 3 // the highest level a card can reach
	keeperSize = 3
)

// Levels is a number for each level a card can reach.
type Levels [TopLevel]int

// At is the number for a level, counting from 1.
func (l Levels) At(level int) int { return l[max(1, min(level, TopLevel))-1] }

// DelveCardKind describes a board card. readDelveCard validates its Lua fields.
type DelveCardKind struct {
	FromRow int         // the lowest row it can be dealt on, or 0 for any
	Teams   [][]EnemyID // small encounter bands by alert tier
	ID      DelveCardID
	Name    string
	Art     string // the key for optional encounter art, independent of the rules ID
	Kind    DelveKind
	Hidden  bool // you find out who it is when you get there
	Elite   bool // a hidden one. Any other elite has classes
	Becomes DelveCardID
	Says    string   // what a function of its own does, because its text can't be written from that
	own     ownSigns // the same, in signs

	// What happens at each moment. These are the hooks a card has in Lua.
	onReach   []rowDeed   // you get to it
	onStack   []rowDeed   // replaces onReach if a grid-specific effect needs different rules
	tiers     []prizeTier // the reward shown at each single-fight danger
	onPast    []rowDeed   // you're past it
	onHeld    []rowDeed   // you finish the stair while holding it
	onDescend []rowDeed   // you go down a level, and it's still in your hand
	onClaim   callback    // for a prize when a fight supplies its danger
	appears   callback    // whether you could meet it yet, or nil if you always could

	// Immediate loot.
	Items, Collars Levels
	Classes        []ClassID // who an elite can teach you to be. Nobody else has any
	StandsFor      CardID    // what this was in a fight, if you can leave it standing

	onNextFight []rowDeed // what a surviving summon gives enemies next time

	// Monsters.
	KeeperTeam []EnemyID
	gains      [][]rowDeed // what each level after the first adds

	debug bool
}

// Pair is what two different kinds of monster do for each other.
type Pair struct {
	id    string // for errors
	Name  string
	Cards []DelveCardID
	On    DelveCardID // which of them gets the aura
	Gives AuraStack
}

// DelvePlan is a dungeon made of cards.
type DelvePlan struct {
	ID, Name, Text string
	Keeper         DelveCardID
	Loot           Loot
	Levels         []DelveLevel
	Early          EarlyFights
	Fights         []FightKind // how tough some of them are
	Stacks         *StackPlan  // nil on legacy stair scenarios

	// These are its hooks. Each is told about the board, and can change it.
	onWin    callback // you win a fight
	onNotice callback // you reach a level of threat, or take it down a level with you

	debug bool
}

type DelveLevel struct {
	Deck  []DelveCardID
	Meets []DelveCardID // who a hidden fight could be
	Grids GridPlan
}

// Delves is every dungeon you can explore. That leaves out the ones that are only for tests.
func (cat *Catalog) Delves() []DelvePlan {
	return collect(cat.delves, func(p DelvePlan) (DelvePlan, bool) { return p.copy(), !p.debug })
}

// IsKeeper answers the soundtrack's per-frame query without copying
// every dungeon, level and map into the renderer.
func (cat *Catalog) IsKeeper(id EnemyID) bool {
	return slices.ContainsFunc(cat.delves, func(d DelvePlan) bool { return !d.debug && d.Keeper == DelveCardID(id) })
}

// FindDelve looks up a dungeon by its ID.
func (cat *Catalog) FindDelve(id string) (DelvePlan, bool) {
	p, ok := cat.findDelve(id)
	return p.copy(), ok
}

func (cat *Catalog) findDelve(id string) (DelvePlan, bool) {
	return find(cat.delves, func(p DelvePlan) bool { return p.ID == id })
}

// DelveCards is every card there is, in order of its ID.
func (cat *Catalog) DelveCards() []DelveCardKind {
	return project(every(cat.delveCards), func(id DelveCardID) DelveCardKind { return id.Kind(cat) })
}

// standing is what something you left in the line becomes in the board.
func (c content) standing(id CardID) (DelveCardID, bool) {
	kind, ok := c.standingCards[id]
	return kind, ok
}

func (id DelveCardID) kind(cat *Catalog) DelveCardKind {
	return lookup(cat.delveCards, id, "delve card")
}

func (id DelveCardID) Known(cat *Catalog) bool { _, ok := cat.delveCards[id]; return ok }

// Appears is whether you could meet it, at a level of threat.
func (k DelveCardKind) Appears(seen int) bool {
	return k.appears == nil || lua.LVAsBool(k.appears(seen))
}

// GrowsWhenHeld and GrowsByLevel are when a card in your hand gets better, or worse.
func (k DelveCardKind) GrowsWhenHeld() bool { return doing(k.onHeld, growing) }
func (k DelveCardKind) GrowsByLevel() bool  { return doing(k.onDescend, growing) }

func (k DelveCardKind) fights() bool { return k.Kind == Monsters || k.Kind == KeeperCard }

// gained is everything monsters can do at a level.
func (k DelveCardKind) gained(level int) []rowDeed {
	return slices.Concat(k.gains[:min(level-1, len(k.gains))]...)
}

// DelveCard is one card. They're always looked up by their number, because there
// could be two the same.
type DelveCard struct {
	ID    DelveCardID `json:"id"`
	Was   DelveCardID `json:"was,omitempty"` // the hidden card it was, until you got there
	Num   int         `json:"num"`
	Level int         `json:"level"`

	// Only for monsters.
	Band []EnemyID `json:"band,omitempty"` // the team for this deal
	Free int       `json:"free,omitempty"` // levels that came from threat, so holding it costs no more for them

	Fixed bool `json:"fixed,omitempty"` // the dungeon's, so you can't move it
}

func (c *DelveCard) kind(cat *Catalog) DelveCardKind { return c.ID.kind(cat) }

func (c *DelveCard) Name(cat *Catalog) string {
	return c.kind(cat).Name
}

// Who returns the team fixed at deal time, including exact scenario overrides.
func (c *DelveCard) Who(cat *Catalog) []EnemyID {
	if !c.kind(cat).fights() {
		return nil
	}
	if len(c.Band) > 0 {
		return c.Band
	}
	k := c.kind(cat)
	if k.Hidden {
		return nil
	}
	if k.Kind == KeeperCard {
		return slices.Clone(k.KeeperTeam)
	}
	return slices.Clone(k.Teams[0])
}

func (c *DelveCard) clone() *DelveCard {
	if c == nil {
		return nil
	}
	copied := *c
	copied.Band = slices.Clone(c.Band)
	return &copied
}

func cloneCards(cards []*DelveCard) []*DelveCard {
	if cards == nil {
		return nil
	}
	all := make([]*DelveCard, len(cards))
	for i, c := range cards {
		all[i] = c.clone()
	}
	return all
}

func shuffled[T any](luck *rand.Rand, list []T) {
	luck.Shuffle(len(list), func(i, j int) { list[i], list[j] = list[j], list[i] })
}

func pickOne[T any](luck *rand.Rand, from []T) T { return from[luck.IntN(len(from))] }
