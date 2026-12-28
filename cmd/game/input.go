package main

import (
	"math"
	"slices"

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
	typed    []rune // the letters those made, whatever keyboard it is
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
	seen       float64     // the top of whatever's above it that a tip mustn't cover, or 0
	between    [2]float64  // how high and low a tip can go without covering anything, if that isn't the whole screen
	spread     int         // how many columns a tip can have before it goes outside that
}

// space is where a tip can go, from top to bottom.
func (z zone) space() (from, to float64) {
	if z.between != [2]float64{} {
		return z.between[0], z.between[1]
	}
	return tipTop, tipEnd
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

// pointer is what's under the mouse, and what it's holding.
type pointer struct {
	// Draw builds this list in place. All intervening updates use the
	// last complete frame, even when they outnumber draws.
	last     []zone
	hot      string      // what it's over
	tag      sim.Keyword // the one it's over, on that card
	since    float64
	held     string // what was pressed
	fromX    float64
	fromY    float64
	dragging bool
	quiet    bool // you've just done something, so don't explain anything until the mouse moves
	x, y     float64
}

func (a *ui) zone(z zone) {
	z.y += a.shift
	if z.between != [2]float64{} {
		z.between[0], z.between[1] = z.between[0]+a.shift, z.between[1]+a.shift
	}
	a.ptr.last = append(a.ptr.last, z)
}

// Retire callbacks with their scene. Several updates can run before
// the next Draw, so old hit zones must not activate a second time.
func (ptr *pointer) retire() {
	ptr.last, ptr.held, ptr.hot, ptr.tag, ptr.dragging = nil, "", "", "", false
}

// cover stops anything drawn so far from being pressed.
func (a *ui) cover() {
	clear(a.ptr.last) // discarded closures can otherwise retain an entire previous hand
	a.ptr.last = a.ptr.last[:0]
}

func (a *ui) hot(id string) bool { return a.ptr.hot == id }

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
	if z := first(ptr.last, func(z zone) bool { return z.id == ptr.hot && z.tag == ptr.tag }); z != nil {
		return z
	}
	return named(ptr.last, ptr.hot)
}

func (ptr *pointer) named(id string) *zone { return named(ptr.last, id) }

func named(zones []zone, id string) *zone {
	return first(zones, func(z zone) bool { return z.id == id })
}

// Return the actual entry so callers can update the displayed state.
func first[T any](all []T, matches func(T) bool) *T {
	if i := slices.IndexFunc(all, matches); i >= 0 {
		return &all[i]
	}
	return nil
}

// Keys are tried in declaration order so two simultaneous presses still
// produce just one command, with the same priority on every replay.
type shortcut struct {
	key ebiten.Key
	do  func()
}

func (a *ui) shortcut(actions []shortcut) bool {
	for _, action := range actions {
		if a.pressed(action.key) {
			action.do()
			return true
		}
	}
	return false
}

// playbackInput consumes the skip before it can start a click or drag. Discard
// any earlier press too, since the same zone ID may do something else after a redraw.
func (a *app) playbackInput() {
	a.ptr.held, a.ptr.dragging = "", false
	switch skip := a.in.pressed || a.pressed(ebiten.KeySpace); {
	case a.escaping():
		if skip || a.pressed(ebiten.KeyEnter) {
			a.skipEscape()
		}
	case skip:
		a.hurry()
	}
}

// point works out what the mouse is doing.
func (a *ui) point() {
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
	if fight, ok := a.scene.(*combatScene); moved && ok {
		fight.aimByMouse()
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
func (a *ui) lift() {
	ptr := &a.ptr
	if ptr.held == "" || ptr.dragging || math.Hypot(a.in.x-ptr.fromX, a.in.y-ptr.fromY) < 16 {
		return
	}
	if z := ptr.named(ptr.held); z != nil && z.lift != nil {
		ptr.dragging = true
		z.lift()
	}
}

func (a *ui) release(z *zone) {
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

func (a *ui) pressed(k ebiten.Key) bool {
	return slices.Contains(a.in.keys, k)
}

// Scripted runs use the same input path without polling the real mouse.
func (a *app) read() (input, error) {
	if a.script != nil {
		return a.script.next(a)
	}
	x, y := ebiten.CursorPosition()
	_, scroll := ebiten.Wheel()
	k, left, top := a.fit()
	return input{
		x: (float64(x) - left) / k, y: (float64(y) - top) / k,
		pressed: inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft), released: inpututil.IsMouseButtonJustReleased(ebiten.MouseButtonLeft),
		cancel: inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonRight), keys: inpututil.AppendJustPressedKeys(nil), typed: ebiten.AppendInputChars(nil), scroll: scroll,
	}, nil
}
