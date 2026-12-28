package sim

import (
	"errors"
	"maps"
	"slices"
)

// These numbers are all for trying things out.
const (
	ThreatLevel = 20                         // threat between levels
	mostSeen    = FullThreat/ThreatLevel - 1 // threat levels before the Keeper comes
)

// Phase is what you're doing in the board.
type Phase string

const (
	Placing  Phase = "place"
	Walking  Phase = "walk"
	Choosing Phase = "choose" // a reward
	Routing  Phase = "map"    // choosing a path
)

// Delve is where you are in a dungeon made of cards. It's all plain data. Threat
// belongs to you, so noise in a fight counts too.
type Delve struct {
	Catalog *Catalog `json:"-"` // bound at creation or resume
	Stair   *Stair   `json:"stair,omitempty"`
	ID      string   `json:"id"`
	Level   int      `json:"level"` // from 1
	Round   int      `json:"round"`
	Phase   Phase    `json:"phase"`
	At      int      `json:"at"`             // which place you've reached, or -1
	Door    bool     `json:"door,omitempty"` // the Keeper's in the board, so this is the last round

	Row    []*DelveCard `json:"row"` // all slots while drafting, then only the committed route
	Hand   []*DelveCard `json:"hand"`
	Deck   []*DelveCard `json:"deck"`             // draw the first eligible card
	Resume Phase        `json:"resume,omitempty"` // after loot found while walking or at a map stop
	Found  []Found      `json:"found,omitempty"`

	Tired     bool      `json:"tired,omitempty"`     // no rest since the last fight
	Rested    bool      `json:"rested,omitempty"`    // you rested on the last step
	Victories []Victory `json:"victories,omitempty"` // fights won in this board

	Travel // where you are on this level's map

	SetOut  int            `json:"setOut,omitempty"`  // your health as you set off for the next stop
	Bought  map[string]int `json:"bought,omitempty"`  // how many of each offer you've taken this run
	Seen    int            `json:"seen"`              // threat levels you've reached
	Alert   int            `json:"alert,omitempty"`   // how many you'd reached as this round began, which is what monsters go by
	Collars int            `json:"collars,omitempty"` // how much weaker you've made the Keeper

	Made   int `json:"made"`
	Rolled int `json:"rolled"`
}

// DelveStart is which dungeon to start in. Everything after ID is for setting up
// exactly what you want, and only works together.
type DelveStart struct {
	Shape Board
	Links [][]int
	ID    string
	Exact bool

	Level int
	Row   []*DelveCard // one card per slot
	Hand  []*DelveCard
	Deck  []*DelveCard // the first is drawn first
	Path  []Stop       // every stop on the way to the stairs. Only its ID and its guard matter
}

var (
	ErrNoSuchCard    = errors.New("you don't have that card")
	ErrNoPlace       = errors.New("that isn't a place on the board")
	ErrNotNow        = errors.New("you can't do that now")
	ErrNoPath        = errors.New("there's no path there from here")
	ErrNothingToOpen = errors.New("there's nothing to open here")
)

// clone gives each save and resumed game its own board, down to the paths
// inside each stop. A caller can edit a snapshot before encoding it.
func (d *Delve) clone() *Delve {
	if d == nil {
		return nil
	}
	c := *d
	c.Stair = d.Stair.clone()
	for _, cards := range []*[]*DelveCard{&c.Row, &c.Hand, &c.Deck} {
		*cards = cloneCards(*cards)
	}
	c.Victories, c.Found = slices.Clone(d.Victories), project(d.Found, Found.clone)
	c.Visit, c.Bought = d.Visit.clone(), maps.Clone(d.Bought)
	c.Stops = slices.Clone(d.Stops)
	for i, stop := range c.Stops {
		c.Stops[i].Paths = slices.Clone(stop.Paths)
	}
	return &c
}

// Plan is what this dungeon is made of.
func (d *Delve) Plan() DelvePlan { return d.plan().copy() }

func (d *Delve) plan() DelvePlan {
	p, _ := d.Catalog.findDelve(d.ID)
	return p
}

func (d *Delve) newCard(id DelveCardID, level int) *DelveCard {
	d.Made++
	return &DelveCard{ID: id, Num: d.Made, Level: max(1, level)}
}

// descend goes down a level. The cards in your hand come too.
func (v *delver) descend() {
	d := v.Delve
	d.Level++
	d.Round, d.Phase, d.At = 0, Routing, -1
	d.Row = nil
	v.emit(Event{Kind: WentDown, Amount: d.Level})
	for _, id := range v.forget(atLevelEnd) {
		v.emit(Event{Kind: AuraEnded, Aura: id, Text: id.Kind(v.Catalog).Name})
	}
	for _, c := range d.Hand {
		v.happen(c.kind(v.Catalog).onDescend, c.Level, passing{from: c.kind(v.Catalog).Name, card: c})
	}
	d.Deck = nil
	d.addDungeonCards()
	for range d.Seen { // threat follows you down
		d.plan().onNotice(v)
	}
	shuffled(v.luck(), d.Deck)
	v.drawMap()
}

func (v *delver) grow(c *DelveCard) {
	if c.Level < TopLevel {
		c.Level++
		v.emit(Event{Kind: CardGrew, Name: c.kind(v.Catalog).Name, Amount: c.Level})
	}
}

// HoldCost is paid on commitment. Levels gained from threat are free.
func (cat *Catalog) HoldCost(c *DelveCard) int {
	return countIf(c.kind(cat).Kind == Monsters, 2*(c.Level-c.Free))
}

func (d *Delve) Holding() int {
	return sumOf(d.Hand, d.Catalog.HoldCost)
}

// addThreat is the only thing that changes your threat, and it only ever goes up.
func (v *delver) addThreat(n int) {
	was := v.Threat
	v.Threat = min(FullThreat, was+n)
	if v.Threat != was {
		v.emit(Event{Kind: ThreatChanged, Amount: v.Threat - was, Blocked: v.Threat})
	}
	v.heedThreat()
}

// heedThreat shuffles in the Keeper's cards for each new level of threat, once.
func (v *delver) heedThreat() {
	d := v.Delve
	v.Threat = min(v.Threat, FullThreat)
	for d.Seen < mostSeen && v.Threat >= (d.Seen+1)*ThreatLevel {
		d.Seen++
		d.plan().onNotice(v)
		shuffled(v.luck(), d.Deck)
		v.emit(Event{Kind: ThreatRose, Amount: d.Seen, Text: v.Catalog.Rouses(d.Seen)})
	}
}

// Each second alert tier raises the minimum monster level.
func leastLevel(seen int) int { return 1 + seen/2 }

// settle checks for the Keeper, who interrupts everything once threat is full.
func (v *delver) settle() bool {
	if v.outcome != Ongoing {
		return true
	}
	if v.Delve.Door || v.Threat < FullThreat || v.Delve.Phase == Choosing {
		return false
	}
	v.stairKeeper()
	return true
}

// Find looks up a visible copy by identity, even after a swap.
func (d *Delve) Find(num int) *DelveCard {
	card, _ := find(d.Shown(), func(c *DelveCard) bool { return c.Num == num })
	return card
}

// Shown lists the hand and all slots in display order.
func (d *Delve) Shown() []*DelveCard { return slices.Concat(d.Hand, d.Row) }
