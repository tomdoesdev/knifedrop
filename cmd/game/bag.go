package main

import (
	"fmt"
	"image/color"
	"slices"

	"knifedrop/cmd/game/internal/binding"
	"knifedrop/cmd/game/internal/dialog"
	"knifedrop/engine"
)

// A slot, a grid and the backpack share their drawing and hit testing.
// The tray has no key, just as an item in the backpack's place names no container.
type bagBox struct {
	key           string
	dialog.Rect           // in stage units
	cell          float64 // zero for a slot or the tray, which take the whole box
	columns, rows int
}

func (b bagBox) contains(x, y float64) bool {
	return x >= b.X && y >= b.Y && x < b.X+b.W && y < b.Y+b.H
}

// The equipment list remains for a class whose gear always works.
func (a *screens) equipment(p pen) {
	a.boxes = a.boxes[:0]
	if len(a.view.Containers) == 0 {
		a.dialogue(p, "equipment", len(a.view.Gear))
		return
	}
	a.dialogue(p, dialog.Inventories+a.view.Inventory, len(a.backpack()))
	a.carried(p)
}

func (a *screens) backpack() []engine.Item { return a.inside("") }

func (a *screens) inside(key string) []engine.Item {
	var out []engine.Item
	for _, item := range a.view.Gear {
		if item.Place.Container == key {
			out = append(out, item)
		}
	}
	return out
}

// Record where a box was drawn, so a drop lands exactly where it looks.
func (a *screens) boxed(p pen, b bagBox, w, h float64) {
	left, top := p.m.Apply(0, 0)
	right, bottom := p.m.Apply(w, h)
	unit := wide / float64(a.pixelWidth)
	b.Rect = dialog.Rect{X: left * unit, Y: top * unit, W: (right - left) * unit, H: (bottom - top) * unit}
	b.cell *= b.W / w
	a.boxes = append(a.boxes, b)
}

func (a *screens) container(p pen, c dialog.Cell) {
	n := c.Node
	box := a.view.Container(n.Value)
	p.fitted(label, 28, 0, -c.H/2+16, c.W, aqua, middle, pick(n.Kind == "backpack", "Backpack · does nothing until placed", box.Name))
	p = p.to(0, dialog.CaptionHeight/2)
	switch n.Kind {
	case "slot":
		a.slot(p, n, c.W)
	case "grid":
		a.grid(p, box, float64(n.Cell))
	default:
		a.backpackTray(p, n)
	}
}

func (a *screens) slot(p pen, n *dialog.Node, width float64) {
	h := float64(n.Height)
	w := min(width, h*1.5)
	p = p.to(-w/2, -h/2)
	a.boxed(p, bagBox{key: n.Value}, w, h)
	p.hollow(w, h)
	for _, item := range a.inside(n.Value) {
		a.panelArea(p, "piece", item.ID, 0, 0, w, h)
		a.tile(p.to(8, 8), item, w-16, h-16)
	}
}

func (a *screens) grid(p pen, box engine.Container, u float64) {
	w, h := u*float64(box.Columns), u*float64(box.Rows)
	p = p.to(-w/2, -h/2)
	a.boxed(p, bagBox{key: box.Key, cell: u, columns: box.Columns, rows: box.Rows}, w, h)
	for _, c := range box.Cells {
		p.to(float64(c.X)*u+2, float64(c.Y)*u+2).hollow(u-4, u-4)
	}
	for _, item := range a.inside(box.Key) {
		if item.ID == a.carry.id {
			continue
		}
		for _, c := range item.Cells() {
			a.panelArea(p, "piece", item.ID, float64(c.X)*u, float64(c.Y)*u, u, u)
		}
		p.piece(item, item.Cells(), u, a.pieceEdge(item))
	}
}

// Only the current page of the backpack is on the table.
func (a *screens) backpackTray(p pen, n *dialog.Node) {
	u := float64(n.Cell)
	w, h := u*float64(n.Columns), u*float64(n.Rows)
	p = p.to(-w/2, -h/2)
	a.boxed(p, bagBox{}, w, h)
	p.hollow(w, h)
	items := a.backpack()
	size := n.Columns * n.Rows
	first := max(0, min(a.page, (len(items)-1)/size)) * size
	for i, item := range items[first:min(first+size, len(items))] {
		q := p.to(float64(i%n.Columns)*u+6, float64(i/n.Columns)*u+6)
		a.panelArea(q, "piece", item.ID, 0, 0, u-12, u-12)
		a.tile(q, item, u-12, u-12)
	}
	if len(items) == 0 {
		p.fitted(label, 26, w/2, h/2, w-24, fog, middle, "Your backpack is empty")
	}
}

func (p pen) hollow(w, h float64) {
	p.notched(0, 0, w, h, 8, boneBlack)
	p.notched(2, 2, w-4, h-4, 7, ink)
}

func (a *screens) pieceEdge(item engine.Item) color.RGBA {
	return pick(a.carry.id == 0 && a.highlighted("piece", item.ID), cream, lamp)
}

// A slot ignores the shape, so show the picture as large as it goes. The
// small mark in the corner says how much of a grid the item would take.
func (a *screens) tile(p pen, item engine.Item, w, h float64) {
	if item.ID == a.carry.id {
		return
	}
	p.notched(0, 0, w, h, 8, a.pieceEdge(item))
	p.notched(3, 3, w-6, h-6, 7, trayFloor)
	size := min(w, h) - 14
	p.itemPicture(item, w/2, h/2, size)
	shape := item.Turns[0]
	columns, rows := shape.Span()
	u := min(12, size*.3/float64(max(columns, rows)))
	corner := p.to(w-10-u*float64(columns), h-10-u*float64(rows))
	corner.box(-4, -4, u*float64(columns)+8, u*float64(rows)+8, trayFloor)
	for _, c := range shape {
		corner.box(float64(c.X)*u+1, float64(c.Y)*u+1, u-2, u-2, candle)
	}
}

func (p pen) itemPicture(item engine.Item, x, y, size float64) {
	if art := p.kit.picture("items/" + item.Art); art != nil {
		p.picture(art, x-size/2, y-size/2, size, size)
		return
	}
	p.symbol("tool", x, y, size*.65, bone)
}

// One joined outline with the square picture in the widest part of it.
func (p pen) piece(item engine.Item, cells engine.Shape, u float64, edge color.RGBA) {
	p.joined(cells, u, 4, edge)
	p.joined(cells, u, 8, trayFloor)
	x, y, size := widest(cells)
	p.itemPicture(item, x*u, y*u, float64(size)*u-22)
}

// Overlap neighbours by a little, or a faint seam shows between them.
func (p pen) joined(cells engine.Shape, u, in float64, c color.RGBA) {
	for _, at := range cells {
		right, down, both := neighbours(cells, at)
		x, y, side := float64(at.X)*u+in, float64(at.Y)*u+in, u-2*in
		p.box(x, y, pick(right, u+1, side), side, c)
		p.box(x, y, side, pick(down, u+1, side), c)
		if both {
			p.box(x, y, u+1, u+1, c)
		}
	}
}

func neighbours(cells engine.Shape, at engine.Cell) (right, down, both bool) {
	right = slices.Contains(cells, engine.Cell{X: at.X + 1, Y: at.Y})
	down = slices.Contains(cells, engine.Cell{X: at.X, Y: at.Y + 1})
	return right, down, right && down && slices.Contains(cells, engine.Cell{X: at.X + 1, Y: at.Y + 1})
}

// Widest is the middle and size of the largest square in the shape. If
// several tie, use the one nearest the middle. A plain box needs no search.
func widest(cells engine.Shape) (x, y float64, size int) {
	if x, y, size, ok := oblong(cells); ok {
		return x, y, size
	}
	for size = 8; size > 1; size-- {
		if x, y, ok := square(cells, size); ok {
			return x, y, size
		}
	}
	x, y, _ = square(cells, 1)
	return x, y, 1
}

func oblong(cells engine.Shape) (x, y float64, size int, ok bool) {
	x, y = middleOf(cells)
	left, top := cells[0].X, cells[0].Y
	for _, c := range cells {
		left, top = min(left, c.X), min(top, c.Y)
	}
	w, h := cells.At(-left, -top).Span()
	return x, y, min(w, h), len(cells) == w*h
}

func square(cells engine.Shape, size int) (x, y float64, ok bool) {
	midX, midY := middleOf(cells)
	best := 1e9
	for _, at := range cells {
		u, v := float64(at.X)+float64(size)/2, float64(at.Y)+float64(size)/2
		if away := (u-midX)*(u-midX) + (v-midY)*(v-midY); away < best && block(size).At(at.X, at.Y).Within(cells) {
			x, y, ok, best = u, v, true, away
		}
	}
	return x, y, ok
}

func block(size int) engine.Shape {
	var s engine.Shape
	for i := range size * size {
		s = append(s, engine.Cell{X: i % size, Y: i / size})
	}
	return s
}

func middleOf(cells engine.Shape) (x, y float64) {
	for _, c := range cells {
		x, y = x+float64(c.X)+.5, y+float64(c.Y)+.5
	}
	return x / float64(len(cells)), y / float64(len(cells))
}

// CarriedAt is the pointer. While that's asleep, the item stays where it was
// picked up.
func (a *screens) carriedAt() (x, y float64) {
	if a.in.x == nowhere {
		return a.carry.x, a.carry.y
	}
	return a.in.x, a.in.y
}

// The held item snaps to the cells it would take. A cross as well as the
// colour says that it can't go there.
func (a *screens) carried(p pen) {
	item := a.view.Item(a.carry.id)
	if item.ID == 0 {
		return
	}
	shape := item.Turns[a.carry.turn]
	box, at, ok := a.aimed()
	if !ok {
		columns, rows := shape.Span()
		u := a.largestCell()
		x, y := a.carriedAt()
		p.to(x+(a.carry.dx-float64(columns)/2)*u, y+(a.carry.dy-float64(rows)/2)*u).piece(item, shape, u, cream)
		return
	}
	legal := at == item.Place || a.moveTo(at) != engine.Command{}
	edge := pick(legal, green, red)
	if box.cell > 0 {
		p.to(box.X, box.Y).piece(item, shape.At(at.X, at.Y), box.cell, edge)
	} else {
		size := min(box.W, box.H)
		q := p.to(box.X+(box.W-size)/2, box.Y+(box.H-size)/2)
		q.notched(4, 4, size-8, size-8, 8, edge)
		q.notched(8, 8, size-16, size-16, 7, trayFloor)
		q.itemPicture(item, size/2, size/2, size-28)
	}
	if !legal {
		x, y := a.stagePlace(box, at, shape)
		p.symbol("no", x, y, 64, red)
	}
}

func (a *screens) largestCell() float64 {
	u := 72.
	for _, b := range a.boxes {
		u = max(u, b.cell)
	}
	return u
}

// StagePlace is the middle of an item in a box.
func (a *screens) stagePlace(b bagBox, at engine.Place, shape engine.Shape) (x, y float64) {
	if b.cell == 0 {
		return b.X + b.W/2, b.Y + b.H/2
	}
	columns, rows := shape.Span()
	return b.X + (float64(at.X)+float64(columns)/2)*b.cell, b.Y + (float64(at.Y)+float64(rows)/2)*b.cell
}

// The details follow the held item, then whichever one has focus.
func (a *screens) pieceDetail(field string) string {
	item := a.view.Item(a.carry.id)
	if item.ID == 0 {
		item = a.view.Item(a.focusedPiece())
	}
	if item.ID == 0 {
		return pick(field == "detail.name", "Equipment", fmt.Sprintf("Click or drag an item to move it. %s turns it.", a.turnKeys(binding.Dragging)))
	}
	if field == "detail.name" {
		return item.Name + pick(item.Kind == "", "", " · "+item.Kind)
	}
	return item.Text + a.swapNote(item)
}

func (a *screens) turnKeys(p binding.Place) string {
	return a.binds.Label(p, binding.TurnLeft) + " or " + a.binds.Label(p, binding.TurnRight)
}

// While an item is held, its button says which keys turn it now.
func (a *screens) buttonText(kind, text string) string {
	if kind != "turn" || a.carry.id == 0 {
		return text
	}
	return text + "   ·   " + a.turnKeys(a.where())
}

func (a *screens) swapNote(item engine.Item) string {
	_, at, ok := a.aimed()
	if a.carry.id == 0 || !ok {
		return ""
	}
	if other, swaps := a.view.Displaced(a.moveTo(at)); swaps {
		return fmt.Sprintf(" Moves %s out of the way.", other.Name)
	}
	return ""
}

// Note adds a warning to what something does.
func note(shown bool, text string) string { return pick(shown, "\n"+text, "") }

func (a *screens) focusedPiece() engine.ID {
	focus := a.focused()
	return pick(focus.kind == "piece", focus.id, 0)
}

// Compare a class's containers with its window before a run can start, so an
// author never finds out from an item that has disappeared.
func checkInventories(needs []engine.Inventory, sheets map[string]dialog.Sheet) error {
	for _, need := range needs {
		sheet, ok := sheets[dialog.Inventories+need.Window]
		if !ok {
			return fmt.Errorf("ui/inventory.lua: %s needs a window called %s", need.Class, need.Window)
		}
		if err := covers(need, sheet.Containers()); err != nil {
			return fmt.Errorf("ui/inventory.lua: %s: %w", need.Window, err)
		}
	}
	return nil
}

func covers(need engine.Inventory, shown []dialog.Node) error {
	for _, box := range need.Containers {
		i := slices.IndexFunc(shown, func(n dialog.Node) bool { return n.Value == box.Key })
		if i < 0 {
			return fmt.Errorf("no place for %s, which %s has", box.Key, need.Class)
		}
		if !shown[i].Fits(box.Slot, box.Columns, box.Rows) {
			return fmt.Errorf("%s is the wrong kind or too small for what %s has", box.Key, need.Class)
		}
	}
	if len(shown) != len(need.Containers) {
		return fmt.Errorf("shows something that %s doesn't have", need.Class)
	}
	return nil
}
