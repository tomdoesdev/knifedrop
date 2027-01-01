package main

import (
	"slices"

	"knifedrop/cmd/game/internal/binding"
	"knifedrop/engine"
)

// Moving the pointer or pressing a button returns control to the mouse.
func (a *screens) receive(in input) {
	if in.x != a.in.x || in.y != a.in.y || in.pressed {
		a.nav = zone{}
		a.carry.keys = false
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
	if all, i := a.targets(); i >= 0 && a.carry.id == 0 {
		z := all[i]
		p.diamond(z.x-10, z.y+z.h/2, 7, candle)
		p.diamond(z.x+z.w+10, z.y+z.h/2, 7, candle)
	}
}

// Focusing lets the keyboard reach every control that a screen draws here, and
// marks the one it's on. The pen has to be the one for the whole stage.
func (a *screens) focusing(p pen, draw func()) {
	first := len(a.zones)
	draw()
	a.focusControls(first)
	a.focusMarker(p)
}

// Only the controls of the screen in front take keyboard focus. The overlay
// clears underlying targets, and portraits stay pointer-only.
func (a *screens) focusControls(start int) {
	for i := start; i < len(a.zones); i++ {
		a.zones[i].focusable = a.zones[i].kind != "inspectOffer"
	}
}

func (z zone) same(b zone) bool { return z.kind == b.kind && z.id == b.id }

// Around grows a target to cover each cell of one item.
func (z zone) around(b zone) zone {
	x, y := min(z.x, b.x), min(z.y, b.y)
	z.w, z.h = max(z.x+z.w, b.x+b.w)-x, max(z.y+z.h, b.y+b.h)-y
	z.x, z.y = x, y
	return z
}

// Use the drawn buttons in reading order. Enter requires deliberate
// focus, and cannot activate a stale button after a screen transition.
func (a *screens) targets() ([]zone, int) {
	var targets []zone
	for _, z := range a.zones {
		if !z.focusable {
			continue
		}
		if last := len(targets) - 1; last >= 0 && targets[last].same(z) {
			targets[last] = targets[last].around(z)
		} else {
			targets = append(targets, z)
		}
	}
	return targets, slices.IndexFunc(targets, a.nav.same)
}

func (a *app) dialogueDo(act binding.Action) bool {
	targets, current := a.targets()
	if len(targets) == 0 {
		return false
	}
	switch act {
	case binding.Next, binding.Right, binding.Down:
		a.nav = targets[(current+1)%len(targets)]
	case binding.Left, binding.Up:
		a.nav = targets[(max(0, current)-1+len(targets))%len(targets)]
	case binding.Confirm:
		if current < 0 {
			return false // nothing is chosen, so the key can mean something else
		}
		a.click(targets[current])
	default:
		return false
	}
	return true
}
