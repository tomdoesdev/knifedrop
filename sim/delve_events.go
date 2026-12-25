package sim

import (
	"fmt"
	"strings"
)

// Events are something to stop for on the board. Two kinds do more than happen as you pass:
// one you can gamble on, and one that keeps a card for you.

const (
	gambleMarks = 4       // on every gamble, and one of them starts good
	emptyPlace  = "empty" // what a gamble likes, if it isn't a card
)

// Gamble is an event that could go well or badly. You choose whether to try it once you're
// there, and how you set out the board decides the odds.
type Gamble struct {
	likes   string // a kind, a tag, an ID, or emptyPlace. Each one it touches turns a mark good
	onWell  []rowDeed
	onBadly []rowDeed
}

// Odds is a gamble on the board, as it stands now.
type Odds struct {
	Place       int
	Good, Marks int
	Well, Badly string // what would come of it
	Left        int    // items you'd have no room for, if it goes well
}

// goodMarks is how many of a gamble's marks are good, if it's in a place.
func (d *Delve) goodMarks(i int) int {
	likes := d.Row[i].Kind().Gamble.likes
	liked := countWhere(board.touches(i), func(j int) bool {
		if d.Row[j] == nil {
			return likes == emptyPlace
		}
		return d.Row[j].Kind().matches(likes)
	})
	return min(gambleMarks, 1+liked)
}

// untried is whether there's a gamble in a place that you could still take.
func (d *Delve) untried(i int) bool {
	return board.has(i) && d.Row[i] != nil && d.Row[i].Kind().Gamble != nil && !d.Row[i].Tried
}

// Odds is every gamble you haven't passed yet, in the order you'd reach them.
func (r *Run) Odds() []Odds {
	if r.Delve == nil {
		return nil
	}
	var all []Odds
	for i := max(0, r.Delve.At); i < len(r.Delve.Row); i++ {
		if r.Delve.untried(i) {
			all = append(all, r.oddsAt(i))
		}
	}
	return all
}

func (r *Run) oddsAt(i int) Odds {
	c := r.Delve.Row[i]
	g := c.Kind().Gamble
	v := newDelver(r.Person.clone(), r.Delve.clone(), r.seed)
	v.happen(g.onWell, c.Level, passing{from: c.Kind().Name, card: c.clone()})
	return Odds{Place: i, Good: r.Delve.goodMarks(i), Marks: gambleMarks,
		Well: said(g.onWell, c.Level), Badly: said(g.onBadly, c.Level), Left: v.leftBehind()}
}

// canTry says why you can't take a gamble where you're standing.
func (d *Delve) canTry() error {
	if !d.untried(d.At) {
		return ErrNothingToOpen
	}
	return nil
}

// try takes the gamble where you're standing. One of its marks is picked, and that decides
// it.
func (v *delver) try() {
	d := v.Delve
	c := d.Row[d.At]
	k, good := c.Kind(), d.goodMarks(d.At)
	c.Tried = true
	kind, comes := WentWell, k.Gamble.onWell
	if v.luck().IntN(gambleMarks) >= good {
		kind, comes = WentBadly, k.Gamble.onBadly
	}
	v.emit(Event{Kind: kind, Name: k.Name})
	v.happen(comes, c.Level, passing{from: k.Name, card: c})
	v.settle()
}

// follow is for someone you've let loose. They catch up with you in your next fight,
// wherever that is.
func (v *delver) follow(id EnemyID) {
	v.Delve.Following = append(v.Delve.Following, id)
	v.emit(Event{Kind: BeingFollowed, Name: id.Name()})
}

// Name is what an enemy is called, for when there isn't one yet.
func (id EnemyID) Name() string { return NewEnemy(id, 0).Name() }

// joinFollowers comes before anyone else, so there's always room for them.
func (m *muster) joinFollowers() {
	for _, id := range m.d.Following {
		m.join([]EnemyID{id}, nil)
		m.because("The %s that's been following you catches up", id.Name())
	}
}

// keepsCards is whether you can give it a card.
func (k DelveCardKind) keepsCards() bool { return k.onGiven != nil }

// CanGive says whether you could give a card to another one to look after. It only takes
// one, and never one that the dungeon put on the board, because you can't leave those out.
func CanGive(t, c *DelveCard) bool {
	return c != nil && c.Kind().keepsCards() && c.Given == nil && c.ID != t.ID && !t.Fixed && t.home() == 0
}

// give leaves everything on a card behind, because they only take the card.
func (d *Delve) give(t, c *DelveCard) {
	d.strip(t)
	c.Given = t
}

// ungive takes back what it's looking after.
func (d *Delve) ungive(c *DelveCard) {
	t := c.Given
	c.Given = nil
	d.hang(t)
}

// handOver is for the end of a round. Whoever you gave a card to goes off with it.
func (v *delver) handOver() {
	for _, c := range v.Delve.Row {
		if c == nil || c.Given == nil {
			continue
		}
		t, k := c.Given, c.Kind()
		c.Given = nil
		v.emit(Event{Kind: CardHandedOver, Name: t.Name()})
		v.happen(k.onGiven, c.Level, passing{from: k.Name, card: t})
		v.Delve.Kept = append(v.Delve.Kept, t)
	}
}

// comeBack gives you your cards again, for the next board.
func (v *delver) comeBack() {
	back := v.Delve.Kept
	v.Delve.Kept = nil
	for _, c := range back {
		v.Delve.hang(c)
		v.emit(Event{Kind: CardReturned, Name: c.Name()})
	}
}

// gamble is what one offers. The odds depend on where you put it.
func (s *sentences) gamble(c *DelveCard) {
	k := c.Kind()
	switch {
	case k.Gamble == nil:
		return
	case c.Tried:
		s.say(true, "you've already opened it")
		return
	}
	likes := "empty place"
	if k.Gamble.likes != emptyPlace {
		likes = k.called(k.Gamble.likes)
	}
	s.say(true, "open it when you get there, or walk past. 1 of its %d marks is good, and each %s it touches turns another good", gambleMarks, likes)
	s.say(true, "if it goes well: %s", said(k.Gamble.onWell, c.Level))
	s.say(true, "if it goes badly: %s", said(k.Gamble.onBadly, c.Level))
}

// keeping is what comes of giving it a card.
func (s *sentences) keeping(k DelveCardKind, level int) {
	if !k.keepsCards() {
		return
	}
	var to sentences
	to.tell(k.onGiven, level, func(r rowDeed, n int) string { return r.itself(n) })
	s.say(true, "give them any card of yours, by putting it here. It adds no threat, and it %s before it comes back next round", strings.Join(to, " and "))
}

func (o Odds) String() string { return fmt.Sprintf("%d of %d", o.Good, o.Marks) }
