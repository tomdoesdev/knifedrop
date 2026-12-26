package sim

import (
	"slices"

	lua "github.com/yuin/gopher-lua"
)

// Challenge is how a piece of terrain dares you to fight. It's judged as you walk across,
// by every fight you've already had in it.
type Challenge struct {
	Text     string
	kept     callback // asked about each of those fights
	onKept   []rowDeed
	onBroken []rowDeed
}

// Fought is how a fight went, for whoever wants to judge it. The fight writes it, and
// doesn't know what it's for.
type Fought struct {
	Overexerted int `json:"overexerted,omitempty"` // times
	Felled      int `json:"felled,omitempty"`      // the most health of anyone who died in the same turn of yours that they were unhurt
	LastHeld    int `json:"lastHeld,omitempty"`    // turns you'd held the card that won it
	Rounds      int `json:"rounds,omitempty"`
}

// Fought is how it's gone so far.
func (f *Fight) Fought() Fought {
	so := f.fought
	so.Rounds = f.Round
	return so
}

// noteUnhurt remembers who still has all of their health, as your turn starts.
func (f *Fight) noteUnhurt() {
	f.unhurt = nil
	for _, e := range f.Enemies {
		if e.Health >= e.MaxHealth() {
			f.unhurt = append(f.unhurt, e.num)
		}
	}
}

// noteDeath is for anyone you fell in one turn.
func (f *Fight) noteDeath(e Enemy) {
	if !f.away && slices.Contains(f.unhurt, e.num) {
		f.fought.Felled = max(f.fought.Felled, e.MaxHealth())
	}
}

// Keeps is whether a fight kept to it.
func (c *Challenge) Keeps(w Victory) bool { return lua.LVAsBool(c.kept(w)) }

// Judged is a challenge you'd be judged on, if you walked the board now.
type Judged struct {
	Place  int
	Fights int // how many you'd have had in it by then
}

// cross is walking over a piece of terrain. Nothing happens if you haven't fought in it yet.
func (v *delver) cross(c *DelveCard) {
	challenge, fights := c.Kind().Challenge, v.Delve.wonBeside(v.Delve.At)
	switch {
	case challenge == nil || len(fights) == 0:
	case v.looking: // nobody knows how those fights will go
		v.judged = append(v.judged, Judged{v.Delve.At, len(fights)})
	default:
		v.judge(c, challenge, fights)
	}
}

// judge goes by all of them, so one bad fight is enough to break it.
func (v *delver) judge(c *DelveCard, challenge *Challenge, fights []Victory) {
	m := passing{from: c.Kind().Name, card: c}
	if slices.ContainsFunc(fights, func(w Victory) bool { return !challenge.Keeps(w) }) {
		v.emit(Event{Kind: ChallengeBroken, Name: c.Kind().Name, Text: challenge.Text})
		v.happen(challenge.onBroken, c.Level, m)
		return
	}
	v.emit(Event{Kind: ChallengeKept, Name: c.Kind().Name, Text: challenge.Text})
	v.happen(challenge.onKept, c.Level, m)
}

// Facing is a challenge that the fight you're in counts towards.
type Facing struct {
	Card *DelveCard
	Kept bool // if the fight ended now, and nothing before it broke it
}

// Facing is every one of them, in the order you'll reach them.
func (r *Run) Facing() []Facing {
	if r.Delve == nil || r.Delve.Stair != nil || r.Outcome != Ongoing || r.Between() {
		return nil
	}
	d := r.Delve
	c := d.clashAt(d.At)
	var all []Facing
	for _, i := range d.around(c) {
		card := d.Row[i]
		if i < c.Last || card == nil || card.Kind().Challenge == nil {
			continue
		}
		challenge := card.Kind().Challenge
		before := slices.ContainsFunc(d.wonBeside(i), func(w Victory) bool { return !challenge.Keeps(w) })
		now := Victory{From: c.From, Last: c.Last, Danger: c.Danger, Fought: r.Fight.Fought()}
		all = append(all, Facing{card, !before && challenge.Keeps(now)})
	}
	return all
}

// around is every place that touches a fight, in the order you walk them.
func (d *Delve) around(c Clash) []int {
	var all []int
	for _, l := range board.around(c.From, c.Last) {
		all = union(all, []int{l.From})
	}
	slices.Sort(all)
	return all
}
