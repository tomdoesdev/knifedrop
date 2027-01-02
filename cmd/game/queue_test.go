package main

import (
	"errors"
	"slices"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"

	"knifedrop/engine"
	"knifedrop/internal/check"
)

// Ticks runs the whole update, with these frames next in the queue.
func (a *app) ticks(t *testing.T, n int, frames ...input) {
	t.Helper()
	a.queue.frames = append(a.queue.frames, frames...)
	for range n {
		if a.script == nil && len(a.queue.frames) == 0 {
			a.queue.frames = []input{{x: a.in.x, y: a.in.y}} // the real mouse isn't in a test
		}
		check.NoError(t, a.Update())
	}
}

// Still runs until nothing moves any more.
func (a *app) still(t *testing.T) {
	t.Helper()
	for n := 0; a.busy(); n++ {
		check.FatalIf(t, n > 5000, "still moving: %v", a.running)
		a.ticks(t, 1)
	}
}

// Taken waits until the line has gone in, however much is still moving.
func (a *app) taken(t *testing.T, taken *bool) {
	t.Helper()
	for n := 0; !*taken; n++ {
		check.FatalIf(t, n > 5000, "the line never went in. Still moving: %v", a.running)
		a.ticks(t, 1)
	}
}

func tableGame(t *testing.T) *app {
	t.Helper()
	a := sandboxGame(t)
	a.pixelWidth = wide
	a.newRun()
	return a
}

// Typed leaves one line at the door, and says later if it went in.
func (a *app) typed(play func()) (taken *bool) {
	taken = new(bool)
	a.queue.line = func(ready bool) {
		if ready {
			a.queue.line, *taken = nil, true
			play()
		}
	}
	return taken
}

// Two keys in one frame are one choice, and backing out wins.
func TestFrameIsOneChoice(t *testing.T) {
	a := tableGame(t)
	a.ticks(t, 1, input{keys: []ebiten.Key{ebiten.Key2, ebiten.KeyEscape}})
	check.ErrorIf(t, a.panel != "menu" || a.view.Decision != engine.Table, "entered %s", a.view.Decision)
	a = tableGame(t)
	a.ticks(t, 1, input{keys: []ebiten.Key{ebiten.Key3, ebiten.Key2}})
	check.ErrorIf(t, len(a.run.Recording().Commands) != 1, "chose %d times", len(a.run.Recording().Commands))
}

func TestScriptGivesWholeFrames(t *testing.T) {
	a := tableGame(t)
	a.script = newScript("point 5 6; drag 10 20 30 40; key E")
	var got []input
	for range 12 {
		in, err := a.read()
		check.NoError(t, err)
		got = append(got, in)
	}
	from, to := input{x: 10, y: 20}, input{x: 30, y: 40}
	down, up := from, to
	down.pressed, up.released = true, true
	check.ErrorIf(t, !slices.EqualFunc(got[3:11], []input{{x: 5, y: 6}, from, from, down, to, to, up, to}, sameFrame), "%v", got)
	check.ErrorIf(t, len(got[11].keys) != 1, "no key")
}

func sameFrame(a, b input) bool {
	return a.x == b.x && a.y == b.y && a.pressed == b.pressed && a.released == b.released && slices.Equal(a.keys, b.keys)
}

// A click and a typed line in the same tick are never both played.
func TestMouseGoesFirst(t *testing.T) {
	a := tableGame(t)
	left, right := a.view.Stacks[1].ID, a.view.Stacks[2].ID
	enter, _ := a.action("enter", right)
	offered := false
	taken := a.typed(func() {
		if offered = slices.Contains(a.choices, enter); offered {
			a.commit(enter)
		}
	})
	a.area("enter", left, 0, 0, 100, 100)
	a.held, a.down = a.zones[len(a.zones)-1], true
	a.ticks(t, 1, input{x: 50, y: 50, released: true})
	all := a.run.Recording().Commands
	check.ErrorIf(t, len(all) != 1 || all[0].Source != left || *taken, "%+v, %t", all, *taken)
	a.still(t)
	a.taken(t, taken)
	check.ErrorIf(t, offered, "still offered")
}

// A line waits for a drag, and doesn't cut it off.
func TestLineLeavesADragAlone(t *testing.T) {
	a := busy(t)
	a.pixelWidth = wide
	taken := a.typed(func() { a.act("end", 0) })
	die := a.view.Combat.Rolls[0].ID
	a.area("die", die, 0, 0, 50, 50)
	a.ticks(t, 6, input{pressed: true}, input{x: 5}, input{x: 300}, input{x: 300}, input{x: 300}, input{x: 300})
	check.ErrorIf(t, a.held.id != die || *taken, "the drag was lost")
	a.ticks(t, 1, input{x: 300, released: true})
	a.taken(t, taken)
}

// Tab wins the frame, but the release must still end the drag. Otherwise
// even a later typed command waits forever for a second release.
func TestShortcutOnRelease(t *testing.T) {
	a := busy(t)
	a.still(t)
	id := a.view.Combat.Rolls[0].ID
	a.area("die", id, 0, 0, 50, 50)
	a.ticks(t, 1, input{x: 25, y: 25, pressed: true})
	check.FatalIf(t, a.held.id != id, "didn't pick up the die")
	taken := a.typed(func() {})
	a.ticks(t, 1, input{x: 300, y: 25, released: true, keys: []ebiten.Key{ebiten.KeyTab}})
	check.ErrorIf(t, a.holding() || *taken, "release and shortcut did not finish together")
	a.ticks(t, 1)
	check.ErrorIf(t, !*taken, "still waiting for the drag to end")
}

// A whole step from a script stays together.
func TestLineWaitsForAScriptedClick(t *testing.T) {
	a := tableGame(t)
	a.script = newScript("click 1 1; wait 500")
	a.ticks(t, 1)
	taken := a.typed(func() {})
	for len(a.queue.frames) > 0 {
		check.ErrorIf(t, *taken, "cut into a click")
		a.ticks(t, 1)
	}
	a.taken(t, taken)
}

func TestLineWaitsForMovesAndNotices(t *testing.T) {
	a := busy(t)
	a.pixelWidth = wide
	a.act("end", 0)
	taken := a.typed(func() {})
	for a.busy() {
		check.ErrorIf(t, *taken, "cut into a move")
		a.ticks(t, 1)
	}
	a.taken(t, taken)
	a.failure = errors.New("no")
	taken = a.typed(func() {})
	a.ticks(t, 1)
	check.ErrorIf(t, *taken, "played behind a notice")
	a.ticks(t, 1, input{keys: []ebiten.Key{ebiten.KeyEnter}})
	a.taken(t, taken)
}
