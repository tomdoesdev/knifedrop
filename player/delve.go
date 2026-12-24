package player

import (
	"fmt"
	"slices"

	"knifedrop/sim"
)

// Row is the board, and everything around it, as you know it. You're never told what's in the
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
	Floors   int        `json:"floors"` // one above the next
	Places   []Spot     `json:"places"`
	Hand     []RowCard  `json:"hand"`
	Belt     []*RowCard `json:"belt"`  // nothing in an empty slot
	Found    []DeckCard `json:"found"` // in an unknown memory, for your own deck
	Picks    int        `json:"picks"` // how many of those you can still take
	Deck     int        `json:"deck"`  // how many are left
	Keeper   bool       `json:"keeper"`
	Waiting  int        `json:"waiting"` // monsters in your hand that would join the Keeper
	Map      Map        `json:"map"`
	Gold     int        `json:"gold"`
	Seen     int        `json:"seen"`   // threat levels you've reached
	NextAt   int        `json:"nextAt"` // the threat that reaches the next
	Next     string     `json:"next"`   // what that will do
	Holding  int        `json:"holding"`
	Advice   string     `json:"advice"` // how to plan a board
	Fed      int        `json:"fed"`
	Collars  int        `json:"collars"`
	Ahead    Ahead      `json:"ahead"`
	Choosing bool       `json:"choosing"`
	NoWalk   string     `json:"noWalk"` // why you can't set off yet, or nothing if you can

	Challenges []Challenge `json:"challenges"` // that the fight you're in counts towards
}

// Challenge is what a piece of terrain dares you to do.
type Challenge struct {
	Name string `json:"name"`
	Text string `json:"text"`
	Kept bool   `json:"kept"` // if the fight ended now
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
	Paths  []sim.Path `json:"paths"`
}

// Spot is one place on the board.
type Spot struct {
	Card  *RowCard `json:"card"`
	Rest  string   `json:"rest"`  // what you get for leaving it empty, if you'd rest there just before a fight
	Link  string   `json:"link"`  // how it's joined to the one before: "fight", "effect", or nothing
	Above string   `json:"above"` // and to the one on the floor above
}

type RowCard struct {
	ID       sim.DelveCardID `json:"id"`
	Num      int             `json:"num"`
	Name     string          `json:"name"`
	Kind     sim.DelveKind   `json:"kind"`
	Level    int             `json:"level"`
	Text     string          `json:"text"`
	Who      []sim.EnemyID   `json:"who"` // you'd fight
	Fixed    bool            `json:"fixed"`
	Forced   bool            `json:"forced"` // the dungeon put it here, so you can't leave it out
	Given    bool            `json:"given"`
	Grows    string          `json:"grows"`   // each "round" or "level" that you hold it
	Holding  int             `json:"holding"` // threat, if you still have it at the end of the round
	Uses     int             `json:"uses"`    // how many are left, or 0 if it only ever had one
	InFight  bool            `json:"inFight"` // you can use it in a fight too, if it's on your belt
	Tools    []RowCard       `json:"tools"`
	Pile     []RowCard       `json:"pile"`              // merged with it
	Fits     []int           `json:"fits"`              // places you could put it, from 1
	Reaches  [][]int         `json:"reaches,omitempty"` // the places it could have something to do with, from each place
	CanBack  bool            `json:"canBack"`
	CanGive  bool            `json:"canGive"`
	Relief   int             `json:"relief"` // how much threat that takes away
	CanStrap bool            `json:"canBuckle"`
}

// Ahead is what would happen if you walked the board now, apart from what the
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

	Experience int      `json:"experience"`
	Memories   int      `json:"memories"` // that it would bring back
	Judged     []Judged `json:"judged"`   // the challenges you'd be judged on
}

// Judged is a challenge you'd be judged on as you cross it, and how many fights by.
type Judged struct {
	Place  int    `json:"place"`
	Name   string `json:"name"`
	Text   string `json:"text"`
	Fights int    `json:"fights"`
}

// Prize is what you'd get for one, but never exactly what's in it.
type Prize struct {
	Place  int      `json:"place"`
	Name   string   `json:"name"`
	Danger int      `json:"danger"`
	Gives  []string `json:"gives"` // nothing, if it doesn't touch any fights
}

type Clash struct {
	Danger int      `json:"danger,omitempty"`
	Tired  bool     `json:"tired,omitempty"`
	Rested bool     `json:"rested,omitempty"`
	Gap    string   `json:"gap"`  // what a gap just before it would do, if there isn't one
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
	card := func(c *sim.DelveCard) RowCard { return rowCard(r, c) }
	v := &Row{
		ID: plan.ID, Name: plan.Name, Level: d.Level, Levels: len(plan.Levels), Round: d.Round, Phase: d.Phase, At: d.At + 1, Wide: sim.TheBoard().Wide, Floors: sim.TheBoard().Floors,
		Hand: list(d.Hand, card), Found: []DeckCard{}, Belt: list(d.Belt, func(c *sim.DelveCard) *RowCard { return maybe(r, c) }),
		Deck: len(d.Deck), Keeper: d.Door, Map: mapOf(d), Gold: d.Gold, Seen: d.Seen, NextAt: (d.Seen + 1) * sim.ThreatLevel, Next: sim.Rouses(d.Seen + 1),
		Holding: d.Holding(), Fed: d.Fed, Collars: d.Collars,
		Ahead: aheadOf(d, a), Advice: "Terrain and prizes reach up and down too. Win a fight, and the terrain it touches grows. Leave a gap just before a fight to rest",
		Challenges: list(r.Facing(), func(f sim.Facing) Challenge { return Challenge{f.Card.Name(), f.Card.Kind().Challenge.Text, f.Kept} }),
	}
	switch d.Phase {
	case sim.Choosing:
		v.Choosing, v.Found, v.Picks = true, list(d.Found[0].Cards, foundCard), d.Found[0].Picks
	case sim.Placing:
		v.NoWalk = why(r, sim.Command{Kind: sim.WalkOn})
	}
	if d.Door {
		v.Waiting = len(slices.DeleteFunc(slices.Clone(d.Hand), func(c *sim.DelveCard) bool { return c.Kind().Kind != sim.Monsters }))
	}
	for i := range d.Row {
		v.Places = append(v.Places, spotOf(r, i, a))
	}
	return v
}

// foundCard is one of the cards in an unknown memory.
func foundCard(id sim.CardID) DeckCard {
	return viewDeck(sim.DeckEntry{Card: id, From: sim.UnknownMemory, Count: 1})
}

func aheadOf(d *sim.Delve, a sim.Ahead) Ahead {
	return Ahead{
		Health: a.Health, Threat: a.Threat, Strain: a.Strain, Gold: a.Gold, Items: a.Items, Left: a.Left, Keeper: a.Keeper, Dies: a.Dies,
		Experience: a.Experience, Memories: a.Memories, Fights: list(a.Clashes, showClash),
		Prizes: list(a.Prizes, func(p sim.Payout) Prize {
			return Prize{p.Place + 1, d.Row[p.Place].Name(), p.Danger, append([]string{}, p.Gives...)}
		}),
		Judged: list(a.Judged, func(j sim.Judged) Judged {
			c := d.Row[j.Place]
			return Judged{j.Place + 1, c.Name(), c.Kind().Challenge.Text, j.Fights}
		}),
	}
}

// showClash converts positions to the numbers players use in both clients.
func showClash(c sim.Clash) Clash {
	v := Clash{From: c.From + 1, Last: c.Last + 1, Who: c.Names(), Why: append([]string{}, c.Why...), Danger: c.Danger, Tired: c.Tired, Rested: c.Rested}
	if !c.Rested && c.From > 0 {
		v.Gap = "Leave a gap just before it to " + sim.Resting()
	}
	return v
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
	v := Stop{ID: s.ID, Name: k.Name, Column: s.Column, Text: k.Text(d.Level), Paths: append([]sim.Path{}, s.Paths...)}
	if k.Down && d.LastLevel() {
		v.Text = "The Keeper is waiting"
	}
	return v
}

func spotOf(r *sim.Run, i int, a sim.Ahead) Spot {
	s := Spot{Card: maybe(r, r.Delve.Row[i]), Link: a.Links[i], Above: a.Above[i]}
	if slices.Contains(a.Rests, i) {
		s.Rest = "Rest here, and " + sim.Resting()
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
		ID: c.ID, Num: c.Num, Name: c.Name(), Kind: k.Kind, Level: c.Level, Text: c.Text(), Who: append([]sim.EnemyID{}, c.Who()...), Fixed: c.Fixed, Forced: c.Forced, Given: c.Given, Grows: growsEach(k),
		Uses: c.UsesLeft(), InFight: c.InFight() != "", Holding: sim.HoldCost(c), Tools: list(c.Tools, card), Pile: list(c.Pile, card), Fits: []int{},
		CanBack: can(sim.TakeBack), CanGive: can(sim.GiveUp), Relief: sim.GiveRelief(c), CanStrap: can(sim.Buckle),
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

// reaches is every place a card could have something to do with. A tool works on whatever
// it's on top of, so it doesn't reach anything.
func reaches(d *sim.Delve, c *sim.DelveCard) [][]int {
	if c.Kind().Kind == sim.Tool {
		return nil
	}
	var all [][]int
	for i := range d.Row {
		all = append(all, d.Reach(c, i+1))
	}
	return all
}

// delveChoice describes something you can do on the board that isn't about one card.
func delveChoice(r *sim.Run, c sim.Command) (name, note string) {
	d := r.Delve
	switch {
	case c.Kind == sim.TakePath:
		return pathChoice(mapOf(d), c.Num)
	case c.Kind == sim.OpenUp:
		return "Open the " + d.Here().Name, d.Here().Text(d.Level)
	case d.Phase == sim.Placing:
		name, note = "Walk the board", "You can't change it after this, apart from using your belt"
	default:
		name, note = "Walk on", "To the next card on the board"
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
	return name, stop.Text
}

// Rounds is how long a path is, in words.
func Rounds(n int) string {
	if n == 1 {
		return "1 round"
	}
	return fmt.Sprintf("%d rounds", n)
}
