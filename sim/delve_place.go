package sim

import (
	"slices"
)

// Find looks for one of your cards, wherever it is.
func (d *Delve) Find(num int) *DelveCard {
	for _, c := range d.Shown() {
		if c.Num == num {
			return c
		}
	}
	return nil
}

// Shown is every card you can see, including the ones on top of others.
func (d *Delve) Shown() []*DelveCard {
	var all []*DelveCard
	for _, c := range slices.Concat(d.Hand, d.Row) {
		if c != nil {
			all = append(all, c.stack()...)
		}
	}
	return all
}

// stack is a card, and everything on top of it.
func (c *DelveCard) stack() []*DelveCard {
	all := slices.Concat([]*DelveCard{c}, c.Pile)
	if c.Given != nil {
		all = append(all, c.Given)
	}
	return all
}

// placeOf is where a card is in the board, by itself or on top of another, or -1.
func (d *Delve) placeOf(c *DelveCard) int {
	return slices.IndexFunc(d.Row, func(o *DelveCard) bool {
		return o != nil && slices.Contains(o.stack(), c)
	})
}

// CanMerge says whether two cards are the same kind of monster, with room for
// both.
func CanMerge(t, c *DelveCard) bool {
	return c != nil && t != c && t.ID == c.ID && len(t.Pile)+len(c.Pile)+1 <= len(c.Kind().Merged)
}

// canPlace says why a card can't go in a place, counting from 1.
func (d *Delve) canPlace(num, place int) error {
	c := d.Find(num)
	i := place - 1
	switch {
	case c == nil:
		return ErrNoSuchCard
	case i < 0 || i >= len(d.Row):
		return ErrNoPlace
	case c.Fixed:
		return ErrFixed
	}
	alone := slices.Contains(d.Hand, c) || slices.Contains(d.Row, c)
	there := d.Row[i]
	switch {
	case !alone || c == there:
		return ErrNoSuchCard
	case d.Phase != Placing:
		return ErrNotNow
	case !d.staysHome(c, i):
		return ErrOtherFloor
	}
	return canGoOn(c, there)
}

// goesOnTop is whether a card would go on another, instead of swapping with it.
func goesOnTop(c, there *DelveCard) bool {
	return CanMerge(c, there) || CanGive(c, there)
}

// canGoOn says why a card can't go where another one is, or in an empty place.
func canGoOn(c, there *DelveCard) error {
	switch {
	case goesOnTop(c, there):
		return nil
	case there != nil && there.Fixed:
		return ErrFixed
	}
	return nil
}

func (d *Delve) place(num, place int) {
	c, i := d.Find(num), place-1
	there := d.Row[i]
	merges, gives := CanMerge(c, there), CanGive(c, there)
	was := d.lift(c)
	switch {
	case merges:
		d.merge(c, there)
		return
	case gives:
		d.give(c, there)
		return
	case there != nil && was >= 0:
		d.Row[was] = there
	case there != nil:
		d.toHand(there)
	}
	d.Row[i] = c
}

// lift picks a card up from wherever it is. If that's the board, it returns the
// place, and otherwise -1.
func (d *Delve) lift(c *DelveCard) int {
	was := slices.Index(d.Row, c)
	if was >= 0 {
		d.Row[was] = nil
	} else {
		d.Hand = without(d.Hand, c)
	}
	return was
}

// relevel works out a card's level from what's on it: a merged group is as strong
// as its strongest monster.
func (c *DelveCard) relevel() {
	c.Level = c.Own
	for _, m := range c.Pile {
		c.Level = max(c.Level, m.Level)
	}
	if len(c.Pile) == 0 {
		c.Own = 0 // so growing it later isn't undone
	}
}

func (d *Delve) merge(t, c *DelveCard) {
	more := t.Pile
	if t.Own != 0 {
		t.Pile = nil
		t.relevel()
	}
	if c.Own == 0 {
		c.Own = c.Level
	}
	c.Pile = append(append(slices.Clone(c.Pile), t), more...)
	c.relevel()
}

func (d *Delve) split(c, m *DelveCard) {
	c.Pile = without(c.Pile, m)
	c.relevel()
	d.Hand = append(d.Hand, m)
}

// strip gives back everything on a card that you never got to use it on.
func (d *Delve) strip(c *DelveCard) {
	for len(c.Pile) > 0 {
		d.split(c, c.Pile[len(c.Pile)-1])
	}
	if c.Given != nil {
		d.ungive(c)
	}
}

func (d *Delve) toHand(c *DelveCard) {
	d.strip(c)
	d.Hand = append(d.Hand, c)
}

func (d *Delve) canTakeBack(num int) error {
	c := d.Find(num)
	if c == nil || slices.Contains(d.Hand, c) {
		return ErrNoSuchCard
	}
	i := d.placeOf(c)
	switch {
	case i < 0:
		return ErrNoSuchCard
	case c.Fixed:
		return ErrFixed
	case d.Phase != Placing:
		return ErrNotNow
	}
	return nil
}

func (d *Delve) takeBack(num int) {
	c := d.Find(num)
	i := d.placeOf(c)
	switch under := d.Row[i]; {
	case under == c:
		d.Row[i] = nil
		d.toHand(c)
	case under.Given == c:
		d.ungive(under)
	default:
		d.split(under, c)
	}
}
