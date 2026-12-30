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

// Phase is what you're doing in the dungeon.
type Phase string

const (
	Browsing    Phase = "stacks"
	Visiting    Phase = "visit"
	Approaching Phase = "keeper"
	Choosing    Phase = "choose" // a reward
)

// Delve is where you are in a dungeon made of cards. It's all plain data. Threat
// belongs to you, so noise in a fight counts too.
type Delve struct {
	Catalog *Catalog    `json:"-"` // bound at creation or resume
	Stacks  *StackState `json:"stacks"`
	ID      string      `json:"id"`
	Level   int         `json:"level"` // from 1
	Phase   Phase       `json:"phase"`
	Door    bool        `json:"door,omitempty"` // the Keeper's here, so this is the last fight

	Notices []*DelveCard `json:"notices,omitempty"` // monsters that the Keeper's sent, until you meet them
	Resume  Phase        `json:"resume,omitempty"`  // after loot
	Found   []Found      `json:"found,omitempty"`
	Visit   *Visit       `json:"visit,omitempty"` // what the stop you're at has for you

	Rested bool `json:"rested,omitempty"` // you rested since your last fight

	Fought int           `json:"fought,omitempty"` // ordinary fights you've won this run
	Led    []DelveCardID `json:"led,omitempty"`    // every elite you've met

	Bought  map[string]int `json:"bought,omitempty"`  // how many of each offer you've taken this run
	Seen    int            `json:"seen"`              // threat levels you've reached
	Collars int            `json:"collars,omitempty"` // how much weaker you've made the Keeper

	Made   int `json:"made"`
	Rolled int `json:"rolled"`
}

// DelveStart normally needs only an ID. A teaching scenario can supply what's on top of each pile.
type DelveStart struct {
	Piles [3][]*DelveCard
	ID    string
	Level int
}

// These are why a command can't be done.
var (
	ErrNotNow     = errors.New("you can't do that now")
	ErrNoSuchCard = errors.New("there's no such card")
)

// A snapshot owns every mutable card, reminder and visit. Encoders and
// forecasts can work with that snapshot independently of the live run.
func (d *Delve) clone() *Delve {
	if d == nil {
		return nil
	}
	c := *d
	c.Stacks = d.Stacks.clone()
	c.Notices = cloneCards(d.Notices)
	c.Found = project(d.Found, Found.clone)
	c.Visit, c.Bought = d.Visit.clone(), maps.Clone(d.Bought)
	c.Led = slices.Clone(d.Led)
	return &c
}

// Plan is what this dungeon is made of.
func (d *Delve) Plan() DelvePlan { return d.plan().copy() }

func (d *Delve) plan() DelvePlan {
	p, _ := d.Catalog.findDelve(d.ID)
	return p
}

func (d *Delve) level() DelveLevel { return d.plan().Levels[d.Level-1] }

func (d *Delve) LastLevel() bool { return d.Level == len(d.plan().Levels) }

func (d *Delve) newCard(id DelveCardID, level int) *DelveCard {
	d.Made++
	return &DelveCard{ID: id, Num: d.Made, Level: max(1, level)}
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

// heedThreat lets the Keeper notice each new level of threat, once.
func (v *delver) heedThreat() {
	d := v.Delve
	for d.Seen < mostSeen && v.Threat >= (d.Seen+1)*ThreatLevel {
		d.Seen++
		d.plan().onNotice(v)
		shuffled(v.luck(), d.Notices)
		v.emit(Event{Kind: ThreatRose, Amount: d.Seen, Text: v.Catalog.Rouses(d.Seen)})
	}
}

// Each second threat level raises the minimum monster level.
func leastLevel(seen int) int { return 1 + seen/2 }

// eliteLevel is how strong an elite is. They're always a level above the dungeon's other monsters,
// and rise as you go down.
func eliteLevel(level int) int { return min(TopLevel, level+1) }

// Find looks up a visible copy by identity, even after a swap.
func (d *Delve) Find(num int) *DelveCard {
	card, _ := find(d.Shown(), func(c *DelveCard) bool { return c.Num == num })
	return card
}

// Shown lists disclosed copies only, including a remembered second card.
func (d *Delve) Shown() []*DelveCard { return d.Stacks.knownCards() }
