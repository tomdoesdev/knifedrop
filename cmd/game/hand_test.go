package main

import (
	"testing"

	"github.com/hajimehoshi/ebiten/v2"

	"knifedrop/cmd/game/internal/dialog"
	"knifedrop/engine"
	"knifedrop/internal/check"
)

// A player has a scene on a screen, and a mouse and a keyboard. Everything goes
// through the same controls as in the real game, so it has to be drawn first.
type playerHands struct {
	*app
	t      *testing.T
	screen *ebiten.Image
}

func handsOn(t *testing.T, lua string) playerHands {
	t.Helper()
	a := sceneGame(t, 1, lua)
	scene := a.run
	a.newRun() // for somewhere to save
	a.run, a.slot.Run = scene, scene
	a.refresh()
	if a.view.Combat != nil {
		a.actors()
	}
	h := playerHands{a, t, ebiten.NewImage(a.resolution(1280, 720, 1))}
	h.Draw(h.screen)
	return h
}

// Find is the middle of a control.
func (h playerHands) find(kind string, id engine.ID) (x, y float64) {
	h.t.Helper()
	for _, z := range h.zones {
		if z.kind == kind && z.id == id {
			return z.x + z.w/2, z.y + z.h/2
		}
	}
	h.t.Fatalf("there’s no %s %d to click", kind, id)
	return 0, 0
}

func (h playerHands) pointAt(kind string, id engine.ID) {
	h.t.Helper()
	x, y := h.find(kind, id)
	h.receive(input{x: x, y: y})
	h.Draw(h.screen)
}

func (h playerHands) clickAt(x, y float64) {
	for _, in := range []input{{x: x, y: y}, {x: x, y: y, pressed: true}, {x: x, y: y, released: true}} {
		h.receive(in)
		h.handle()
		h.Draw(h.screen)
	}
}

// Press is a click, long enough after the last one not to be half of a double-click.
func (h playerHands) press(kind string, id engine.ID) {
	h.t.Helper()
	h.now += 1000
	x, y := h.find(kind, id)
	h.clickAt(x, y)
}

func (h playerHands) keys(all ...ebiten.Key) {
	for _, k := range all {
		pressKeys(h.app, k)
		h.Draw(h.screen)
	}
}

func (h playerHands) isOn(kind string, id engine.ID) {
	h.t.Helper()
	check.ErrorIf(h.t, h.nav.kind != kind || h.nav.id != id, "the keyboard is on %q %d, not %q %d", h.nav.kind, h.nav.id, kind, id)
}

func cellOf(value string) dialog.Cell { return dialog.Cell{Node: &dialog.Node{Value: value}} }
