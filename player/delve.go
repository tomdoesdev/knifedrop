package player

import (
	"fmt"

	"knifedrop/sim"
)

// Row is the row of cards, and everything around it, as you know it. You're never told what's in the
// deck, or what's in the treasure.
type Row struct {
	ID       string     `json:"id"`
	Name     string     `json:"name"`
	Level    int        `json:"level"`
	Levels   int        `json:"levels"`
	Round    int        `json:"round"`
	Phase    sim.Phase  `json:"phase"`
	At       int        `json:"at"`     // the place you've reached, from 1, or 0
	Wide     int        `json:"wide"`   // how many places there are on each floor
	Floors   int        `json:"floors"` // one above the next. A row only has one
	Places   []Spot     `json:"places"`
	Hand     []RowCard  `json:"hand"`
	Belt     []*RowCard `json:"belt"`  // nothing in an empty slot
	Offer    []RowCard  `json:"offer"` // for the deck
	Deck     int        `json:"deck"`  // how many are left
	Keeper   bool       `json:"keeper"`
	Waiting  int        `json:"waiting"` // monsters in your hand that would join the Keeper
	Map      Map        `json:"map"`
	Gold     int        `json:"gold"`
	Seen     int        `json:"seen"`   // threat levels you've reached
	NextAt   int        `json:"nextAt"` // the threat that reaches the next
	Next     string     `json:"next"`   // what that will do
	Holding  int        `json:"holding"`
	Advice   string     `json:"advice,omitempty"` // how to plan a row with terrain
	Bane     int        `json:"bane"`             // the chance of one in each empty place, in percent
	Boon     int        `json:"boon"`
	Fed      int        `json:"fed"`
	Collars  int        `json:"collars"`
	Ahead    Ahead      `json:"ahead"`
	Choosing bool       `json:"choosing"`
	NoWalk   string     `json:"noWalk"` // why you can't set off yet, or nothing if you can
}

// Map is this level's. You can see all of it from the start.
type Map struct {
	Stops   []Stop `json:"stops"`
	From    int    `json:"from"`    // the last stop you reached
	To      int    `json:"to"`      // the one you're on your way to, or 0
	Left    int    `json:"left"`    // rounds until you get there, with this one
	Shorter bool   `json:"shorter"` // the next path is, because you haven't rested here
}

type Stop struct {
	ID     sim.StopID `json:"id"`
	Name   string     `json:"name"`
	Column int        `json:"column"`
	Text   string     `json:"text"` // what it's for
	Way    string     `json:"way"`  // what it does to the rows that lead there
	Paths  []sim.Path `json:"paths"`
}

// Spot is one place in the row.
type Spot struct {
	Card   *RowCard     `json:"card"`
	Ground string       `json:"ground"` // what's in the background, if you leave it empty
	ID     sim.GroundID `json:"groundId"`
	Kind   string       `json:"kind"` // sim.Bane, sim.Boon, or nothing
	Text   string       `json:"text"`
	With   string       `json:"with"`  // what it's for, if you put the right thing there
	Under  string       `json:"under"` // what it's doing for the card that's there now
	Link   string       `json:"link"`  // how it's joined to the one before: "fight", "effect", or nothing
	Above  string       `json:"above"` // and to the one on the floor above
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
	Forced   bool            `json:"forced"` // the dungeon put it here, so you can't leave it out
	Given    bool            `json:"given"`
	Grows    string          `json:"grows"`
	Holding  int             `json:"holding"` // threat, if you still have it at the end of the round
	Uses     int             `json:"uses"`    // how many are left, or 0 if it only ever had one
	InFight  bool            `json:"inFight"` // you can use it in a fight too, if it's on your belt
	Tools    []RowCard       `json:"tools"`
	Pile     []RowCard       `json:"pile"`              // merged with it
	Fits     []int           `json:"fits"`              // places you could put it, from 1
	Reaches  [][]int         `json:"reaches,omitempty"` // with more than one floor, the places it could have something to do with, from each place
	CanBack  bool            `json:"canBack"`
	CanGive  bool            `json:"canGive"`
	Relief   int             `json:"relief"` // how much threat that takes away
	CanStrap bool            `json:"canBuckle"`
	Price    int             `json:"price"`  // threat, to take it when it's offered
	NoPick   string          `json:"noPick"` // why you can't take it, or nothing if you can. It's only for a card you're offered
}

// Ahead is what would happen if you walked the row now, apart from what the
// fights cost you.
type Ahead struct {
	Health int     `json:"health"`
	Threat int     `json:"threat"`
	Strain int     `json:"strain"`
	Gold   int     `json:"gold"`
	Items  int     `json:"items"`
	Left   int     `json:"left"`   // items you'd have no room for
	Keeper bool    `json:"keeper"` // threat fills up on the way
	Dies   bool    `json:"dies"`
	Fights []Clash `json:"fights"`
	Prizes []Prize `json:"prizes"`
}

// Prize is a guaranteed payout, separate from chance memories and loot.
type Prize struct {
	Place    int `json:"place"`
	Danger   int `json:"danger"`
	Memories int `json:"memories"`
}

type Clash struct {
	Danger int      `json:"danger,omitempty"`
	Tired  bool     `json:"tired,omitempty"`
	From   int      `json:"from"` // places, from 1
	Last   int      `json:"last"`
	Who    string   `json:"who"`
	Why    []string `json:"why"`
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
		ID: plan.ID, Name: plan.Name, Level: d.Level, Levels: len(plan.Levels), Round: d.Round, Phase: d.Phase, At: d.At + 1, Wide: plan.Board.Wide, Floors: plan.Board.Floors,
		Hand: list(d.Hand, card), Offer: list(d.Offer, card), Belt: list(d.Belt, func(c *sim.DelveCard) *RowCard { return maybe(r, c) }),
		Deck: len(d.Deck), Keeper: d.Door, Map: mapOf(d), Gold: d.Gold, Seen: d.Seen, NextAt: (d.Seen + 1) * sim.ThreatLevel, Next: sim.Rouses(d.Seen + 1),
		Holding: d.Holding(), Bane: bane, Boon: boon, Fed: d.Fed, Collars: d.Collars,
		Choosing: d.Phase == sim.Choosing,
		Ahead: Ahead{Health: a.Health, Threat: a.Threat, Strain: a.Strain, Gold: a.Gold, Items: a.Items, Left: a.Left, Keeper: a.Keeper, Dies: a.Dies,
			Fights: list(a.Clashes, showClash),
			Prizes: list(a.Prizes, func(p sim.Payout) Prize { return Prize{p.Place + 1, p.Danger, p.Memories} })},
	}
	v.Advice = advice(plan)
	if d.Phase == sim.Placing {
		v.NoWalk = why(r, sim.Command{Kind: sim.WalkOn})
	}
	for _, c := range d.Hand {
		if d.Door && c.Kind().Kind == sim.Monsters {
			v.Waiting++
		}
	}
	for i := range d.Row {
		v.Places = append(v.Places, spotOf(r, i, a))
	}
	return v
}

// advice is how to plan, where you build your own fights.
func advice(p sim.DelvePlan) string {
	switch {
	case !p.BuildFights:
		return ""
	case p.Board.Floors > 1:
		return "Terrain and prizes reach up and down too. Win a fight, and the terrain it touches grows. Leave a gap to rest."
	}
	return "Terrain affects both adjacent fights. Leave a gap to rest."
}

// showClash converts positions to the numbers players use in both clients.
func showClash(c sim.Clash) Clash {
	return Clash{From: c.From + 1, Last: c.Last + 1, Who: c.Names(), Why: append([]string{}, c.Why...), Danger: c.Danger, Tired: c.Tired}
}

func mapOf(d *sim.Delve) Map {
	m := Map{From: d.From, To: d.To, Left: d.Left, Shorter: d.Here().Rest && !d.Used && d.Phase == sim.Routing}
	for _, s := range d.Stops {
		m.Stops = append(m.Stops, stopOf(d, s))
	}
	here := m.Stops[d.From].Paths
	for i, p := range here {
		here[i].Rounds = d.Rounds(p)
	}
	return m
}

func stopOf(d *sim.Delve, s sim.Stop) Stop {
	k := s.Kind()
	v := Stop{ID: s.ID, Name: k.Name, Column: s.Column, Text: k.Text(d.Level), Way: k.Way(), Paths: append([]sim.Path{}, s.Paths...)}
	if d.Plan().BuildFights {
		v.Way = "" // these paths don't change fixtures or background odds
	}
	if k.Down && d.LastLevel() {
		v.Text = "The Keeper is waiting"
	}
	return v
}

func spotOf(r *sim.Run, i int, a sim.Ahead) Spot {
	s := Spot{Card: maybe(r, r.Delve.Row[i]), Link: a.Links[i], Above: a.Above[i]}
	if g := r.Delve.Grounds[i]; g != "" {
		s.ID, s.Ground, s.Kind, s.Text = g, g.Kind().Name, g.Kind().Kind, g.Kind().Text(r.Delve.Level)
		s.With, s.Under = g.Kind().With(r.Delve.Level), r.Delve.Under(i)
	}
	return s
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
		ID: c.ID, Num: c.Num, Name: c.Name(), Kind: k.Kind, Level: c.Level, Text: c.Text(), Who: append([]sim.EnemyID{}, c.Who()...), Nasty: k.Nasty, Fixed: c.Fixed, Forced: c.Forced, Given: c.Given, Grows: k.Grows,
		Uses: c.UsesLeft(), InFight: c.InFight() != "", Holding: sim.HoldCost(c), Tools: list(c.Tools, card), Pile: list(c.Pile, card), Fits: []int{},
		CanBack: can(sim.TakeBack), CanGive: can(sim.GiveUp), Relief: sim.GiveRelief(c), CanStrap: can(sim.Buckle), Price: sim.OfferPrice(c), NoPick: why(r, sim.Command{Kind: sim.PickCard, Num: c.Num}),
	}
	for i := range r.Delve.Row {
		if r.Check(sim.Command{Kind: sim.PlaceCard, Num: c.Num, Place: i + 1}) == nil {
			v.Fits = append(v.Fits, i+1)
		}
	}
	v.Reaches = reaches(r.Delve, c)
	if c.Forced { // you can't hold it, so it never gets the chance
		v.Grows = ""
	}
	return v
}

// reaches is only for a board. In a row, it's always the card on each side. A tool works
// on whatever it's on top of, so it doesn't reach anything.
func reaches(d *sim.Delve, c *sim.DelveCard) [][]int {
	if d.Plan().Board.Floors < 2 || c.Kind().Kind == sim.Tool {
		return nil
	}
	var all [][]int
	for i := range d.Row {
		all = append(all, d.Reach(c, i+1))
	}
	return all
}

// delveChoice describes something you can do in the row that isn't about one card.
func delveChoice(r *sim.Run, c sim.Command) (name, note string) {
	d := r.Delve
	switch {
	case c.Kind == sim.TakePath:
		return pathChoice(mapOf(d), c.Num)
	case c.Kind == sim.OpenUp:
		return "Open the " + d.Here().Name, d.Here().Text(d.Level)
	case d.Phase == sim.Placing:
		name, note = "Walk the row", "You can't change it after this, apart from using your belt"
	default:
		name, note = "Walk on", "To the next card in the row"
	}
	return name, note
}

// pathChoice is one way you could go, how long it takes, and why you might.
func pathChoice(m Map, to int) (name, note string) {
	stop := m.Stops[to]
	for _, p := range m.Stops[m.From].Paths {
		if p.To == to {
			name = fmt.Sprintf("%s, %s", stop.Name, Rounds(p.Rounds))
		}
	}
	note = stop.Text
	if stop.Way != "" {
		note += ". On the way: " + stop.Way
	}
	return name, note
}

// Rounds is how long a path is, in words.
func Rounds(n int) string {
	if n == 1 {
		return "1 round"
	}
	return fmt.Sprintf("%d rounds", n)
}
