package main

import (
	"math"
	"slices"

	"knifedrop/cmd/game/internal/binding"
	"knifedrop/cmd/game/internal/dialog"
	"knifedrop/engine"
)

// A held item stays where it was until a legal drop. Nothing is saved, and
// letting go anywhere else puts it back.
type bagHand struct {
	id     engine.ID
	turn   int
	fresh  bool // still down from the press that lifted it
	x, y   float64
	dx, dy float64 // from the pointer to the item's middle, in cells
	keys   bool    // the cursor is at a place, not under the pointer
	cursor engine.Place
}

func (a *screens) lift(id engine.ID, keys bool) {
	item := a.view.Item(id)
	a.carry = bagHand{id: id, turn: item.Place.Turn, fresh: !keys, x: a.in.x, y: a.in.y, keys: keys, cursor: item.Place}
	a.moves = a.movesOf(id)
	if !keys {
		a.grab(item)
	}
}

// Keep hold of the same part of an item in a grid. Centring it on the
// pointer would move it a cell without the player moving the mouse.
func (a *screens) grab(item engine.Item) {
	i := slices.IndexFunc(a.boxes, func(b bagBox) bool { return b.key == item.Place.Container && b.cell > 0 })
	if i < 0 {
		return
	}
	x, y := a.stagePlace(a.boxes[i], item.Place, item.Turns[item.Place.Turn])
	a.carry.dx, a.carry.dy = (x-a.in.x)/a.boxes[i].cell, (y-a.in.y)/a.boxes[i].cell
}

// Turn a quarter to the right, or to the left if by is negative.
func (a *screens) turnHeld(by int) {
	if n := len(a.view.Item(a.carry.id).Turns); n > 0 {
		a.carry.turn = (a.carry.turn + by + n) % n
		a.carry.dx, a.carry.dy = 0, 0 // that part may be anywhere now
	}
}

// Aimed is where the held item would land. Near an edge it moves inside.
func (a *screens) aimed() (bagBox, engine.Place, bool) {
	item := a.view.Item(a.carry.id)
	if item.ID == 0 {
		return bagBox{}, engine.Place{}, false
	}
	i := slices.IndexFunc(a.boxes, a.aimsAt)
	if i < 0 {
		return bagBox{}, engine.Place{}, false
	}
	b := a.boxes[i]
	x, y := a.in.x+a.carry.dx*b.cell, a.in.y+a.carry.dy*b.cell
	if a.carry.keys {
		x, y = a.stagePlace(b, a.carry.cursor, item.Turns[a.carry.turn])
	}
	return b, a.snap(b, x, y), true
}

func (a *screens) aimsAt(b bagBox) bool {
	if a.carry.keys {
		return b.key == a.carry.cursor.Container
	}
	return b.contains(a.in.x, a.in.y)
}

func (a *screens) snap(b bagBox, x, y float64) engine.Place {
	at := engine.Place{Container: b.key}
	if b.cell == 0 {
		return at
	}
	columns, rows := a.view.Item(a.carry.id).Turns[a.carry.turn].Span()
	at.X = nearest((x-b.X)/b.cell-float64(columns)/2, b.columns-columns)
	at.Y = nearest((y-b.Y)/b.cell-float64(rows)/2, b.rows-rows)
	at.Turn = a.carry.turn
	return at
}

func nearest(at float64, last int) int {
	return max(0, min(last, int(math.Round(at))))
}

// The engine has already listed every legal move for the held item.
func (a *screens) moveTo(at engine.Place) engine.Command {
	for _, c := range a.moves {
		if (c.Action == "unequip") == (at.Container == "") && c.Place == at {
			return c
		}
	}
	return engine.Command{}
}

// A drag drops on release. After a click the item stays in hand, and the
// next click puts it down. Missing an item must not close the window.
func (a *app) bagPointer() bool {
	if a.panel != "gear" || len(a.view.Containers) == 0 {
		return false
	}
	z := a.under()
	switch {
	case a.carry.id == 0 && a.in.pressed && z.kind == "piece":
		a.lift(z.id, false)
		a.hear("lift")
	case a.carry.id == 0:
		return z.kind == "" && a.held.kind == ""
	case a.in.released && a.carry.fresh && math.Hypot(a.in.x-a.carry.x, a.in.y-a.carry.y) <= 12:
		a.carry.fresh = false
	case a.in.released && z.kind == "turn":
		a.turnHeld(1)
	case a.in.released:
		a.drop()
	}
	return true
}

func (a *app) drop() {
	_, at, ok := a.aimed()
	move := a.moveTo(at)
	switch {
	case !ok || at == a.view.Item(a.carry.id).Place:
		a.carry = bagHand{}
	case move != engine.Command{}:
		a.stow(move)
	default:
		a.hear("bad_card")
		if a.carry.fresh {
			a.carry = bagHand{}
		}
	}
}

// Every other command closes the panel. Tidying continues, with the focus
// still on the same item.
func (a *app) stow(c engine.Command) {
	a.carry = bagHand{}
	if a.studio != nil {
		a.studio.describe(zone{kind: "move", id: c.Source})
		return
	}
	open := a.controls
	a.commit(c)
	if a.failure == nil {
		a.controls = open
		a.showBackpack(c.Source)
	}
}

// Turn the tray to the item's page, or it would seem to vanish.
func (a *screens) showBackpack(id engine.ID) {
	i := slices.IndexFunc(a.backpack(), func(item engine.Item) bool { return item.ID == id })
	if i >= 0 {
		a.page = a.kit.dialogues[dialog.Inventories+a.view.Inventory].PageOf(i)
	}
}

var arrows = map[binding.Action][2]int{
	binding.Left: {-1, 0}, binding.Right: {1, 0}, binding.Up: {0, -1}, binding.Down: {0, 1},
}

// Next still visits every control. Arrows go to whatever is in that direction.
func (a *app) bagDo(act binding.Action) bool {
	if a.panel != "gear" || len(a.view.Containers) == 0 {
		return false
	}
	way, arrow := arrows[act]
	switch {
	case a.carry.id != 0:
		a.heldDo(act)
	case arrow && a.nav.kind != "":
		a.nav = a.toward(way)
	case act == binding.Confirm && a.nav.kind == "piece":
		a.lift(a.nav.id, true)
		a.hear("lift")
	default:
		return false
	}
	return true
}

// Which keys turn and which ones move depends on what is holding the item.
func (a *app) heldDo(act binding.Action) {
	switch act {
	case binding.TurnRight:
		a.turnHeld(1)
	case binding.TurnLeft:
		a.turnHeld(-1)
	case binding.Confirm:
		a.drop()
	case binding.Left, binding.Right, binding.Up, binding.Down:
		a.slide(arrows[act])
	}
}

// Slide one cell. At the edge, go to the next box in that direction.
func (a *screens) slide(way [2]int) {
	box, at, ok := a.aimed()
	if !ok {
		return
	}
	shape := a.view.Item(a.carry.id).Turns[a.carry.turn]
	x, y := a.stagePlace(box, at, shape)
	next := a.snap(box, x+float64(way[0])*box.cell, y+float64(way[1])*box.cell)
	if next != at {
		a.carry.cursor = next
		return
	}
	// An item bigger than this grid has its middle elsewhere, so the grid
	// itself could look like the next box along.
	others := slices.DeleteFunc(slices.Clone(a.boxes), func(b bagBox) bool { return b.key == box.key })
	var all []zone
	for _, b := range others {
		all = append(all, zone{kind: b.key, x: b.X, y: b.Y, w: b.W, h: b.H})
	}
	if i := closest(all, zone{x: x, y: y}, way); i >= 0 {
		a.carry.cursor = a.snap(others[i], x, y)
	}
}

func (a *screens) toward(way [2]int) zone {
	all, current := a.targets()
	if current < 0 && len(all) > 0 {
		return all[0]
	}
	if current < 0 {
		return a.nav
	}
	if i := closest(all, all[current], way); i >= 0 {
		return all[i]
	}
	return a.nav
}

// Apart is the gap between two spans, or zero where they overlap.
func apart(a, w, b, u float64) float64 { return max(0, b-a-w, a-b-u) }

// Closest prefers whatever is straight ahead, even if it's off centre.
// It returns -1 for nothing.
func closest(all []zone, from zone, way [2]int) int {
	best, found := math.Inf(1), -1
	for i, z := range all {
		dx, dy := z.x+z.w/2-from.x-from.w/2, z.y+z.h/2-from.y-from.h/2
		ahead := dx*float64(way[0]) + dy*float64(way[1])
		aside, off := apart(from.y, from.h, z.y, z.h), math.Abs(dy)
		if way[0] == 0 {
			aside, off = apart(from.x, from.w, z.x, z.w), math.Abs(dx)
		}
		if score := ahead + 2*aside + off/10; ahead > 1 && score < best {
			best, found = score, i
		}
	}
	return found
}
