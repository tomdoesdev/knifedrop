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
	onReach []rowDeed   // you get to it
	tiers   []prizeTier // the reward shown at each danger, if it depends on that
	onPast  []rowDeed   // you're past it
	onClaim callback    // for a prize
	appears callback    // whether you could meet it yet, or nil if you always could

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

// DelvePlan is a dungeon made of cards.
type DelvePlan struct {
	ID, Name, Text string
	Keeper         DelveCardID
	Loot           Loot
	Levels         []DelveLevel
	Early          EarlyFights
	Fights         []FightKind // how tough some of them are
	Stacks         *StackPlan

	// These are its hooks. Each is told about the board, and can change it.
	onWin    callback // you win a fight
	onNotice callback // you reach a level of threat, or take it down a level with you

	debug bool
}

type DelveLevel struct {
	Meets []DelveCardID // who a hidden fight could be
	LedBy []DelveCardID // and a hidden elite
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

func (k DelveCardKind) fights() bool { return k.Kind == Monsters || k.Kind == KeeperCard }

// elite is someone who can teach you a class.
func (k DelveCardKind) elite() bool { return k.Elite || len(k.Classes) > 0 }

// ordinary is any other monster.
func (k DelveCardKind) ordinary() bool { return k.Kind == Monsters && !k.elite() }

// CanMeet is whether the test menu can take you straight there.
func (k DelveCardKind) CanMeet() bool { return k.Kind == Stopping || k.Kind == Monsters }

// dealable is whether it can be in a pile. That leaves out loot, the Keeper, and what's left of a summon.
func (k DelveCardKind) dealable() bool {
	return k.Kind == Monsters || k.Kind == Prize || k.Kind == Stopping || k.Kind == Happening && k.StandsFor == ""
}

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
	Band []EnemyID `json:"band,omitempty"` // the team, once you've seen it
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

// Worth is what treasure gives you.
type Worth struct{ Items, Collars int }

func (c *DelveCard) worth(cat *Catalog) Worth {
	k := c.kind(cat)
	return Worth{Items: k.Items.At(c.Level), Collars: k.Collars.At(c.Level)}
}

func shuffled[T any](luck *rand.Rand, list []T) {
	luck.Shuffle(len(list), func(i, j int) { list[i], list[j] = list[j], list[i] })
}

func pickOne[T any](luck *rand.Rand, from []T) T { return from[luck.IntN(len(from))] }
