package main

import (
	"github.com/hajimehoshi/ebiten/v2"

	"knifedrop/engine"
)

// Moving the pointer or pressing a button returns control to the mouse.
func (a *screens) receive(in input) {
	if in.x != a.in.x || in.y != a.in.y || in.pressed {
		a.nav = zone{}
	}
	a.in = in
}

// Follow the action across resizes so focus stays on the same copy.
func (a *screens) highlighted(kind string, id engine.ID) bool {
	focus := a.nav
	if focus.kind == "" {
		focus = a.under()
	}
	return focus.kind == kind && focus.id == id
}

// Mark keyboard focus with a shape as well as a tint. Read fresh bounds
// so that moving or rescaling a panel never leaves a marker behind.
func (a *screens) focusMarker(p pen) {
	if a.nav.kind == "" {
		return
	}
	for _, z := range a.zones {
		if z.kind == a.nav.kind && z.id == a.nav.id {
			p.diamond(z.x-10, z.y+z.h/2, 7, candle)
			p.diamond(z.x+z.w+10, z.y+z.h/2, 7, candle)
			return
		}
	}
}

// Only controls registered by the drawn dialogue take keyboard focus.
// The overlay clears underlying targets, and portraits stay pointer-only.
func (a *screens) focusControls(start int) {
	for i := start; i < len(a.zones); i++ {
		a.zones[i].focusable = a.zones[i].kind != "inspectOffer"
	}
}

// Use the drawn buttons in reading order. Enter requires deliberate
// focus, and cannot activate a stale button after a screen transition.
func (a *screens) targets() ([]zone, int) {
	var targets []zone
	current := -1
	for _, z := range a.zones {
		if !z.focusable {
			continue
		}
		if a.nav.kind == z.kind && a.nav.id == z.id {
			current = len(targets)
		}
		targets = append(targets, z)
	}
	return targets, current
}

func (a *app) dialogueKey(k ebiten.Key) bool {
	targets, current := a.targets()
	if len(targets) == 0 {
		return false
	}
	switch k {
	case ebiten.KeyTab, ebiten.KeyArrowRight, ebiten.KeyArrowDown:
		a.nav = targets[(current+1)%len(targets)]
	case ebiten.KeyArrowLeft, ebiten.KeyArrowUp:
		a.nav = targets[(max(0, current)-1+len(targets))%len(targets)]
	case ebiten.KeyEnter:
		if current >= 0 {
			a.click(targets[current])
		}
	default:
		return false
	}
	return true
}
