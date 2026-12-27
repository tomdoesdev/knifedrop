package main

import (
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"

	"knifedrop/sim"
)

// input is what the mouse and keyboard have just done.
type input struct {
	x, y     float64 // on the screen, in the pen's steps
	pressed  bool
	released bool
	cancel   bool // the other button
	keys     []ebiten.Key
	scroll   float64
}

// zone is somewhere you can press. They're listed again every time the screen's drawn, so
// they can't be anywhere but where they look like they are.
type zone struct {
	id         string
	x, y, w, h float64
	do         func()      // when you click it
	lift       func()      // when you drag it away
	drop       func()      // when you drag something onto it
	tip        func() *tip // put together only when you're pointing at it
	tag        sim.Keyword // if this is only one keyword on a card
	clear      [2]float64  // the edges of what it's on, if that's wider, so a tip doesn't cover it
}

// edges are where a tip can start.
func (z zone) edges() (left, right float64) {
	if z.clear != [2]float64{} {
		return z.clear[0], z.clear[1]
	}
	return z.x, z.x + z.w
}

func (z zone) has(x, y float64) bool {
	return x >= z.x && x < z.x+z.w && y >= z.y && y < z.y+z.h
}

// tip is what something means, in words. You see it by pointing at something and waiting.
type tip struct {
	body  sim.Description
	title string
	rows  []tipRow
}

type tipRow struct {
	signs sim.Signs
	text  string
}

func says(title string, lines ...string) *tip {
	t := &tip{title: title}
	for _, line := range lines {
		if line != "" {
			t.rows = append(t.rows, tipRow{text: line})
		}
	}
	return t
}

// noting is what a card does, and then what anything it names means.
func noting(name, words string, notes []sim.Note, more ...string) *tip {
	t := says(name, sentence(words))
	for _, n := range notes {
		row := tipRow{text: n.Name + ": " + n.Text}
		if n.Sign.Means != "" { // a keyword has no picture
			row.signs = sim.Signs{n.Sign}
		}
		t.rows = append(t.rows, row)
	}
	t.rows = append(t.rows, says("", more...).rows...)
	return t
}

// describing keeps the same words and values on the face and in the larger tip.
func describing(name, fallback string, words sim.Description, notes []sim.Note, more ...string) *tip {
	if len(words) == 0 {
		return noting(name, fallback, notes, more...)
	}
	t := noting(name, "", notes, more...)
	t.body = words
	return t
}

// saying is a tip that's only words.
func saying(title string, lines ...string) func() *tip {
	return func() *tip { return says(title, lines...) }
}

// pointer is what's under the mouse, and what it's holding.
type pointer struct {
	zones, last []zone
	hot         string      // what it's over
	tag         sim.Keyword // the one it's over, on that card
	since       float64
	held        string // what was pressed
	fromX       float64
	fromY       float64
	dragging    bool
	quiet       bool // you've just done something, so don't explain anything until the mouse moves
	x, y        float64
}

func (a *app) zone(z zone) { a.ptr.zones = append(a.ptr.zones, z) }

// cover stops anything drawn so far from being pressed.
func (a *app) cover() { a.ptr.zones = a.ptr.zones[:0] }

func (a *app) hot(id string) bool { return a.ptr.hot == id }

func (ptr *pointer) under(x, y float64) *zone {
	for i := len(ptr.last) - 1; i >= 0; i-- {
		if ptr.last[i].has(x, y) {
			return &ptr.last[i]
		}
	}
	return nil
}

// pointedAt is the zone the mouse is in now. A keyword's zone has the same ID as its card's, so this
// looks for that one first.
func (ptr *pointer) pointedAt() *zone {
	for i := range ptr.zones {
		if z := &ptr.zones[i]; z.id == ptr.hot && z.tag == ptr.tag {
			return z
		}
	}
	return named(ptr.zones, ptr.hot)
}

func (ptr *pointer) named(id string) *zone { return named(ptr.last, id) }

func named(zones []zone, id string) *zone {
	for i := range zones {
		if zones[i].id == id {
			return &zones[i]
		}
	}
	return nil
}

// playbackInput consumes the skip before it can start a click or drag. Discard
// any earlier press too, since the same zone ID may do something else after a redraw.
func (a *app) playbackInput() {
	a.ptr.held, a.ptr.dragging = "", false
	if a.in.pressed || a.pressed(ebiten.KeySpace) {
		a.hurry()
	}
}

// point works out what the mouse is doing.
func (a *app) point() {
	ptr, in := &a.ptr, a.in
	z, moved := ptr.under(in.x, in.y), ptr.moves(in.x, in.y, a.now)
	hot := ""
	ptr.tag = ""
	if z != nil {
		hot, ptr.tag = z.id, z.tag
	}
	if hot != ptr.hot {
		ptr.hot, ptr.since = hot, a.now
	}
	if moved {
		a.aimByMouse()
	}
	if in.pressed {
		ptr.held, ptr.fromX, ptr.fromY, ptr.dragging = hot, in.x, in.y, false
	}
	a.lift()
	if in.released {
		a.release(z)
	}
}

// moves is whether the mouse has really gone anywhere.
func (ptr *pointer) moves(x, y, now float64) bool {
	if math.Hypot(x-ptr.x, y-ptr.y) <= 3 {
		return false
	}
	ptr.x, ptr.y = x, y
	if ptr.quiet {
		ptr.quiet, ptr.since = false, now
	}
	return true
}

// lift starts dragging, once you've moved far enough to mean it.
func (a *app) lift() {
	ptr := &a.ptr
	if ptr.held == "" || ptr.dragging || math.Hypot(a.in.x-ptr.fromX, a.in.y-ptr.fromY) < 16 {
		return
	}
	if z := ptr.named(ptr.held); z != nil && z.lift != nil {
		ptr.dragging = true
		z.lift()
	}
}

func (a *app) release(z *zone) {
	ptr := &a.ptr
	held, dragged := ptr.held, ptr.dragging
	ptr.held, ptr.dragging = "", false
	switch {
	case dragged:
		if z != nil && z.drop != nil {
			z.drop()
			return
		}
		a.letGo()
	case z != nil && z.id == held && z.do != nil:
		a.click(z)
	}
}

func (a *app) pressed(k ebiten.Key) bool {
	for _, each := range a.in.keys {
		if each == k {
			return true
		}
	}
	return false
}

// read is the real mouse and keyboard.
func (a *app) read() input {
	x, y := ebiten.CursorPosition()
	k, left, top := a.fit()
	return input{
		x: (float64(x) - left) / k, y: (float64(y) - top) / k,
		pressed: inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft), released: inpututil.IsMouseButtonJustReleased(ebiten.MouseButtonLeft),
		cancel: inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonRight), keys: inpututil.AppendJustPressedKeys(nil), scroll: scrolled(),
	}
}

func scrolled() float64 {
	_, y := ebiten.Wheel()
	return y
}
