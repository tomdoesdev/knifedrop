package sim

import (
	"cmp"
	"maps"
	"math/rand/v2"
	"slices"
)

// The dungeon is a row of cards. Each round, you set some out, and then walk past
// them from left to right. The monsters among them are fights.
//
//   - This file is what the cards are, and what's in each dungeon.
//   - delve.go is where you are, and the rounds and levels.
//   - delve_deal.go is what you're dealt, and what you find.
//   - delve_map.go is the map of a level, and the paths you take across it.
//   - delver.go is you in it, for everything that happens apart from the fights.
//   - delve_place.go is setting out the row.
//   - delve_walk.go is walking it, and what happens on the way.
//   - delve_row.go is what cards do to each other, and what's ahead of you.
//   - delve_trial.go is how terrain, danger and prizes work in The Trial.
//   - delve_board.go is for a dungeon with more than one floor, and what touches what.

type (
	DelveCardID string
	DelveKind   string
	GroundID    string
)

const (
	Terrain    DelveKind = "terrain"
	Prize      DelveKind = "prize"
	Monsters   DelveKind = "monster"
	KeeperCard DelveKind = "keeper"
	Obstacle   DelveKind = "obstacle"
	Treasure   DelveKind = "treasure"
	Room       DelveKind = "room"
	Happening  DelveKind = "event"
	Supply     DelveKind = "item"
	Tool       DelveKind = "tool" // goes on top of another card
)

var delveKinds = []DelveKind{Monsters, KeeperCard, Obstacle, Treasure, Room, Happening, Supply, Tool, Terrain, Prize}

const (
	Places     = 7 // in a row, unless a dungeon has its own board
	TopLevel   = 3 // the highest level a card can reach
	TopSize    = 5 // the biggest group of monsters there can be on one card
	MostMerged = 3

	Bane = "bane"
	Boon = "boon"

	growsByRound = "round"
	growsByLevel = "level"

	fire  = "fire"  // tags the rules look for
	water = "water" // which puts it out

	// These auras are given out by the rules, and not by a card.
	arrivingTired AuraID = "arriving_tired"
	emboldened    AuraID = "emboldened"
	wellFed       AuraID = "well_fed"
	collared      AuraID = "collared"
)

// Levels is a number for each level a card can reach.
type Levels [TopLevel]int

// At is the number for a level, counting from 1.
func (l Levels) At(level int) int { return l[max(1, min(level, TopLevel))-1] }

// DelveCardKind is what a card in the row is. docs/content.md explains each
// field.
type DelveCardKind struct {
	ID       DelveCardID
	Name     string
	Kind     DelveKind
	Tags     []string
	Grows    string // growsByRound, growsByLevel, or nothing
	Nasty    bool   // one of the Keeper's own
	Conducts bool   // the cards on each side of it affect each other too
	Becomes  DelveCardID
	Releases DelveCardID // the monsters that come out of it, unless you skip it
	Offers   []DelveCardID

	onReach []rowDeed // what it does to you, unless you skip it
	onPast  []rowDeed // and what happens once you're past it. For a tool, that's past the card it's on

	// What it's worth when the round ends.
	Gold, Items, Collars Levels
	Pays                 Levels // for a prize, the danger that earns 1, 2, and 3 memories
	StandsFor            CardID // what this was in a fight, if you can leave it standing

	beside  []nearby // what it does to the cards beside it
	forEach []nearby // and what it gets for each of them

	// Monsters.
	Enemies [][]EnemyID // who's there, for each size of group
	gains   [][]rowDeed // what each level after the first adds
	Merged  []string    // what two are called on top of each other, and then three

	// Tools.
	On      []string // kinds, tags, or IDs
	Many    bool
	whileOn []rowDeed // what it does for as long as it's on a card
	onFight []rowDeed // opening auras from a tool or adjacent terrain
	InFight []CardID  // what it is on your belt in a fight, for each level, or one for them all
}

// Pair is what two different kinds of monster do for each other.
type Pair struct {
	Name  string
	Cards []DelveCardID
	On    DelveCardID // which of them gets the aura
	Aura  AuraID
}

// GroundKind is something in the background of a place in the row. It does one thing
// if you leave the place empty, and another if you put the right card there.
type GroundKind struct {
	ID      GroundID
	Name    string
	Kind    string    // Bane or Boon
	onTread []rowDeed // if you leave the place empty
	onFight []rowDeed // if you fight there. It always puts cards in your deck
	Gold    Levels    // yours if you leave it empty, or added to any treasure there, for each level of the dungeon
}

// deck is the cards you'd have for a fight there.
func (g GroundKind) deck(level int) []CardID { return groundCards(g.yours(level)) }

func (g GroundKind) yours(level int) []AuraStack {
	var all []AuraStack
	for _, r := range g.onFight {
		all = append(all, AuraStack{r.aura, r.n.At(level)})
	}
	return all
}

// DelvePlan is a dungeon made of cards.
type DelvePlan struct {
	ID, Name, Text string
	Board          Board
	BuildFights    bool // you provide the terrain and need a gap to rest
	TerrainGrows   bool // when you win a fight it touches
	Keeper         DelveCardID
	Nasty          []DelveCardID // which cards threat adds. Listing one twice makes it likelier
	Pack           []DelveCardID // what you bring
	Finds          []DelveCardID // the tools you can find
	Levels         []DelveLevel
}

type DelveLevel struct {
	Deck     []DelveCardID
	Fixtures []DelveCardID // what can be fixed in the row
	Fixed    int           // how many are, each round
	Adds     []DelveCardID // the monsters you have to find a place for
	Added    int           // how many there are, each round, counting a guard or the Keeper
}

// Delves is every dungeon you can explore as a row of cards.
func Delves() []DelvePlan { return loaded.delves }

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

// standing is what something you left in the line becomes in the row.
func (c content) standing(id CardID) (DelveCardID, bool) {
	for _, k := range c.delveCards {
		if k.StandsFor == id {
			return k.ID, true
		}
	}
	return "", false
}

// Grounds is everything there could be in the background.
func Grounds() []GroundKind {
	return slices.SortedFunc(maps.Values(loaded.grounds), func(a, b GroundKind) int { return cmp.Compare(a.ID, b.ID) })
}

func (id DelveCardID) Kind() DelveCardKind { return lookup(loaded.delveCards, id, "delve card") }

func (id DelveCardID) Known() bool { _, ok := loaded.delveCards[id]; return ok }

func (id GroundID) Kind() GroundKind { return lookup(loaded.grounds, id, "delve ground") }

func (id GroundID) Known() bool { _, ok := loaded.grounds[id]; return ok }

func (k DelveCardKind) has(tag string) bool {
	return string(k.Kind) == tag || string(k.ID) == tag || slices.Contains(k.Tags, tag)
}

// matches is for neighbours. A Keeper is as much of a monster as any other.
func (k DelveCardKind) matches(who string) bool {
	return k.has(who) || who == string(Monsters) && k.fights()
}

// Bad says whether it's something you have to deal with.
func (k DelveCardKind) Bad() bool {
	return k.Kind == Monsters || k.Kind == Obstacle || k.Kind == Terrain
}

func (k DelveCardKind) fights() bool { return k.Kind == Monsters || k.Kind == KeeperCard }

// enemies is who's in a group of a size.
func (k DelveCardKind) enemies(size int) []EnemyID { return k.Enemies[min(size, len(k.Enemies))-1] }

// gained is everything monsters can do at a level.
func (k DelveCardKind) gained(level int) []rowDeed {
	return slices.Concat(k.gains[:min(level-1, len(k.gains))]...)
}

// power is how much of something a tool does while it's on a card.
func (k DelveCardKind) power(p power, level int) int {
	n := 0
	for _, r := range k.whileOn {
		if r.power == p {
			n += r.n.At(level)
		}
	}
	return n
}

// DelveCard is one card. They're always looked up by their number, because there
// could be two the same.
type DelveCard struct {
	ID    DelveCardID `json:"id"`
	Num   int         `json:"num"`
	Level int         `json:"level"`

	// Only for monsters.
	Size   int `json:"size,omitempty"`   // how big the group is, or 0 until you've drawn it
	Roused int `json:"roused,omitempty"` // the threat level that's already made it worse
	Free   int `json:"free,omitempty"`   // levels that came from threat, so holding it costs no more for them

	Fixed  bool         `json:"fixed,omitempty"`  // the dungeon's, so you can't move it
	Forced bool         `json:"forced,omitempty"` // the dungeon put it here. You can move it, but not leave it out
	Given  bool         `json:"given,omitempty"`  // face down, for the Keeper
	Quiet  bool         `json:"quiet,omitempty"`  // opened without a sound
	Own    int          `json:"own,omitempty"`    // its level without what's on it, if anything is
	Tools  []*DelveCard `json:"tools,omitempty"`
	Pile   []*DelveCard `json:"pile,omitempty"` // monsters merged with it

	Spent int  `json:"spent,omitempty"` // how many times you've used it, if it has several
	Slot  int  `json:"slot,omitempty"`  // where it goes on your belt, from 1, or 0 if it isn't from there
	Fresh bool `json:"fresh,omitempty"` // you've only just put it on your belt, so you can take it off again
}

func (c *DelveCard) Kind() DelveCardKind { return c.ID.Kind() }

// Name is what it's called now, which changes if there's more than one.
func (c *DelveCard) Name() string {
	if n := len(c.Pile); n > 0 {
		return c.Kind().Merged[n-1]
	}
	return c.Kind().Name
}

// Who is everyone you'd fight because of this card. There's only room in a fight for
// so many, however many you've merged.
func (c *DelveCard) Who() []EnemyID {
	k := c.Kind()
	if !k.fights() {
		return nil
	}
	var who []EnemyID
	for _, group := range append([]*DelveCard{c}, c.Pile...) {
		who = append(who, k.enemies(max(1, group.Size))...)
	}
	return who[:min(len(who), mostRanked)]
}

func (c *DelveCard) clone() *DelveCard {
	if c == nil {
		return nil
	}
	copied := *c
	copied.Tools, copied.Pile = cloneCards(c.Tools), cloneCards(c.Pile)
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

// power is how much of something the tools on a card do between them.
func (c *DelveCard) power(p power) int {
	n := 0
	for _, t := range c.Tools {
		n += t.Kind().power(p, t.Level)
	}
	return n
}

func (c *DelveCard) quiet() bool { return c.Quiet || c.power(hushing) > 0 }

// skipped is whether a tool gets you past an obstacle.
func (c *DelveCard) skipped() bool { return c.power(skipping) > 0 }

func shuffled[T any](luck *rand.Rand, list []T) {
	luck.Shuffle(len(list), func(i, j int) { list[i], list[j] = list[j], list[i] })
}

func pickOne[T any](luck *rand.Rand, from []T) T { return from[luck.IntN(len(from))] }
