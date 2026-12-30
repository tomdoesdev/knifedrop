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
)

// Delve is where you are in a dungeon made of cards. It's all plain data. Threat
// belongs to you, so noise in a fight counts too.
type Delve struct {
	Catalog *Catalog    `json:"-"` // bound at creation or resume
	Stacks  *StackState `json:"stacks,omitempty"`
	Stair   *Stair      `json:"stair,omitempty"`
	ID      string      `json:"id"`
	Level   int         `json:"level"` // from 1
	Round   int         `json:"round"`
	Phase   Phase       `json:"phase"`
	At      int         `json:"at"`             // which place you've reached, or -1
	Door    bool        `json:"door,omitempty"` // the Keeper's in the board, so this is the last round

	Row    []*DelveCard `json:"row"` // all slots while drafting, with nil for an empty one, then only the committed route
	Hand   []*DelveCard `json:"hand"`
	Deck   []*DelveCard `json:"deck"`             // draw the first eligible card
	Resume Phase        `json:"resume,omitempty"` // after loot
	Found  []Found      `json:"found,omitempty"`

	Rested    bool      `json:"rested,omitempty"`    // you rested on the last step
	Victories []Victory `json:"victories,omitempty"` // fights won in this board

	Travel // the grids on this level, and the stop you're at

	Fought int           `json:"fought,omitempty"` // ordinary fights you've won this run
	Led    []DelveCardID `json:"led,omitempty"`    // every elite you've met

	SetOut  int            `json:"setOut,omitempty"`  // your health as you set off
	Bought  map[string]int `json:"bought,omitempty"`  // how many of each offer you've taken this run
	Seen    int            `json:"seen"`              // threat levels you've reached
	Alert   int            `json:"alert,omitempty"`   // how many you'd reached as this round began, which is what monsters go by
	Collars int            `json:"collars,omitempty"` // how much weaker you've made the Keeper

	Made   int `json:"made"`
	Rolled int `json:"rolled"`
}

// DelveStart normally needs only an ID. A teaching scenario can supply
// three pile prefixes, or an explicit board for older stair scenarios.
type DelveStart struct {
	Piles [3][]*DelveCard
	Shape Board
	Links [][]int
	ID    string
	Exact bool

	Level int
	Row   []*DelveCard // one card per slot
	Hand  []*DelveCard
	Deck  []*DelveCard // the first is drawn first
	Grids []Grid       // from this one to the end of the level
}

var (
	ErrNoSuchCard = errors.New("you don't have that card")
	ErrNoPlace    = errors.New("that isn't a place on the board")
	ErrNotNow     = errors.New("you can't do that now")
	ErrNoPath     = errors.New("there's no path there from here")
	ErrAnchored   = errors.New("you can't take that card into your hand")
)

// A snapshot owns every mutable card, reminder and visit. Encoders and
// forecasts can work with that snapshot independently of the live run.
func (d *Delve) clone() *Delve {
	if d == nil {
		return nil
	}
	c := *d
	c.Stair = d.Stair.clone()
	c.Stacks = d.Stacks.clone()
	for _, cards := range []*[]*DelveCard{&c.Row, &c.Hand, &c.Deck} {
		*cards = cloneCards(*cards)
	}
	c.Victories, c.Found = slices.Clone(d.Victories), project(d.Found, Found.clone)
	c.Visit, c.Bought = d.Visit.clone(), maps.Clone(d.Bought)
	c.Led = slices.Clone(d.Led)
	c.Grids = slices.Clone(d.Grids)
	for i, g := range c.Grids {
		c.Grids[i].Ends = slices.Clone(g.Ends)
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

// descend goes down a level, and deals its first grid. The cards in your hand come too.
func (v *delver) descend() {
	d := v.Delve
	d.Level++
	d.Round, d.At = 0, -1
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
	d.layOut()
	v.nextGrid()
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

// raiseThreat is the only thing that changes your threat, and it only ever goes up. It returns how much it went up by.
func (p *Person) raiseThreat(n int) int {
	was := p.Threat
	p.Threat = max(was, min(FullThreat, was+n))
	return p.Threat - was
}

func (v *delver) addThreat(n int) {
	if n = v.raiseThreat(n); n > 0 {
		v.emit(Event{Kind: ThreatChanged, Amount: n, Blocked: v.Threat})
	}
	v.heedThreat()
}

// heedThreat shuffles in the Keeper's cards for each new level of threat, once.
func (v *delver) heedThreat() {
	d := v.Delve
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
	if v.Delve.Stacks != nil {
		v.settleStacks()
		return true
	}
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

// Shown lists disclosed copies only, including a remembered second card.
func (d *Delve) Shown() []*DelveCard {
	if d.Stacks != nil {
		return d.Stacks.knownCards()
	}
	return slices.Concat(d.Hand, dealt(d.Row))
}
