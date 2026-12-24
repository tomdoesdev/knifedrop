package sim

import "slices"

// Board is the shape of what you set out: floors of places, one above the next. You
// walk each floor from left to right, and then take the stairs down to the start of the
// next one. A row is a board with only one floor.
//
// Places are counted from 0, in the order you walk them.
type Board struct{ Wide, Floors int }

// Places is how many there are on every floor together.
func (b Board) Places() int { return b.Wide * b.Floors }

func (b Board) has(i int) bool { return i >= 0 && i < b.Places() }

// sameFloor is whether there are no stairs between two places.
func (b Board) sameFloor(i, j int) bool { return b.has(i) && b.has(j) && i/b.Wide == j/b.Wide }

// touches is every place next to one: on each side, then above and below.
func (b Board) touches(i int) []int {
	var all []int
	for _, j := range []int{i - 1, i + 1} {
		if b.sameFloor(i, j) {
			all = append(all, j)
		}
	}
	for _, j := range []int{i - b.Wide, i + b.Wide} {
		if b.has(j) {
			all = append(all, j)
		}
	}
	return all
}

// around is every place that touches a fight, linked to the place it touches. A fight is
// always side by side on one floor, so nothing can touch it twice.
func (b Board) around(from, last int) []Link {
	var all []Link
	for i := from; i <= last; i++ {
		for _, j := range b.touches(i) {
			if j < from || j > last {
				all = append(all, Link{j, i})
			}
		}
	}
	return all
}

// keeperPlace is the middle of a row, so you can set things out around the Keeper. With
// more floors, he's at the very end.
func (b Board) keeperPlace() int {
	if b.Floors > 1 {
		return b.Places() - 1
	}
	return b.Places() / 2
}

func (d *Delve) board() Board { return d.Plan().Board }

// clearBoard empties every place.
func (d *Delve) clearBoard() {
	n := d.board().Places()
	d.Row, d.Grounds = make([]*DelveCard, n), make([]GroundID, n)
}

// reachesUp is whether a card also works on the floors above and below it. Everything
// else only affects what's beside it on the same floor.
func (k DelveCardKind) reachesUp() bool { return k.Kind == Terrain || k.Kind == Prize }

// Reach is every place a card could have something to do with, if you put it in a place.
// Both count from 1.
func (d *Delve) Reach(c *DelveCard, place int) []int {
	i, b := place-1, d.board()
	var all []int
	for _, j := range b.touches(i) {
		if b.sameFloor(i, j) || c.meetsAcrossFloors(d.Row[j]) {
			all = append(all, j+1)
		}
	}
	return all
}

// meetsAcrossFloors is whether two cards matter to each other with one above the other.
// An empty place counts, because the right card could still go there.
func (c *DelveCard) meetsAcrossFloors(other *DelveCard) bool {
	return other == nil || other == c || c.Kind().reachesUp() || other.Kind().reachesUp()
}

// bring puts some of the dungeon's own monsters in empty places. You can move them, but
// you can't leave them out.
func (v *delver) bring(n int) {
	d := v.Delve
	if n <= 0 {
		return
	}
	var free []int
	for i, c := range d.Row {
		if c == nil {
			free = append(free, i)
		}
	}
	shuffled(v.luck(), free)
	for _, at := range free[:min(n, len(free))] {
		c := d.newCard(pickOne(v.luck(), d.Plan().Levels[d.Level-1].Adds), 1)
		v.rouse(c)
		c.Forced = true
		d.Row[at] = c
	}
}

// leavesOut is whether you're still holding something the dungeon put on the board.
func (d *Delve) leavesOut() bool {
	return slices.ContainsFunc(d.Hand, func(c *DelveCard) bool { return c.Forced })
}

// dropForced leaves the dungeon's monsters behind, for when the board is cleared before
// you reach them. They were never yours to hold.
func (d *Delve) dropForced() {
	d.Hand = slices.DeleteFunc(slices.Clone(d.Hand), func(c *DelveCard) bool { return c.Forced })
}

// growAround makes the terrain touching a fight you've won stronger, for the fights
// still to come.
func (v *delver) growAround(c Clash) {
	d := v.Delve
	for _, l := range d.board().around(c.From, c.Last) {
		if t := d.Row[l.From]; t != nil && t.Kind().Kind == Terrain {
			v.grow(t)
		}
	}
}
