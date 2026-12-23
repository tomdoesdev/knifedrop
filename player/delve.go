package player

import (
	"fmt"

	"knifedrop/sim"
)

// Row is a dungeon made of cards, as you know it. You're never told what's in the
// deck, or what's in the treasure.
type Row struct {
	ID       string     `json:"id"`
	Name     string     `json:"name"`
	Level    int        `json:"level"`
	Levels   int        `json:"levels"`
	Round    int        `json:"round"`
	Phase    sim.Phase  `json:"phase"`
	At       int        `json:"at"` // the place you've reached, from 1, or 0
	Places   []Spot     `json:"places"`
	Hand     []RowCard  `json:"hand"`
	Belt     []*RowCard `json:"belt"`  // nothing in an empty slot
	Offer    []RowCard  `json:"offer"` // for the deck
	Deck     int        `json:"deck"`  // how many are left
	Keeper   bool       `json:"keeper"`
	Waiting  int        `json:"waiting"` // monsters in your hand that would join the Keeper
	Pieces   int        `json:"pieces"`
	HasKey   bool       `json:"hasKey"`
	Gold     int        `json:"gold"`
	Seen     int        `json:"seen"`   // threat levels you've reached
	NextAt   int        `json:"nextAt"` // the threat that reaches the next
	Holding  int        `json:"holding"`
	Bane     int        `json:"bane"` // the chance of one in each empty place, in percent
	Boon     int        `json:"boon"`
	Fed      int        `json:"fed"`
	Collars  int        `json:"collars"`
	Ahead    Ahead      `json:"ahead"`
	CanWalk  bool       `json:"canWalk"`
	Choosing bool       `json:"choosing"`
}

// Spot is one place in the row.
type Spot struct {
	Card   *RowCard     `json:"card"`
	Ground string       `json:"ground"` // what's in the background, if you leave it empty
	ID     sim.GroundID `json:"groundId"`
	Kind   string       `json:"kind"` // sim.Bane, sim.Boon, or nothing
	Text   string       `json:"text"`
	Link   string       `json:"link"` // how it's joined to the one before: "fight", "effect", or nothing
}

type RowCard struct {
	ID       sim.DelveCardID `json:"id"`
	Num      int             `json:"num"`
	Name     string          `json:"name"`
	Kind     sim.DelveKind   `json:"kind"`
	Level    int             `json:"level"`
	Text     string          `json:"text"`
	Who      []sim.EnemyID   `json:"who"` // you'd fight
	Nasty    bool            `json:"nasty"`
	Fixed    bool            `json:"fixed"`
	Given    bool            `json:"given"`
	Grows    string          `json:"grows"`
	Holding  int             `json:"holding"` // threat, if you still have it at the end of the round
	Tools    []RowCard       `json:"tools"`
	Pile     []RowCard       `json:"pile"` // merged with it
	Fits     []int           `json:"fits"` // places you could put it, from 1
	CanBack  bool            `json:"canBack"`
	CanGive  bool            `json:"canGive"`
	Relief   int             `json:"relief"` // how much threat that takes away
	CanStrap bool            `json:"canBuckle"`
	Price    int             `json:"price"` // threat, to add it to the deck
}

// Ahead is what would happen if you walked the row now, apart from what the
// fights cost you.
type Ahead struct {
	Health int     `json:"health"`
	Threat int     `json:"threat"`
	Strain int     `json:"strain"`
	Gold   int     `json:"gold"`
	Items  int     `json:"items"`
	Keeper bool    `json:"keeper"` // threat fills up on the way
	Dies   bool    `json:"dies"`
	Fights []Clash `json:"fights"`
}

type Clash struct {
	From int      `json:"from"` // places, from 1
	Last int      `json:"last"`
	Who  string   `json:"who"`
	Why  []string `json:"why"`
}

func rowOf(r *sim.Run) *Row {
	d := r.Delve
	if d == nil {
		return nil
	}
	plan, a := d.Plan(), r.Ahead()
	bane, boon := d.Odds()
	card := func(c *sim.DelveCard) RowCard { return rowCard(r, c) }
	v := &Row{
		ID: plan.ID, Name: plan.Name, Level: d.Level, Levels: len(plan.Levels), Round: d.Round, Phase: d.Phase, At: d.At + 1,
		Hand: list(d.Hand, card), Offer: list(d.Offer, card), Belt: list(d.Belt, func(c *sim.DelveCard) *RowCard { return maybe(r, c) }),
		Deck: len(d.Deck), Keeper: d.Door, Pieces: d.Fragments, HasKey: d.HasKey, Gold: d.Gold, Seen: d.Seen, NextAt: (d.Seen + 1) * sim.ThreatLevel,
		Holding: d.Holding(), Bane: bane, Boon: boon, Fed: d.Fed, Collars: d.Collars,
		CanWalk: r.Check(sim.Command{Kind: sim.WalkOn}) == nil, Choosing: d.Phase == sim.Choosing,
		Ahead: Ahead{Health: a.Health, Threat: a.Threat, Strain: a.Strain, Gold: a.Gold, Items: a.Items, Keeper: a.Keeper, Dies: a.Dies,
			Fights: list(a.Clashes, func(c sim.Clash) Clash { return Clash{c.From + 1, c.Last + 1, c.Names(), append([]string{}, c.Why...)} })},
	}
	for _, c := range d.Hand {
		if d.Door && c.Kind().Kind == sim.Monsters {
			v.Waiting++
		}
	}
	for i, c := range d.Row {
		s := Spot{Card: maybe(r, c), Link: a.Links[i]}
		if g := d.Grounds[i]; g != "" {
			s.ID, s.Ground, s.Kind, s.Text = g, g.Kind().Name, g.Kind().Kind, g.Kind().Text(d.Level)
		}
		v.Places = append(v.Places, s)
	}
	return v
}

func maybe(r *sim.Run, c *sim.DelveCard) *RowCard {
	if c == nil {
		return nil
	}
	v := rowCard(r, c)
	return &v
}

func rowCard(r *sim.Run, c *sim.DelveCard) RowCard {
	k := c.Kind()
	card := func(c *sim.DelveCard) RowCard { return rowCard(r, c) }
	can := func(kind sim.CommandKind) bool { return r.Check(sim.Command{Kind: kind, Num: c.Num}) == nil }
	v := RowCard{
		ID: c.ID, Num: c.Num, Name: c.Name(), Kind: k.Kind, Level: c.Level, Text: c.Text(), Who: append([]sim.EnemyID{}, c.Who()...), Nasty: k.Nasty, Fixed: c.Fixed, Given: c.Given, Grows: k.Grows,
		Holding: sim.HoldCost(c), Tools: list(c.Tools, card), Pile: list(c.Pile, card), Fits: []int{},
		CanBack: can(sim.TakeBack), CanGive: can(sim.GiveUp), Relief: sim.GiveRelief(c), CanStrap: can(sim.Buckle), Price: sim.OfferPrice(c),
	}
	for i := range sim.Places {
		if r.Check(sim.Command{Kind: sim.PlaceCard, Num: c.Num, Place: i + 1}) == nil {
			v.Fits = append(v.Fits, i+1)
		}
	}
	return v
}

// delveChoice describes something you can do in the row that isn't about one card.
func delveChoice(r *sim.Run, c sim.Command) (name, note string) {
	d := r.Delve
	switch {
	case c.Kind == sim.GoDown:
		return fmt.Sprintf("Go down to level %d", d.Level+1), "The cards in your hand come too"
	case d.Phase == sim.Placing:
		return "Walk the row", "You can't change it after this, apart from using your belt"
	}
	return "Walk on", "To the next card in the row"
}

// delveEnding is how a run through the row went, once it's over.
func delveEnding(r *sim.Run) string {
	d := r.Delve
	switch {
	case r.Outcome == sim.Won && d.Level < len(d.Plan().Levels):
		return fmt.Sprintf("You beat the Keeper on level %d, long before you were ready. That's a miracle! You leave with %d health and %d gold.", d.Level, r.Health, d.Gold)
	case r.Outcome == sim.Won:
		return fmt.Sprintf("You beat the Keeper, with %d health left and %d gold.", r.Health, d.Gold)
	case d.Door:
		return fmt.Sprintf("The Keeper beat you, on level %d.", d.Level)
	}
	return fmt.Sprintf("You died on level %d, in round %d.", d.Level, d.Round)
}
