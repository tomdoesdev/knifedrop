package sim

import (
	"slices"

	lua "github.com/yuin/gopher-lua"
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
	for _, c := range slices.Concat(d.Hand, d.Belt, d.Row) {
		if c != nil {
			all = append(append(append(all, c), c.Tools...), c.Pile...)
		}
	}
	return all
}

// placeOf is where a card is in the board, by itself or on top of another, or -1.
func (d *Delve) placeOf(c *DelveCard) int {
	return slices.IndexFunc(d.Row, func(o *DelveCard) bool {
		return o != nil && (o == c || slices.Contains(o.Tools, c) || slices.Contains(o.Pile, c))
	})
}

// CanStack says whether a tool works on a card, and there's room. Each card
// holds as many tools as its level, so a bigger problem gives you more room to
// solve it.
func CanStack(t, c *DelveCard) bool {
	k := t.Kind()
	if k.Kind != Tool || t.Given || c == nil || c.Given || len(c.Tools) >= c.Level {
		return false
	}
	if k.raises(t.Level) > 0 && c.Level >= TopLevel || !slices.ContainsFunc(k.On, c.Kind().has) {
		return false
	}
	already := countWhere(c.Tools, func(o *DelveCard) bool { return o.ID == t.ID })
	if k.fits != nil {
		return lua.LVAsBool(k.fits(already))
	}
	return already == 0
}

// CanMerge says whether two cards are the same kind of monster, with room for
// both.
func CanMerge(t, c *DelveCard) bool {
	return c != nil && t != c && t.ID == c.ID && len(t.Pile)+len(c.Pile)+1 <= len(c.Kind().Merged)
}

// CanGive says whether a card is good enough to sacrifice.
func CanGive(c *DelveCard) bool {
	return !c.Fixed && !c.Kind().Bad() && c.Kind().Kind != KeeperCard && c.Slot == 0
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
	onBelt := slices.Contains(d.Belt, c)
	alone := slices.Contains(d.Hand, c) || onBelt || slices.Contains(d.Row, c)
	there := d.Row[i]
	switch {
	case !alone || c == there:
		return ErrNoSuchCard
	case !d.canChange(i, onBelt):
		return ErrNotNow
	}
	return canGoOn(c, there)
}

// canChange says whether it's too late to change a place. While you're walking,
// you can only use your belt, on what's still ahead.
func (d *Delve) canChange(i int, fromBelt bool) bool {
	return d.Phase == Placing || d.Phase == Walking && fromBelt && i > d.At
}

// canGoOn says why a card can't go where another one is, or in an empty place.
func canGoOn(c, there *DelveCard) error {
	switch {
	case CanStack(c, there) || CanMerge(c, there):
		return nil
	case c.Kind().Kind == Tool && !c.Given:
		return ErrToolAlone
	case there != nil && there.Fixed:
		return ErrFixed
	}
	return nil
}

// place puts a card in the board, on top of another if it's a tool, or merged with
// another if it's the same kind of monster. Tools on your belt also work while
// you're walking, on anything still ahead.
func (d *Delve) place(num, place int) {
	c, i := d.Find(num), place-1
	there := d.Row[i]
	stacks, merges := CanStack(c, there), CanMerge(c, there)
	was := d.lift(c)
	switch {
	case stacks:
		if there.Own == 0 {
			there.Own = there.Level
		}
		there.Tools = append(there.Tools, c)
		there.relevel()
		return
	case merges:
		d.merge(c, there)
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
	} else if slot := slices.Index(d.Belt, c); slot >= 0 {
		d.Belt[slot] = nil
	} else {
		d.Hand = without(d.Hand, c)
	}
	return was
}

// relevel works out a card's level from what's on it: a merged group is as strong
// as its strongest monster, and then a lure adds to that.
func (c *DelveCard) relevel() {
	c.Level = c.Own
	for _, m := range c.Pile {
		c.Level = max(c.Level, m.Level)
	}
	lured := c.raised()
	c.Level = min(c.Level+lured, TopLevel)
	if lured == 0 && len(c.Pile) == 0 {
		c.Own = 0 // so growing it later isn't undone
	}
}

func (d *Delve) unstack(c, t *DelveCard) {
	if c.Own == 0 {
		c.Own = c.Level
	}
	c.Tools = without(c.Tools, t)
	c.relevel()
	d.hang(t)
	d.trim(c)
}

func (d *Delve) merge(t, c *DelveCard) {
	for len(t.Tools) > 0 {
		d.unstack(t, t.Tools[len(t.Tools)-1])
	}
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
	d.trim(c)
}

// trim gives back any tools that no longer fit.
func (d *Delve) trim(c *DelveCard) {
	if len(c.Tools) > c.Level {
		d.unstack(c, c.Tools[len(c.Tools)-1])
	}
}

// strip gives back everything on a card that you never got to use it on.
func (d *Delve) strip(c *DelveCard) {
	for len(c.Tools) > 0 {
		d.unstack(c, c.Tools[len(c.Tools)-1])
	}
	for len(c.Pile) > 0 {
		d.split(c, c.Pile[len(c.Pile)-1])
	}
}

func (d *Delve) toHand(c *DelveCard) {
	d.strip(c)
	c.Given = false
	d.Hand = append(d.Hand, c)
}

// hang puts a tool back where it came from. If it's from your belt, and you've
// filled its slot since, it goes in another one, or your hand.
func (d *Delve) hang(t *DelveCard) {
	if t.Slot > 0 {
		slot := t.Slot - 1
		if d.Belt[slot] != nil {
			slot = slices.Index(d.Belt, nil)
		}
		if slot >= 0 {
			t.Slot = slot + 1
			d.Belt[slot] = t
			return
		}
	}
	t.Slot, t.Fresh = 0, false
	d.Hand = append(d.Hand, t)
}

func (d *Delve) canTakeBack(num int) error {
	c := d.Find(num)
	if c == nil || slices.Contains(d.Hand, c) {
		return ErrNoSuchCard
	}
	if slices.Contains(d.Belt, c) {
		if d.Phase != Placing || !c.Fresh {
			return ErrNotNow
		}
		return nil
	}
	i := d.placeOf(c)
	switch {
	case i < 0:
		return ErrNoSuchCard
	case c.Fixed:
		return ErrFixed
	case !d.canChange(i, c.Slot > 0):
		return ErrNotNow
	}
	return nil
}

func (d *Delve) takeBack(num int) {
	c := d.Find(num)
	if slot := slices.Index(d.Belt, c); slot >= 0 {
		d.Belt[slot] = nil
		c.Slot = 0
		d.hang(c)
		return
	}
	i := d.placeOf(c)
	switch under := d.Row[i]; {
	case under == c:
		d.Row[i] = nil
		d.toHand(c)
	case slices.Contains(under.Tools, c):
		d.unstack(under, c)
	default:
		d.split(under, c)
	}
}

func (d *Delve) canSacrifice(num int) error {
	c := d.Find(num)
	switch {
	case d.Phase != Placing:
		return ErrNotNow
	case c == nil:
		return ErrNoSuchCard
	case !CanGive(c):
		return ErrNotGiving
	case slices.Contains(d.Hand, c) && slices.Index(d.Row, nil) >= 0, slices.Contains(d.Row, c):
		return nil
	}
	return ErrNotGiving
}

// sacrifice turns a card face down in the board, or back up. When you reach it,
// it's given to the Keeper.
func (d *Delve) sacrifice(num int) {
	c := d.Find(num)
	switch {
	case slices.Contains(d.Hand, c):
		d.Hand = without(d.Hand, c)
		c.Given = true
		d.Row[slices.Index(d.Row, nil)] = c
	case c.Kind().Kind == Tool: // it can't do anything in a place of its own
		d.takeBack(num)
	default:
		d.strip(c)
		c.Given = !c.Given
	}
}

func (d *Delve) canBuckle(num int) error {
	c := d.Find(num)
	switch {
	case d.Phase != Placing:
		return ErrNotNow
	case c == nil || !slices.Contains(d.Hand, c):
		return ErrNoSuchCard
	case c.Kind().Kind != Tool || slices.Index(d.Belt, nil) < 0:
		return ErrBeltFull
	}
	return nil
}

// buckle moves a tool from your hand to your belt. It's fresh until you walk.
func (d *Delve) buckle(num int) {
	c, slot := d.Find(num), slices.Index(d.Belt, nil)
	d.Hand = without(d.Hand, c)
	c.Slot, c.Fresh = slot+1, true
	d.Belt[slot] = c
}
