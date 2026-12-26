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
	Tool       DelveKind = "tool" // goes on top of another card
)

var delveKinds = []DelveKind{Monsters, KeeperCard, Treasure, Happening, Tool, Terrain, Prize}

const (
	TopLevel   = 3 // the highest level a card can reach
	TopSize    = 3 // the biggest group of monsters there can be on one card
	smallest   = 3 // how many are in a group of size 1. Each size after adds one more
	MostMerged = 3

	// These auras are given out by the rules, and not by a card.
	arrivingTired AuraID = "arriving_tired"
	caughtBreath  AuraID = "caught_breath"
	fierce        AuraID = "fierce"
	vulnerability AuraID = "vulnerability"
)

// Levels is a number for each level a card can reach.
type Levels [TopLevel]int

// At is the number for a level, counting from 1.
func (l Levels) At(level int) int { return l[max(1, min(level, TopLevel))-1] }

// DelveCardKind is what a card in the board is. docs/content.md explains each
// field.
type DelveCardKind struct {
	ID      DelveCardID
	Name    string
	Kind    DelveKind
	Tags    []string
	Becomes DelveCardID
	Says    string   // what a function of its own does, because its text can't be written from that
	own     ownSigns // the same, in signs

	// What happens at each moment. These are the hooks a card has in Lua.
	onReach   []rowDeed // you get to it
	onPast    []rowDeed // you're past it. For a tool, that's past the card it's on
	onHeld    []rowDeed // a round ends, and it's still in your hand
	onDescend []rowDeed // you go down a level, and it's still in your hand
	onWon     []rowDeed // you win a fight it touches
	onGiven   []rowDeed // a round ends, and it's looking after a card. It happens to that card
	onClaim   callback  // for a prize, when the round ends
	appears   callback  // whether you could meet it yet, or nil if you always could
	fits      callback  // whether another of the same tool fits on a card, or nil if only one ever does

	room      Room       // for a Keeper
	Challenge *Challenge // for terrain, if it dares you to do anything
	Gamble    *Gamble    // for an event, if it could go well or badly

	// What it's worth when the round ends.
	Items, Collars Levels
	StandsFor      CardID // what this was in a fight, if you can leave it standing

	beside  []nearby // what it does to the cards beside it
	forEach []nearby // and what it gets for each of them

	// Monsters.
	Bands  [][]EnemyID // who might be there. A group is the first few of one of these
	gains  [][]rowDeed // what each level after the first adds
	Merged []string    // what two are called on top of each other, and then three

	// Tools.
	On      []string  // kinds, tags, or IDs
	whileOn []rowDeed // what it does for as long as it's on a card
	onFight []rowDeed // opening auras from a tool or adjacent terrain
	InFight []CardID  // what it is on your belt in a fight, for each level, or one for them all
}

// Pair is what two different kinds of monster do for each other.
type Pair struct {
	Name  string
	Cards []DelveCardID
	On    DelveCardID // which of them gets the aura
	Gives AuraStack
}

// DelvePlan is a dungeon made of cards.
type DelvePlan struct {
	ID, Name, Text string
	Keeper         DelveCardID
	Finds          []DelveCardID // the tools you can find
	Levels         []DelveLevel

	// These are its hooks. Each is told about the board, and can change it.
	onRound  callback // a round starts, or the Keeper comes
	onWin    callback // you win a fight
	onNotice callback // you reach a level of threat, or take it down a level with you
}

type DelveLevel struct{ Deck []DelveCardID }

// Delves is every dungeon you can explore as a board.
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

// matches is for neighbours. A Keeper is as much of a monster as any other.
func (k DelveCardKind) matches(who string) bool {
	return k.has(who) || who == string(Monsters) && k.fights()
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

// raises is how many levels a tool adds to the card it's on.
func (k DelveCardKind) raises(level int) int {
	n := 0
	for _, r := range k.whileOn {
		n += r.n.At(level)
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
	Size   int       `json:"size,omitempty"`   // how big the group is, or 0 until you've drawn it
	Band   []EnemyID `json:"band,omitempty"`   // who's in it, and who'd join if it got bigger
	Roused int       `json:"roused,omitempty"` // the threat level that's already made it worse
	Free   int       `json:"free,omitempty"`   // levels that came from threat, so holding it costs no more for them

	Fixed  bool         `json:"fixed,omitempty"`  // the dungeon's, so you can't move it
	Forced bool         `json:"forced,omitempty"` // the dungeon put it here. You can move it, but not leave it out
	Floor  int          `json:"floor,omitempty"`  // the only floor it can be on, from 1, or 0 if it can go anywhere
	Own    int          `json:"own,omitempty"`    // its level without what's on it, if anything is
	Tools  []*DelveCard `json:"tools,omitempty"`
	Pile   []*DelveCard `json:"pile,omitempty"`  // monsters merged with it
	Given  *DelveCard   `json:"given,omitempty"` // a card it's looking after for you
	Tried  bool         `json:"tried,omitempty"` // you've taken this gamble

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
	if !c.Kind().fights() {
		return nil
	}
	var who []EnemyID
	for _, group := range append([]*DelveCard{c}, c.Pile...) {
		who = append(who, group.band()...)
	}
	return who[:min(len(who), mostRanked)]
}

// band is who's in this one group. Until it's been drawn, or for the Keeper, that's whoever's
// listed first.
func (c *DelveCard) band() []EnemyID {
	all := c.Band
	if all == nil {
		all = c.Kind().Bands[0]
	}
	return all[:min(len(all), smallest-1+max(1, c.Size))]
}

func (c *DelveCard) clone() *DelveCard {
	if c == nil {
		return nil
	}
	copied := *c
	copied.Tools, copied.Pile, copied.Given = cloneCards(c.Tools), cloneCards(c.Pile), c.Given.clone()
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

// raised is how many levels the tools on a card add to it.
func (c *DelveCard) raised() int {
	n := 0
	for _, t := range c.Tools {
		n += t.Kind().raises(t.Level)
	}
	return n
}

func shuffled[T any](luck *rand.Rand, list []T) {
	luck.Shuffle(len(list), func(i, j int) { list[i], list[j] = list[j], list[i] })
}

func pickOne[T any](luck *rand.Rand, from []T) T { return from[luck.IntN(len(from))] }
