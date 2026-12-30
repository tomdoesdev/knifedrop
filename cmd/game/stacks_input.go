package main

import (
	"fmt"
	"slices"

	"github.com/hajimehoshi/ebiten/v2"

	"knifedrop/player"
	"knifedrop/sim"
)

// Only focus, targeting and transitions live here. Every action, including
// which cards a tool can reach, belongs to the current public frame.
type stackScene struct {
	*runUI
	focus, tool int        // one-based, zero for no selection
	revealed    [3]float64 // end time of each newly exposed face
	health      int        // last settled value, before animation updates the HUD
	message     string
	until       float64
}

func (a *stackScene) selected() bool { return a.tool != 0 }

// Retire both the pressed zone and its callbacks. Two Updates may run
// without a Draw between them when changing tools or pressing Escape.
func (a *stackScene) clearSelection() {
	if a.selected() {
		a.tool = 0
		a.ptr.retire()
	}
}

func (a *stackScene) equipment() *player.Tool {
	if a.selected() {
		return &a.view.Row.Stacks.Tools[a.tool-1]
	}
	return nil
}

// Equip only an item with a legal target. Selecting it again cancels for free.
func (a *stackScene) aim(n int) {
	tools := a.view.Row.Stacks.Tools
	if n == a.tool {
		a.clearSelection()
	} else if n > 0 && n <= len(tools) && readyTool(tools[n-1]) {
		a.ptr.retire()
		a.tool = n
	}
}

func readyTool(t player.Tool) bool {
	return slices.ContainsFunc(t.Targets, func(c *sim.Command) bool { return c != nil })
}

// Bind commands only to the face that produced them. A quick second click
// must not resolve the card that has just replaced it.
func (a *stackScene) action(i int, cmd *sim.Command) func() {
	if cmd == nil || a.revealed[i] > a.now {
		return nil
	}
	return func() { a.do(*cmd) }
}

func (a *stackScene) review(i int) {
	pile := a.view.Row.Stacks.Piles[i]
	if pile.Below != nil && !a.selected() {
		a.push(&peekPanel{a.runUI, pile.Top.Name, *pile.Below})
	}
}

// A new face and a peek are distinguished by copy number. This works
// for duplicate enemies, any item with the same effect and scripted play.
func (a *stackScene) refresh(old *player.Row) {
	a.ptr.retire()
	for i, pile := range a.view.Row.Stacks.Piles {
		a.changed(i, old.Stacks.Piles[i], pile)
	}
	// Report the actual result, including partial healing near full health.
	if gain := a.view.Health - a.health; gain != 0 {
		a.health = a.view.Health
		a.message = fmt.Sprintf("%+d health · %d/%d", gain, a.view.Health, a.view.MaxHealth)
		a.until = a.now + 2300
	}
}

// Both using and passing can expose a new card. Only a swap reliably
// leaves the old face in second place, where it can still be reviewed.
func (a *stackScene) changed(i int, prev, pile player.Stack) {
	switch {
	case prev.Top == nil || pile.Top == nil:
		return
	case prev.Top.Num != pile.Top.Num:
		a.revealed[i] = a.now + 230
		a.message = "Revealed · " + pile.Top.Name
		if pile.Below != nil && pile.Below.Num == prev.Top.Num {
			a.message = "Moved " + pile.Top.Name + " above " + prev.Top.Name
		}
		a.until = a.now + 2300
	case prev.Below == nil && pile.Below != nil:
		a.review(i)
	}
}

func stackZone(kind string, n int) string { return fmt.Sprintf("%s%d", kind, n) }

// Keyboard focus persists until the pointer actually moves.
func (a *stackScene) tick() {
	if a.ptr.quiet || a.top() != nil || a.busy() {
		return
	}
	a.focus = 0
	for i := range a.view.Row.Stacks.Piles {
		n := i + 1
		if a.hot(stackZone("stack", n)) || a.hot(stackZone("pass", n)) || a.hot(stackZone("below", n)) {
			a.focus = n
			return
		}
	}
}

func (a *stackScene) moveFocus(by int) {
	a.ptr.quiet = true
	n := len(a.view.Row.Stacks.Piles)
	if a.focus == 0 && by < 0 {
		a.focus = 1
	}
	a.focus = (a.focus+by+n-1)%n + 1
}

// Keyboard data comes from the equipped slots. Even a renamed or omitted
// item uses the same target selector as a click on its illustration.
func (a *stackScene) keys() {
	if a.shortcut([]shortcut{
		{ebiten.KeyArrowLeft, func() { a.moveFocus(-1) }},
		{ebiten.KeyArrowRight, func() { a.moveFocus(1) }},
		{ebiten.KeyEnter, func() { a.press1(stackZone("stack", a.focus)) }},
		{ebiten.KeyX, func() { a.press1(stackZone("pass", a.focus)) }},
		{ebiten.KeyR, func() { a.press1(stackZone("below", a.focus)) }},
		{ebiten.KeyE, func() { a.press1("gear") }},
	}) {
		return
	}
	tools := a.view.Row.Stacks.Tools
	for i := range tools {
		if a.pressed(toolKey(tools, i)) {
			a.aim(i + 1)
			return
		}
	}
	if i := slices.IndexFunc(numberKeys, a.pressed); i >= 0 {
		a.press1(stackZone("stack", i+1))
	}
}

// Keep the familiar keys on reordered belts. Two items can have the
// same effect, in which case the second needs its own shortcut.
func toolKey(tools []player.Tool, i int) ebiten.Key {
	if i > 0 && tools[0].Effect == tools[i].Effect {
		return ebiten.KeyT
	}
	return styleFor(tools[i]).key
}
