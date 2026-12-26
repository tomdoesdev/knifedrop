package sim

import "slices"

// Board numbers slots across each row, from the bottom up. Game logic
// counts from zero. Commands and displayed positions count from one.
type Board struct {
	Wide   int `json:"columns"`
	Floors int `json:"rows"`
}

// DefaultBoard is the single tuning point for new journeys. Saves and recordings
// carry their own dimensions so changing it cannot reinterpret an old deal.
var DefaultBoard = Board{Wide: 5, Floors: 5}

// The old shape is confined to exact, scripted placement fixtures.
var board = Board{Wide: 3, Floors: 3}

// TheBoard returns the shape for a new run. Existing runs own their dimensions.
func TheBoard() Board { return DefaultBoard }

// FixtureBoard is only for reading historical placement scenarios.
func FixtureBoard() Board { return board }

// Places is how many there are on every floor together.
func (b Board) Places() int { return b.Wide * b.Floors }

func (b Board) has(i int) bool { return i >= 0 && i < b.Places() }

// floorOf is which floor a place is on, from 0.
func (b Board) floorOf(i int) int { return i / b.Wide }

// onFloor is every place on one, from 0.
func (b Board) onFloor(floor int) []int {
	var all []int
	for i := floor * b.Wide; i < (floor+1)*b.Wide; i++ {
		all = append(all, i)
	}
	return all
}

// sameFloor is whether there are no stairs between two places.
func (b Board) sameFloor(i, j int) bool { return b.has(i) && b.has(j) && b.floorOf(i) == b.floorOf(j) }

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
// picked from the ones that could turn up by now. You can move it along its floor, but you
// can't leave it out.
func (v *delver) bring(from []DelveCardID) {
	d := v.Delve
	from = slices.DeleteFunc(slices.Clone(from), func(id DelveCardID) bool { return !id.Kind().Appears(d.Alert) })
	free := d.quietest()
	if len(from) == 0 || len(free) == 0 {
		return
	}
	c := d.newCard(pickOne(v.luck(), from), 1)
	v.rouse(c)
	at := pickOne(v.luck(), free)
	c.Forced = true
	c.settleOn(board.floorOf(at) + 1)
	d.Row[at] = c
}

// quietest is the empty places on whichever floors have the fewest monsters from the
// dungeon, so they're spread out.
func (d *Delve) quietest() []int {
	var free []int
	fewest := board.Places()
	for floor := range board.Floors {
		empty, taken := d.emptyOn(floor), d.dungeonsOn(floor)
		switch {
		case len(empty) == 0 || taken > fewest:
		case taken == fewest:
			free = append(free, empty...)
		default:
			free, fewest = empty, taken
		}
	}
	return free
}

func (d *Delve) emptyOn(floor int) []int {
	return slices.DeleteFunc(board.onFloor(floor), func(i int) bool { return d.Row[i] != nil })
}

// dungeonsOn is how many of a floor's cards the dungeon put there.
func (d *Delve) dungeonsOn(floor int) int {
	return countWhere(board.onFloor(floor), func(i int) bool { return d.Row[i] != nil && (d.Row[i].Fixed || d.Row[i].Forced) })
}

// home is the only floor a card can be on, from 1, or 0 if it can go anywhere. Whatever it's
// merged with has to stay with it.
func (c *DelveCard) home() int {
	for _, each := range append([]*DelveCard{c}, c.Pile...) {
		if each.Floor > 0 {
			return each.Floor
		}
	}
	return 0
}

// belongs is whether a card can be in a place.
func (c *DelveCard) belongs(i int) bool { return c.home() == 0 || c.home() == board.floorOf(i)+1 }

// staysHome is whether putting a card in a place leaves everything on its own floor. What's
// already there swaps with it, unless one goes on top of the other.
func (d *Delve) staysHome(c *DelveCard, i int) bool {
	was, there := slices.Index(d.Row, c), d.Row[i]
	swaps := was >= 0 && there != nil && !goesOnTop(c, there)
	return c.belongs(i) && (!swaps || there.belongs(was))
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
