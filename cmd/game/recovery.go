package main

import "github.com/hajimehoshi/ebiten/v2"

// A failed recording leaves the old controls intact. Once a move is
// recorded, only a retry of the checkpoint can dismiss this notice.
func (a *app) recoverInput() {
	if !a.in.released && !containsEnter(a.in.keys) {
		return
	}
	if a.slot.Slot != nil && a.slot.Dirty() {
		a.failure = a.slot.Retry()
		return
	}
	a.failure = nil
}
func containsEnter(keys []ebiten.Key) bool {
	for _, k := range keys {
		if k == ebiten.KeyEnter {
			return true
		}
	}
	return false
}
func (a *app) saveNotice(p pen) {
	a.veil(p, faint(ink, .88))
	p = p.to(0, a.extra/2)
	dirty := a.slot.Slot != nil && a.slot.Dirty()
	p.fitted(bold, 70, 960, 403, 1490, cream, middle, pick(dirty, "Move recorded · save pending", "Action refused"))
	p.fitted(label, 32, 960, 520, 1570, bone, middle, a.failure.Error())
	a.button(p, "retry", 0, 960, 685, 510, pick(dirty, "Retry save", "Return"))
}
