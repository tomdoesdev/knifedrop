package sim

import (
	"cmp"
	"maps"
	"math/rand/v2"
	"slices"

	lua "github.com/yuin/gopher-lua"
)

// The dungeon is a board of cards. Each round, you set some out, and then walk past
// them, a floor at a time. The monsters among them are fights.
//
//   - This file is what the cards are, and what's in each dungeon.
//   - delve.go is where you are, and the rounds and levels.
//   - delve_deal.go is what you're dealt, and what you find.
//   - delve_map.go is the map of a level, and the paths you take across it.
//   - delver.go is you in it, for everything that happens apart from the fights.
//   - delve_place.go is setting out the board.
//   - delve_walk.go is walking it, and what happens on the way.
//   - delve_row.go is what cards do to each other, and what's ahead of you.
//   - delve_board.go is the shape of the board, and what touches what.
//   - delve_events.go is gambles, and whoever looks after a card for you.
//   - delve_danger.go is how dangerous a fight is, and what prizes pay for that.
//   - delve_challenges.go is what terrain dares you to do, and how it judges you.
//   - delve_unknown.go is unknown memories, and the cards you can find in them.
//
// The code still says "row" for all the places on the board, in the order you walk them.

type (
	DelveCardID string
	DelveKind   string
)

const (
	Terrain    DelveKind = "terrain"
	Prize      DelveKind = "prize"
	Monsters   DelveKind = "monster"
	KeeperCard DelveKind = "keeper"
	Treasure   DelveKind = "treasure"
	Happening  DelveKind = "event"
)

var delveKinds = []DelveKind{Monsters, KeeperCard, Treasure, Happening, Terrain, Prize}

const (
	TopLevel   = 3 // the highest level a card can reach
	TopSize    = 3 // the biggest group of monsters there can be on one card
	smallest   = 3 // how many are in a group of size 1. Each size after adds one more
	MostMerged = 3
)

// Levels is a number for each level a card can reach.
type Levels [TopLevel]int

// At is the number for a level, counting from 1.
func (l Levels) At(level int) int { return l[max(1, min(level, TopLevel))-1] }

// DelveCardKind describes a board card. readDelveCard validates its Lua fields.
type DelveCardKind struct {
	Opens   DelveKind   // optional restriction on the next row when dealing links
	Teams   [][]EnemyID // small encounter bands by alert tier
	ID      DelveCardID
	Name    string
	Kind    DelveKind
	Tags    []string
	Becomes DelveCardID
	Says    string   // what a function of its own does, because its text can't be written from that
	own     ownSigns // the same, in signs

	// What happens at each moment. These are the hooks a card has in Lua.
	onReach   []rowDeed  // you get to it
	onPast    []rowDeed  // you're past it
	onHeld    []rowDeed  // a round ends, and it's still in your hand
	onDescend []rowDeed  // you go down a level, and it's still in your hand
	onWon     []rowDeed  // you win a fight it touches
	onGiven   []rowDeed  // a round ends, and it's looking after a card. It happens to that card
	onClaim   callback   // for a prize, when the round ends
	appears   callback   // whether you could meet it yet, or nil if you always could
	Challenge *Challenge // for terrain, if it dares you to do anything
	Gamble    *Gamble    // for an event, if it could go well or badly

	// What it's worth when the round ends.
	Items, Collars Levels
	Classes        []ClassID // who an elite can teach you to be. Nobody else has any
	StandsFor      CardID    // what this was in a fight, if you can leave it standing

	beside  []nearby // what it does to the cards beside it
	forEach []nearby // and what it gets for each of them

	// Monsters.
	Bands  [][]EnemyID // who might be there. A group is the first few of one of these
	gains  [][]rowDeed // what each level after the first adds
	Merged []string    // what two are called on top of each other, and then three

	debug   bool
	onFight []rowDeed // opening auras from adjacent terrain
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
	Finds          []CardID // equipment rewards
	Levels         []DelveLevel

	// These are its hooks. Each is told about the board, and can change it.
	onWin    callback // you win a fight
	onNotice callback // you reach a level of threat, or take it down a level with you

	debug bool
}

type DelveLevel struct {
	Deck []DelveCardID
	Map  MapPlan
}

// Delves is every dungeon you can explore. That leaves out the ones that are only for tests.
func Delves() []DelvePlan {
	return slices.DeleteFunc(slices.Clone(loaded.delves), func(p DelvePlan) bool { return p.debug })
}

// FindDelve looks up a dungeon by its ID.
func FindDelve(id string) (DelvePlan, bool) {
	i := slices.IndexFunc(loaded.delves, func(p DelvePlan) bool { return p.ID == id })
	if i < 0 {
		return DelvePlan{}, false
	}
	return loaded.delves[i], true
}

// DelveCards is every card there is, in order of its ID.
func DelveCards() []DelveCardKind {
	return slices.SortedFunc(maps.Values(loaded.delveCards), func(a, b DelveCardKind) int { return cmp.Compare(a.ID, b.ID) })
}

// standing is what something you left in the line becomes in the board.
func (c content) standing(id CardID) (DelveCardID, bool) {
	for _, k := range c.delveCards {
		if k.StandsFor == id {
			return k.ID, true
		}
	}
	return "", false
}

func (id DelveCardID) Kind() DelveCardKind { return lookup(loaded.delveCards, id, "delve card") }

func (id DelveCardID) Known() bool { _, ok := loaded.delveCards[id]; return ok }

func (k DelveCardKind) has(tag string) bool {
	return string(k.Kind) == tag || string(k.ID) == tag || slices.Contains(k.Tags, tag)
}

// Bad says whether it's something you have to deal with.
func (k DelveCardKind) Bad() bool { return k.Kind == Monsters || k.Kind == Terrain }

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
	Num   int         `json:"num"`
	Level int         `json:"level"`

	// Only for monsters.
	Band []EnemyID `json:"band,omitempty"` // the team for this deal
	Free int       `json:"free,omitempty"` // levels that came from threat, so holding it costs no more for them

	Fixed bool `json:"fixed,omitempty"` // the dungeon's, so you can't move it
}

func (c *DelveCard) Kind() DelveCardKind { return c.ID.Kind() }

func (c *DelveCard) Name() string {
	return c.Kind().Name
}

// Who returns the team fixed at deal time, including exact scenario overrides.
func (c *DelveCard) Who() []EnemyID {
	if !c.Kind().fights() {
		return nil
	}
	if len(c.Band) > 0 {
		return c.Band
	}
	k := c.Kind()
	if k.Kind == KeeperCard {
		return k.Bands[0]
	}
	return k.Teams[0]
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
