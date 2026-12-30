package main

import (
	"fmt"
	"slices"

	"knifedrop/engine"
)

// Panels register their own hit areas last and retire the controls under them.
func (a *screens) overlay(p pen) {
	a.veil(p, faint(ink, .88))
	a.zones = nil
	switch a.panel {
	case "loan":
		a.loan(p)
	case "payments":
		a.payments(p)
	case "menu":
		a.menu(p)
	case "deck", "forgetting":
		a.deck(p)
	case "gear":
		a.gear(p)
	case "redraw":
		a.redraw(p)
	case "below":
		a.review(p)
	}
	a.link(p, "close", 0, 960, 977, 350, "Back")
}

func (a *screens) available(kind string) bool {
	return slices.ContainsFunc(a.choices, func(c engine.Command) bool { return c.Action == kind })
}

func (a *screens) link(p pen, kind string, id engine.ID, x, y, w float64, text string) {
	a.area(kind, id, x-w/2, y-32, w, 64)
	p.notched(x-w/2, y-32, w, 64, 11, ridge)
	hot := a.under().kind == kind && a.under().id == id
	p.notched(x-w/2+3, y-29, w-6, 58, 9, pick(hot, slate, ink))
	p.fitted(label, 28, x, y, w-24, pick(hot, cream, bone), middle, text)
}

func (a *screens) menu(p pen) {
	p.write(bold, 81, 960, 211, bone, middle, "Knifedrop")
	p.write(label, 30, 960, 321, candle, middle, "Drag a die to a card, then click your target.")
	p.write(plain, 28, 960, 381, bone, middle, "Right click cancels. Space skips playback. Esc closes a panel.")
	a.link(p, "audio", 0, 960, 506, 352, pick(a.muted, "Sound off", "Sound on"))
	if a.view.Decision != "" {
		a.button(p, "title", 0, 960, 695, 545, "Save & title")
		p.write(label, 26, 960, 803, bone, middle, "Saved after every decision")
	}
}

func (a *screens) review(p pen) {
	for _, r := range a.view.Below {
		if r.ID == a.focus {
			a.room(p.to(710, 157), r)
		}
	}
}

func (a *screens) gear(p pen) {
	p.write(bold, 67, 960, 180, bone, middle, "Equipment")
	if len(a.view.Gear) == 0 {
		p.write(label, 34, 960, 357, fog, middle, "No equipment found yet.")
	}
	for i, g := range a.view.Gear {
		y := 343 + float64(i)*124
		p.write(bold, 39, 960, y, candle, middle, g.Name)
		p.write(plain, 31, 960, y+59, bone, middle, g.Text)
	}
}

func (a *screens) deck(p pen) {
	if a.focus != 0 {
		a.branches(p)
		return
	}
	forget := a.panel == "forgetting"
	title := pick(forget, "Choose a card to forget", "Your deck")
	p.write(bold, 62, 960, 105, cream, middle, title)
	if a.available("upgrade") && !forget {
		p.write(label, 30, 960, 192, candle, middle, "Select a card to spend one upgrade")
	}
	a.deckPage(p, forget)
}

func (a *screens) deckPage(p pen, forget bool) {
	start := 8 * a.page
	cards := a.view.Deck
	if start > 0 {
		a.link(p, "page", engine.ID(a.page-1), 520, 977, 240, "Previous")
	}
	if start+8 < len(cards) {
		a.link(p, "page", engine.ID(a.page+1), 1400, 977, 240, "Next")
	}
	for i, c := range cards[start:min(len(cards), start+8)] {
		a.deckCard(p, i, c, forget)
	}
}

func (a *screens) deckCard(p pen, i int, c engine.Card, forget bool) {
	x, y := 462+332*float64(i%4), 230+350*float64(i/4)
	a.face(p.to(x-99, y).sized(.9), c)
	if forget {
		a.link(p, "forget", c.ID, x, y+309, 203, "Forget")
		return
	}
	if _, ok := a.action("upgrade", c.ID); ok {
		a.link(p, "improve", c.ID, x, y+309, 215, "Upgrade")
	}
}

func (a *screens) branches(p pen) {
	p.write(bold, 61, 960, 160, bone, middle, "Choose one upgrade")
	p.write(label, 32, 960, 244, candle, middle, "Costs one upgrade   ·   Changes this copy only")
	for _, card := range a.view.Deck {
		if card.ID != a.focus {
			continue
		}
		for i, b := range card.Upgrades {
			x := 700 + float64(i)*520
			a.face(p.to(x-149, 314).sized(1.35), b)
			a.button(p, "branch", engine.ID(i+1), x, 820, 444, b.Name)
		}
	}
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
		a.face(p.to(x-99, y).sized(.90), c)
		a.area("mark", c.ID, x-99, y, 198, 281)
	}
	txt := pick(n == 0, "Redraw all", fmt.Sprintf("Redraw %d", n))
	a.button(p, "mulligan", 0, 960, 799, 515, txt)
}

func (a *screens) pickCard(p pen) {
	a.backdrop(p, "halls/"+a.view.Hall, 8)
	a.veil(p, faint(ink, .74))
	p.write(bold, 68, 960, 186, bone, middle, "Keep one")
	for i, c := range a.view.Offers {
		x := 525 + 435*float64(i)
		a.face(p.to(x-165, 300).sized(1.5), c)
		a.button(p, "keep", c.ID, x, 866, 328, "Keep")
		if cmd, ok := a.action("keep", c.ID); ok {
			p.fitted(label, 25, x, 951, 410, candle, middle, stakes(a.forecast(cmd)))
		}
	}
}
