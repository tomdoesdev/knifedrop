package player

import (
	"fmt"
	"slices"

	"knifedrop/sim"
)

// Row is the board, and everything around it, as you know it. You're never told what's in the
// deck, or what's in the treasure.
type Row struct {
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
	Map      Map    `json:"map"`
	Seen     int    `json:"seen"`   // threat levels you've reached
	NextAt   int    `json:"nextAt"` // the threat that reaches the next
	Next     string `json:"next"`   // what that will do
	Holding  int    `json:"holding"`
	Advice   string `json:"advice"` // how to plan a board
	Collars  int    `json:"collars"`
	Ahead    Ahead  `json:"ahead"`
	Choosing bool   `json:"choosing"`
	NoWalk   string `json:"noWalk"` // why you can't set off yet, or nothing if you can
	Asks     []Ask  `json:"asks"`   // what each floor asks for, from the top, or nothing if they don't

	Following []string `json:"following"` // who will be in your next fight
	Kept      []string `json:"kept"`      // the cards you gave away, which come back next round

	Challenges []Challenge `json:"challenges"` // that the fight you're in counts towards
}

// Ask is what a floor wants from how you set it out.
type Ask struct {
	Floor int       `json:"floor"` // from 1
	ID    sim.AskID `json:"id"`
	Text  string    `json:"text"`
	Met   bool      `json:"met"`
	Then  string    `json:"then"` // what comes of it
	Signs sim.Signs `json:"signs"`
}

// Challenge is what a piece of terrain dares you to do.
type Challenge struct {
	Name string `json:"name"`
	Text string `json:"text"`
	Kept bool   `json:"kept"` // if the fight ended now
}

// Map is this level's. You can see all of it from the start.
type Map struct {
	Stops []Stop `json:"stops"`
	From  int    `json:"from"` // the last stop you reached
	To    int    `json:"to"`   // the one you're on your way to, or 0
}

type Stop struct {
	ID     sim.StopID  `json:"id"`
	Name   string      `json:"name"`
	Column int         `json:"column"`
	Lane   int         `json:"lane"`            // how far across the map it is
	Quiet  bool        `json:"quiet"`           // you're there at once, with no stair on the way
	Elite  *Elite      `json:"elite,omitempty"` // who leads the fight there, if it's an elite
	Text   string      `json:"text"`            // what it's for
	Signs  []sim.Signs `json:"signs"`
	Paths  []int       `json:"paths"`
}

// Elite is someone who can teach you a class, if you beat them.
type Elite struct {
	ID      sim.DelveCardID `json:"id"`
	Leader  sim.EnemyID     `json:"leader"` // the one to look out for in the fight
	Name    string          `json:"name"`
	Classes []string        `json:"classes"`
	Teaches bool            `json:"teaches"` // you, because you have one of those classes, or could still have
}

// Spot is one place on the board.
type Spot struct {
	Card  *RowCard `json:"card"`
	Rest  string   `json:"rest"`  // what you get for leaving it empty, if you'd rest there just before a fight
	Link  string   `json:"link"`  // how it's joined to the one before: "fight", "effect", or nothing
	Above string   `json:"above"` // and to the one on the floor above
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
	Forced  bool            `json:"forced"`            // the dungeon put it here, so you can't leave it out
	Floor   int             `json:"floor"`             // the only one it can be on, from 1, or 0 if it can go anywhere
	Grows   string          `json:"grows"`             // each "round" or "level" that you hold it
	Holding int             `json:"holding"`           // threat, if you still have it at the end of the round
	Pile    []RowCard       `json:"pile"`              // merged with it
	Given   *RowCard        `json:"given"`             // it's looking after for you
	Fits    []int           `json:"fits"`              // places you could put it, from 1
	Reaches [][]int         `json:"reaches,omitempty"` // the places it could have something to do with, from each place
	CanBack bool            `json:"canBack"`
}

// Ahead is what would happen if you walked the board now, apart from what the
// fights cost you.
type Ahead struct {
	Route  []sim.Passage `json:"route,omitempty"`
	Health int           `json:"health"`
	Threat int           `json:"threat"`
	Strain int           `json:"strain"`
	Items  int           `json:"items"`
	Keeper bool          `json:"keeper"` // threat fills up on the way, or as the round ends
	Dies   bool          `json:"dies"`
	Fights []Clash       `json:"fights"`
	Prizes []Prize       `json:"prizes"`
	Odds   []Odds        `json:"odds"`

	Memories int      `json:"memories"` // that it would bring back
	Judged   []Judged `json:"judged"`   // the challenges you'd be judged on
}

// Judged is a challenge you'd be judged on as you cross it, and how many fights by.
type Judged struct {
	Place  int    `json:"place"`
	Name   string `json:"name"`
	Text   string `json:"text"`
	Fights int    `json:"fights"`
}

// Odds is a gamble you haven't passed yet, and what could come of it. You're never told which
// it'll be.
type Odds struct {
	Place int    `json:"place"`
	Name  string `json:"name"`
	Good  int    `json:"good"`
	Marks int    `json:"marks"`
	Well  string `json:"well"`
	Badly string `json:"badly"`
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
	Tired  bool          `json:"tired,omitempty"`
	Rested bool          `json:"rested,omitempty"`
	Gap    string        `json:"gap"`  // what a gap just before it would do, if there isn't one
	From   int           `json:"from"` // places, from 1
	Last   int           `json:"last"`
	Who    string        `json:"who"`
	Why    []string      `json:"why"`
}

func rowOf(r *sim.Run) *Row {
	d := r.Delve
	if d == nil {
		return nil
	}
	plan, a := d.Plan(), r.Ahead()
	card := func(c *sim.DelveCard) RowCard { return rowCard(r, c) }
	v := &Row{
		ID: plan.ID, Name: plan.Name, Level: d.Level, Levels: len(plan.Levels), Round: d.Round, Phase: d.Phase, At: d.At + 1,
		Hand: list(d.Hand, card), Found: []DeckCard{}, FoundFragments: []Fragment{}, Of: []string{}, Visit: visitOf(r),
		Deck: len(d.Deck), Keeper: d.Door, Map: mapOf(r), Seen: d.Seen, NextAt: (d.Seen + 1) * sim.ThreatLevel, Next: sim.Rouses(d.Seen + 1),
		Holding: d.Holding(), Collars: d.Collars,
		Ahead: aheadOf(d, a, r.Odds()), Advice: "Terrain and prizes also touch the cards above and below them. When you win a fight, the terrain it touches gains a level. To rest before a fight, leave a gap just before it",
		Asks:       list(d.Asked(), func(a sim.Asked) Ask { return Ask(a) }),
		Following:  list(d.Following, sim.EnemyID.Name),
		Kept:       list(d.Kept, (*sim.DelveCard).Name),
		Challenges: list(r.Facing(), func(f sim.Facing) Challenge { return Challenge{f.Card.Name(), f.Card.Kind().Challenge.Text, f.Kept} }),
	}
	switch d.Phase {
	case sim.Choosing:
		v.choose(d.Found[0])
	case sim.Placing:
		v.NoWalk = why(r, sim.Command{Kind: sim.WalkOn})
	}
	if d.Door {
		v.Waiting = len(slices.DeleteFunc(slices.Clone(d.Hand), func(c *sim.DelveCard) bool { return c.Kind().Kind != sim.Monsters }))
	}
	if d.Stair != nil {
		v.showStair(r)
		return v
	}
	v.Wide, v.Floors = sim.FixtureBoard().Wide, sim.FixtureBoard().Floors
	for i := range d.Row {
		v.Places = append(v.Places, spotOf(r, i, a))
	}
	return v
}

func (v *Row) choose(f sim.Found) {
	v.Choosing, v.Picks, v.Decline, v.Rerolls = true, f.Picks, f.Decline, f.Again
	v.Found, v.FoundFragments = list(f.Cards, foundCard), list(f.Fragments, fragmentOf)
	v.Of = list(f.Of, func(id sim.ClassID) string { return id.Kind().Name })
}

// foundCard is a preview of a card reward.
func foundCard(id sim.CardID) DeckCard {
	return viewDeck(sim.DeckEntry{Card: id, From: (&sim.Person{}).Source(sim.Card{ID: id, Found: true}), Count: 1})
}

func aheadOf(d *sim.Delve, a sim.Ahead, odds []sim.Odds) Ahead {
	return Ahead{
		Route: a.Route, Health: a.Health, Threat: a.Threat, Strain: a.Strain, Items: a.Items, Keeper: a.Keeper, Dies: a.Dies,
		Memories: a.Memories, Fights: list(a.Clashes, func(c sim.Clash) Clash {
			v := showClash(c)
			if d.Stair != nil {
				v.Gap = ""
			}
			return v
		}),
		Prizes: list(a.Prizes, func(p sim.Payout) Prize {
			name := d.Row[p.Place].Name()
			for _, step := range a.Route {
				if step.Place == p.Place+1 {
					name = step.Name
				}
			}
			return Prize{p.Place + 1, name, p.Danger, append([]string{}, p.Gives...)}
		}),
		Odds: list(odds, func(o sim.Odds) Odds {
			return Odds{o.Place + 1, d.Row[o.Place].Name(), o.Good, o.Marks, o.Well, o.Badly}
		}),
		Judged: list(a.Judged, func(j sim.Judged) Judged {
			c := d.Row[j.Place]
			return Judged{j.Place + 1, c.Name(), c.Kind().Challenge.Text, j.Fights}
		}),
	}
}

// showClash converts positions to the numbers players use.
func showClash(c sim.Clash) Clash {
	v := Clash{Team: list(c.Enemies, func(e sim.Enemy) sim.EnemyID { return e.ID }), From: c.From + 1, Last: c.Last + 1, Who: c.Names(), Why: append([]string{}, c.Why...), Danger: c.Danger, Tired: c.Tired, Rested: c.Rested}
	if !c.Rested && c.From > 0 {
		v.Gap = "Leave a gap just before it to " + sim.Resting()
	}
	return v
}

func mapOf(r *sim.Run) Map {
	d := r.Delve
	m := Map{From: d.From, To: d.To}
	for _, s := range d.Stops {
		m.Stops = append(m.Stops, stopOf(r, s))
	}
	return m
}

func stopOf(r *sim.Run, s sim.Stop) Stop {
	d, k := r.Delve, s.Kind()
	if d.Stair != nil {
		k.Room = sim.Room{}
	}
	v := Stop{ID: s.ID, Name: k.Name, Column: s.Column, Lane: s.Lane, Quiet: k.Quiet, Text: k.Text(d.Level), Signs: linesOf(k.Signs(d.Level)), Paths: append([]int{}, s.Paths...)}
	if k.Down && d.LastLevel() {
		v.Text = "The Keeper is waiting"
	}
	if s.Guard != "" {
		led := s.Guard.Kind()
		v.Elite = &Elite{ID: led.ID, Leader: leaderOf(led), Name: led.Name, Teaches: r.CanLearnFrom(led.Classes), Classes: list(led.Classes, func(id sim.ClassID) string { return id.Kind().Name })}
	}
	return v
}

// leaderOf is whoever an elite's card is named after, or the first one if it isn't.
func leaderOf(k sim.DelveCardKind) sim.EnemyID {
	who := k.Teams[0]
	if named := sim.EnemyID(k.ID); slices.Contains(who, named) {
		return named
	}
	return who[0]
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
		ID: c.ID, Num: c.Num, Name: c.Name(), Kind: k.Kind, Level: c.Level, Text: c.Text(), Summary: c.Summary(), Signs: linesOf(c.Signs()), Who: append([]sim.EnemyID{}, c.Who()...), Fixed: c.Fixed, Forced: c.Forced, Floor: c.Floor, Grows: growsEach(k),
		Holding: sim.HoldCost(c), Pile: list(c.Pile, card), Given: maybe(r, c.Given), Fits: []int{},
		CanBack: can(sim.TakeBack),
	}
	if r.Delve.Stair != nil {
		v.forStair(k)
		return v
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

// forStair removes the old spatial payout rules from inspection.
func (v *RowCard) forStair(k sim.DelveCardKind) {
	if k.Kind == sim.Prize {
		v.Text = "The reward depends on the danger of the last fight before it. If there wasn't one, the first fight after it counts. " + k.Says
	}
	if k.Kind != sim.Monsters {
		v.Holding = 0
	}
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

// reaches is every place a card could have something to do with.
func reaches(d *sim.Delve, c *sim.DelveCard) [][]int {
	var all [][]int
	for i := range d.Row {
		all = append(all, d.Reach(c, i+1))
	}
	return all
}

// tempting is a gamble you're standing at.
func tempting(r *sim.Run) (name, note string) {
	o := r.Odds()[0]
	note = fmt.Sprintf("%s marks are good. If it goes well: %s. If it goes badly: %s", o, o.Well, o.Badly)
	return "Open the " + r.Delve.Row[o.Place].Name(), note
}

// delveChoice describes something you can do on the board that isn't about one card.
func delveChoice(r *sim.Run, c sim.Command) (name, note string) {
	d := r.Delve
	switch {
	case c.Kind == sim.TakePath:
		stop := mapOf(r).Stops[c.Num]
		return stop.Name, stop.Text
	case c.Kind == sim.OpenUp && d.Phase == sim.Walking:
		return tempting(r)
	case c.Kind == sim.OpenUp:
		return "Open the " + d.Here().Name, mapOf(r).Stops[d.From].Text
	case c.Kind == sim.Reroll:
		return "Look for others", "Swap these memory fragments for different ones. You can only do this once"
	case c.Kind == sim.UndoPick:
		return "Undo", "Take back your last pick, and any change it made to your hand"
	case c.Kind == sim.CommitLine:
		return "Walk the stair", "You can't change your route after this. You gain the threat shown"
	case c.Kind == sim.ResetBoard:
		name, note = "Reset the board", "Put every card back where it started"
	case d.Phase == sim.Placing:
		name, note = "Walk the board", "You can't change it after this"
	default:
		name, note = "Walk on", "Go to the next fight, or the next choice you need to make"
	}
	return name, note
}
