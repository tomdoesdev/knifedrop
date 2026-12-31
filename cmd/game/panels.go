package main

import (
	"fmt"
	"slices"

	"knifedrop/engine"
)

// Panels register their own hit areas last and retire the controls under them.
func (a *screens) overlay(p pen) {
	a.zones = nil
	if a.panel == "below" {
		a.review(p)
		return
	}
	if a.panel == "gear" {
		a.veil(p, faint(ink, .58))
		a.dialogue(p, "equipment", len(a.view.Gear))
		return
	}
	a.veil(p, faint(ink, .88))
	if a.panel == "loan" {
		a.loan(p)
		return
	}
	if a.panel == "deck" || a.panel == "forgetting" {
		a.deck(p)
		return
	}
	p = p.to(0, a.extra/2)
	switch a.panel {
	case "menu":
		a.menu(p)
	case "redraw":
		a.redraw(p)
	}
	a.link(p, "close", 0, 960, 977, 350, "Back")
}

func (a *screens) available(kind string) bool {
	return slices.ContainsFunc(a.choices, func(c engine.Command) bool { return c.Action == kind })
}

// Secondary controls report the same fitted size as primary buttons.
func (a *screens) link(p pen, kind string, id engine.ID, x, y, w float64, text string) float64 {
	a.panelArea(p, kind, id, x-w/2, y-32, w, 64)
	p.notched(x-w/2, y-32, w, 64, 11, ridge)
	hot := a.highlighted(kind, id)
	p.notched(x-w/2+3, y-29, w-6, 58, 9, pick(hot, slate, ink))
	return p.fitted(label, 28, x, y, w-24, pick(hot, cream, bone), middle, text)
}

func (a *screens) menu(p pen) {
	p.write(bold, 81, 960, 211, bone, middle, "Knifedrop")
	p.write(label, 30, 960, 321, candle, middle, "Click a card for quick play or drag dice into its sockets.")
	p.write(plain, 28, 960, 381, bone, middle, "Right click cancels. Space skips playback. Esc closes a panel.")
	a.link(p, "audio", 0, 960, 506, 352, pick(a.muted, "Sound off", "Sound on"))
	if a.view.Decision != "" {
		a.button(p, "title", 0, 960, 695, 545, "Save & title")
		p.write(label, 26, 960, 803, bone, middle, "Saved after every decision")
	}
}

// The deck is read-only in combat. Outside it the same grid exposes
// only legal upgrades, or the individual copies available to forget.
func (a *screens) deck(p pen) {
	if a.inspect.kind == "improve" {
		a.dialogue(p, "upgrade", len(a.inspectedCard().Upgrades))
		return
	}
	a.dialogue(p, a.panel, len(a.view.Deck))
}

func (a *screens) redraw(p pen) {
	p.write(bold, 60, 960, 163, bone, middle, "Choose cards to redraw")
	p.write(label, 30, 960, 237, candle, middle, "Once this fight   ·   Select none to redraw the whole hand")
	n := 0
	for i, c := range a.view.Combat.Hand {
		x := a.cardX(c.ID)
		y := 360.
		if a.marked[i] == c.ID {
			n++
			y -= 47
		}
		p.to(x-99, y).sized(.90).cardPortrait(c)
		a.panelArea(p, "mark", c.ID, x-99, y, 198, 281)
	}
	txt := pick(n == 0, "Redraw all", fmt.Sprintf("Redraw %d", n))
	a.button(p, "mulligan", 0, 960, 799, 515, txt)
}
