package sim

import "slices"

// Board is the shape of what you set out: floors of places, one above the next. You
// walk each floor from left to right, and then take the stairs down to the start of the
// next one.
//
// Places are counted from 0, in the order you walk them.
type Board struct{ Wide, Floors int }

// board is the same in every dungeon.
var board = Board{Wide: 3, Floors: 3}

// TheBoard is its shape.
func TheBoard() Board { return board }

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

// clearBoard empties every place.
func (d *Delve) clearBoard() { d.Row = make([]*DelveCard, board.Places()) }

// reachesUp is whether a card also works on the floors above and below it. Everything
// else only affects what's beside it on the same floor.
func (k DelveCardKind) reachesUp() bool { return k.Kind == Terrain || k.Kind == Prize }

// Reach is every place a card could have something to do with, if you put it in a place.
// Both count from 1.
func (d *Delve) Reach(c *DelveCard, place int) []int {
	i := place - 1
	var all []int
	for _, j := range board.touches(i) {
		if board.sameFloor(i, j) || c.meetsAcrossFloors(d.Row[j]) {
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

// bring puts one of the dungeon's own monsters in an empty place, if there is one. It's
// picked from the ones that could turn up by now. You can move it, but you can't leave it
// out.
func (v *delver) bring(from []DelveCardID) {
	d := v.Delve
	from = slices.DeleteFunc(slices.Clone(from), func(id DelveCardID) bool { return !id.Kind().Appears(d.Alert) })
	var free []int
	for i, c := range d.Row {
		if c == nil {
			free = append(free, i)
		}
	}
	if len(from) == 0 || len(free) == 0 {
		return
	}
	c := d.newCard(pickOne(v.luck(), from), 1)
	v.rouse(c)
	c.Forced = true
	d.Row[pickOne(v.luck(), free)] = c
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
