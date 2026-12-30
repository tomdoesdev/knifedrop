package player

import (
	"slices"

	"knifedrop/sim"
)

// Row is the board, and everything around it, as you know it. You're never told what's in the
// deck, or what's in the treasure.
type Row struct {
	Stacks *Stacks    `json:"stacks,omitempty"`
	Stair  *Stair     `json:"stair,omitempty"`
	ID     string     `json:"id"`
	Name   string     `json:"name"`
	Level  int        `json:"level"`
	Levels int        `json:"levels"`
	Round  int        `json:"round"`
	Phase  sim.Phase  `json:"phase"`
	At     int        `json:"at"`     // the place you've reached, from 1, or 0
	Wide   int        `json:"wide"`   // how many places there are on each floor
	Floors int        `json:"floors"` // one above the next
	Places []Spot     `json:"places"`
	Hand   []RowCard  `json:"hand"`
	Found  []DeckCard `json:"found"` // offered for the permanent deck
	Picks  int        `json:"picks"` // how many of those you can still take

	FoundFragments []Fragment `json:"foundFragments"`  // offered instead of cards
	Decline        int        `json:"decline"`         // memories you'd get for taking none of them
	Rerolls        int        `json:"rerolls"`         // how many more times you can ask for others
	Of             []string   `json:"of"`              // the classes they're from
	Visit          *Visit     `json:"visit,omitempty"` // what the stop you're at has for you

	Deck     int    `json:"deck"` // how many are left
	Keeper   bool   `json:"keeper"`
	Waiting  int    `json:"waiting"` // monsters in your hand that would join the Keeper
	Grids    []Grid `json:"grids"`   // every grid on this level. You're on the one that Round says, from 1
	Seen     int    `json:"seen"`    // threat levels you've reached
	NextAt   int    `json:"nextAt"`  // the threat that reaches the next
	Next     string `json:"next"`    // what that will do
	Holding  int    `json:"holding"`
	Advice   string `json:"advice"` // how to plan a board
	Collars  int    `json:"collars"`
	Ahead    Ahead  `json:"ahead"`
	Choosing bool   `json:"choosing"`
	NoWalk   string `json:"noWalk"` // why you can't set off yet, or nothing if you can
}

// Grid is one of this level's. You can see what each of them ends with from the start.
type Grid struct {
	Ends []RowCard `json:"ends"`
	Out  string    `json:"out,omitempty"` // "Stairs" or "Keeper", at the end of the last one
}

// Names is everything at the end of it, in the order you'd get there.
func (g Grid) Names() []string {
	names := list(g.Ends, func(c RowCard) string { return c.Name })
	if g.Out != "" {
		names = append(names, g.Out)
	}
	return names
}

// Spot is one place on the board.
type Spot struct {
	Card *RowCard `json:"card"`
}

type RowCard struct {
	Summary string          `json:"summary"` // main effect, with full rules in Text
	ID      sim.DelveCardID `json:"id"`
	Num     int             `json:"num"`
	Name    string          `json:"name"`
	Kind    sim.DelveKind   `json:"kind"`
	Level   int             `json:"level"`
	Text    string          `json:"text"`
	Signs   []sim.Signs     `json:"signs"`
	Who     []sim.EnemyID   `json:"who"` // you'd fight
	Fixed   bool            `json:"fixed"`
	Hidden  bool            `json:"hidden"` // you don't know who it is yet
	Elite   bool            `json:"elite"`
	Grows   string          `json:"grows"`   // each "round" or "level" that you hold it
	Holding int             `json:"holding"` // threat, if you still have it at the end of the round
}

// Ahead is what would happen if you walked the board now, apart from what the
// fights cost you.
type Ahead struct {
	Route  []sim.Passage `json:"route,omitempty"`
	Health int           `json:"health"`
	Threat int           `json:"threat"`
	Items  int           `json:"items"`
	Keeper bool          `json:"keeper"` // threat fills up on the way, or as the round ends
	Dies   bool          `json:"dies"`
	Fights []Clash       `json:"fights"`
	Prizes []Prize       `json:"prizes"`

	Memories int `json:"memories"` // that it would bring back

	Unknown bool `json:"unknown,omitempty"` // a rule is broken, so nothing else here means anything
}

// Prize is what you'd get for one, but never exactly what's in it.
type Prize struct {
	Place  int      `json:"place"`
	Name   string   `json:"name"`
	Danger int      `json:"danger"`
	Gives  []string `json:"gives"` // nothing, if it doesn't touch any fights
}

type Clash struct {
	Team   []sim.EnemyID `json:"team,omitempty"`
	Danger int           `json:"danger,omitempty"`
	Rested bool          `json:"rested,omitempty"`
	Hidden bool          `json:"hidden,omitempty"` // you don't know who some of them are yet
	From   int           `json:"from"`             // places, from 1
	Last   int           `json:"last"`
	Who    string        `json:"who"`
	Why    []string      `json:"why"`
}

func rowOf(r *sim.Run) *Row {
	d := r.Delve
	if d == nil {
		return nil
	}
	plan := d.Plan()

	v := &Row{
		ID: plan.ID, Name: plan.Name, Level: d.Level, Levels: len(plan.Levels), Round: d.Round, Phase: d.Phase, At: d.At + 1,
		Hand: list(d.Hand, display{d.Catalog}.rowCard), Found: []DeckCard{}, FoundFragments: []Fragment{}, Of: []string{}, Visit: visitOf(r),
		Keeper: d.Door, Seen: d.Seen, NextAt: (d.Seen + 1) * sim.ThreatLevel, Next: d.Catalog.Rouses(d.Seen + 1), Collars: d.Collars,
	}
	switch d.Phase {
	case sim.Choosing:
		v.choose(r, d.Found[0])
	}
	if d.Stacks != nil {
		v.showStacks(r, plan.Stacks)
		return v
	}
	v.Deck, v.Grids, v.Holding, v.Ahead = len(d.Deck), gridsOf(d), d.Holding(), aheadOf(r.Ahead())
	if d.Door {
		v.Waiting = len(slices.DeleteFunc(slices.Clone(d.Hand), func(c *sim.DelveCard) bool { return c.Kind(d.Catalog).Kind != sim.Monsters }))
	}
	v.showStair(r)
	return v
}

func (v *Row) choose(r *sim.Run, f sim.Found) {
	v.Choosing, v.Picks, v.Decline, v.Rerolls = true, f.Picks, f.Decline, f.Again
	v.Found, v.FoundFragments = list(f.Cards, func(id sim.CardID) DeckCard { return foundCard(r, id) }), list(f.Fragments, display{r.Catalog}.fragmentOf)
	v.Of = list(f.Of, func(id sim.ClassID) string { return id.Kind(r.Catalog).Name })
}

// foundCard is a preview of a card reward.
func foundCard(r *sim.Run, id sim.CardID) DeckCard {
	c := display{r.Catalog}.cardWith(id, 1)
	if c.Item {
		c.Copies = copiesOf(r, id)
	}
	return c
}

func aheadOf(a sim.Ahead) Ahead {
	return Ahead{
		Route: a.Route, Health: a.Health, Threat: a.Threat, Items: a.Items, Keeper: a.Keeper, Dies: a.Dies,
		Memories: a.Memories, Fights: list(a.Clashes, showClash),
		Prizes: list(a.Prizes, func(p sim.Payout) Prize {
			return Prize{p.Place + 1, p.Name, p.Danger, append([]string{}, p.Gives...)}
		}),
	}
}

// showClash converts positions to the numbers players use.
func showClash(c sim.Clash) Clash {
	v := Clash{Team: list(c.Enemies, func(e sim.Enemy) sim.EnemyID { return e.ID }), From: c.From + 1, Last: c.Last + 1, Who: c.Names(), Why: append([]string{}, c.Why...), Danger: c.Danger, Rested: c.Rested, Hidden: c.Hidden}
	return v
}

func gridsOf(d *sim.Delve) []Grid {
	all := make([]Grid, len(d.Grids))
	for i := range all {
		all[i].Ends = list(d.Coming(i), display{d.Catalog}.rowCard)
	}
	if n := len(all); n > 0 {
		all[n-1].Out = "Stairs"
		if d.LastLevel() {
			all[n-1].Out = "Keeper"
		}
	}
	return all
}

func (d display) maybe(c *sim.DelveCard) *RowCard {
	if c == nil {
		return nil
	}
	v := d.rowCard(c)
	return &v
}

func (d display) rowCard(c *sim.DelveCard) RowCard {
	k := c.Kind(d.Catalog)
	return RowCard{
		ID: c.ID, Num: c.Num, Name: c.Name(d.Catalog), Kind: k.Kind, Level: c.Level, Text: c.Text(d.Catalog), Summary: c.Summary(d.Catalog), Signs: linesOf(c.Signs(d.Catalog)), Who: append([]sim.EnemyID{}, c.Who(d.Catalog)...), Fixed: c.Fixed, Hidden: k.Hidden, Elite: k.Elite || len(k.Classes) > 0, Grows: growsEach(k),
		Holding: d.HoldCost(c)}
}

// growsEach is how often a card gets better or worse while you hold it.
func growsEach(k sim.DelveCardKind) string {
	switch {
	case k.GrowsWhenHeld():
		return "round"
	case k.GrowsByLevel():
		return "level"
	}
	return ""
}

// delveChoice describes something you can do on the board that isn't about one card.
func delveChoice(r *sim.Run, c sim.Command) (name, note string) {
	switch c.Kind {
	case sim.FaceKeeper:
		return "Fight", "Face the Keeper with your current equipment"
	case sim.LeaveStop:
		return leaveChoice(r.Delve)
	case sim.Reroll:
		return "Look for others", "Swap these memory fragments for different ones. You can only do this once"
	case sim.UndoPick:
		return "Undo", "Take back your last pick, and any change it made to your hand"
	case sim.CommitLine:
		return "Walk the stair", "You can't change your route after this. You gain the threat shown"
	}
	if v := r.Delve.Visit; v != nil {
		return "Leave the " + v.Stop.Kind(r.Catalog).Name, "You can't come back"
	}
	return "Walk on", "Go to the next fight, or the next choice you need to make"
}
