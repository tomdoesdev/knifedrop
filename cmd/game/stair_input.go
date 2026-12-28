package main

import (
	"fmt"
	"slices"

	"github.com/hajimehoshi/ebiten/v2"

	"knifedrop/player"
	"knifedrop/sim"
)

type stairScene struct {
	*runUI
	scout    func(sim.Command) player.Ahead
	stair    stairInput
	carrying int // the card in hand, by copy number
}

func (a *stairScene) selected() bool  { return a.carrying != 0 }
func (a *stairScene) clearSelection() { a.carrying = 0 }

// Drafts live in the simulation. Only pointer intent, animation and a
// disposable preview of the focused command belong to the screen.
type stairInput struct {
	focus       int
	slide       *stairSlide
	place, hand int
	forecast    player.Ahead
	rooms       []roomLight
}

// roomLight is how a room looks for now, on its way to how it should.
type roomLight struct{ light, raised float64 }

// lightAt and raisedAt are from 0 to 1.
func (s *stairInput) lightAt(n int) float64 { return s.roomAt(n).light }
func (s *stairInput) roomAt(n int) roomLight {
	if n > len(s.rooms) {
		return roomLight{light: litOpen}
	}
	return s.rooms[n-1]
}

// lightRooms eases every room towards how it should look. The first time, they start there.
func (a *stairScene) lightRooms() {
	by, places := min(1, a.dt/80), len(a.view.Row.Places)
	if len(a.stair.rooms) != places || a.prefs.Still {
		a.stair.rooms, by = make([]roomLight, places), 1
	}
	for i := range a.stair.rooms {
		s := &a.stair.rooms[i]
		s.light += (a.lightOn(i+1) - s.light) * by
		s.raised += (pick(a.pointed() == i+1, 1.0, 0) - s.raised) * by
	}
}

type stairSlide struct {
	row, slot     int
	card          player.RowCard
	start, amount float64
	reverse       bool
}

// Compare accepted views rather than clicks. This also animates keyboard
// picks and leaves restored games at rest, without replaying a transition.
func (a *stairScene) refresh(old *player.Row) {
	a.stair = stairInput{rooms: a.stair.rooms}
	r := a.view.Row
	before, after := len(old.Stair.Picks), len(r.Stair.Picks)
	if before == after || a.prefs.Still {
		return
	}
	chosen := pick(before > after, old, r)
	row := max(before, after) - 1
	slot := chosen.Stair.Picks[row].Place
	a.stair.slide = &stairSlide{row: row, slot: slot, card: *chosen.Places[slot-1].Card, start: a.now, reverse: before > after}
}

// Advance only on Update. A stale zone still carries the original slot,
// which the simulation rejects if another pick was accepted first.
func (a *stairScene) tick() {
	a.lightRooms()
	if m := a.stair.slide; m != nil {
		t := min(1., (a.now-m.start)/230)
		m.amount = t * t * (3 - 2*t)
		if t == 1 || a.prefs.Still {
			a.stair.slide = nil
		}
		return
	}
	if a.ptr.quiet || a.top() != nil || a.busy() {
		return
	}
	a.hoverStair()
}

func (a *stairScene) hoverStair() {
	for i := range a.view.Row.Places {
		if a.hot(stairID(i + 1)) {
			a.stair.focus = i + 1
			return
		}
	}
	a.stair.focus = 0
}

func stairID(n int) string { return fmt.Sprintf("slot%d", n) }

// Tab cycles the hand, including the empty selection. The same monster
// can replace an open slot or force a locked one, never both on one slot.
func (a *stairScene) keys() {
	if a.stair.slide != nil {
		return
	}
	undo := func() { a.press1("undo") }
	a.shortcut([]shortcut{
		{ebiten.KeyZ, undo}, {ebiten.KeyBackspace, undo},
		{ebiten.KeyEnter, func() { a.press1(pick(a.offers(sim.CommitLine) != nil, "go", stairID(a.stair.focus))) }},
		{ebiten.KeyTab, a.nextHand},
		{ebiten.KeyArrowLeft, func() { a.focusSlot(-1) }},
		{ebiten.KeyArrowRight, func() { a.focusSlot(1) }},
	})
}

func (a *stairScene) nextHand() {
	hand := a.view.Row.Hand
	next := slices.IndexFunc(hand, func(c player.RowCard) bool { return c.Num == a.carrying }) + 1
	a.carrying = 0
	if next < len(hand) {
		a.carrying = hand[next].Num
	}
	a.focusSlot(1)
}

func (a *stairScene) focusSlot(dir int) {
	r := a.view.Row
	a.ptr.quiet = true
	first := len(r.Stair.Picks)*r.Wide + 1
	i := a.stair.focus - first
	if i < 0 || i >= r.Wide {
		i = pick(dir > 0, -1, 0)
	}
	for range r.Wide {
		i = (i + dir + r.Wide) % r.Wide
		if _, ok := r.Stair.Action(first+i, a.carrying); ok {
			a.stair.focus = first + i
			return
		}
	}
	a.stair.focus = 0
}

// Recompute on a changed target only. refresh invalidates this cache
// for every accepted edit, including equipment and fragments.
func (a *stairScene) stairAhead() (player.Ahead, bool) {
	r := a.view.Row
	c, ok := r.Stair.Action(a.stair.focus, a.carrying)
	if !ok || a.busy() || a.stair.slide != nil {
		return r.Ahead, false
	}
	if a.stair.place != c.Place || a.stair.hand != c.Num {
		a.stair.forecast = a.scout(c)
		a.stair.place, a.stair.hand = c.Place, c.Num
	}
	return a.stair.forecast, true
}
