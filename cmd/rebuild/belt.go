package main

import (
	"fmt"

	"knifedrop/engine"
)

// Allow borrowing a spent die by its owner, independent of what's left
// in the tray. The same ID will sit out the following turn.
func (a *screens) loan(p pen) {
	p.write(bold, 64, 960, 183, bone, middle, "Borrow a die")
	p.fitted(label, 32, 960, 276, 1580, candle, middle, "Roll it again now. It sits out next turn, when you cannot borrow.")
	for i, d := range a.view.Combat.Owned {
		a.link(p, "borrow", d.ID, 960, 419+float64(i)*118, 1190, d.Name+"      "+d.Text)
	}
}

// Keep each tool's selected state visible while choosing its pile.
func (a *screens) belt(p pen) {
	p.box(0, 918, wide, 162, ink)
	p.box(0, 918, wide, 3, ridge)
	a.link(p, "gear", 0, 140, 992, 245, fmt.Sprintf("Equipment   %d", len(a.view.Gear)))
	msg := "Choose a stack"
	if a.tool != "" {
		msg = pick(a.tool == "peek", "Look beneath", "Swap the top two")
	}
	p.fitted(bold, 36, 672, 977, 636, candle, middle, msg)
	p.write(label, 25, 672, 1020, bone, middle, "1–3   Choose     ·     D   Deck     ·     E   Equipment")
	a.toolButton(p, 1095, "peek", "lantern", "Lantern", "L   Look beneath")
	a.toolButton(p, 1496, "swap", "hook", "Hook", "H   Swap top two")
}

func (a *screens) toolButton(p pen, x float64, action, art, name, text string) {
	q := p.to(x, 939)
	if a.available(action) {
		a.area(action, 0, x, 939, 388, 110)
	} else {
		q = q.shaded(.62)
	}
	edge := pick(a.tool == action || a.under().kind == action, candle, ridge)
	q.notched(0, 0, 388, 110, 16, edge)
	q.notched(4, 4, 380, 102, 13, ink)
	q.picture(a.kit.picture("stacks/gear/"+art), 8, 5, 102, 102)
	q.write(bold, 32, 120, 36, candle, left, name)
	q.write(label, 25, 120, 78, bone, left, text)
	remaining := a.view.Hook
	if action == "peek" {
		remaining = a.view.Lantern
	}
	q.write(label, 23, 365, 37, bone, right, pick(remaining, "1/1", "0/1"))
}

func (a *screens) roomControls(p pen, x float64, i int, r engine.Room) {
	if _, ok := a.action("pass", r.ID); ok && a.tool == "" {
		a.link(p, "pass", r.ID, x+157, 199, 134, "× Pass")
	}
	if known := a.view.Below[i]; known.ID != 0 && !a.lifting(i) {
		a.link(p, "below", r.ID, x, 868, 439, "Below · "+known.Name)
	}
}

func (a *screens) trayPrompt(p pen) {
	b := a.view.Combat
	if a.enchanting() {
		p.fitted(label, 24, 169, 822, 222, candle, left, "Choose a die to enchant")
	} else {
		p.fitted(label, 21, 169, 822, 104, fog, left, "Next turn")
		for i := range b.NextDice {
			p.notched(284+float64(i)*18, 815, 14, 17, 3, bone)
		}
	}
}

func (a *screens) combatButtons(p pen) {
	b := a.view.Combat
	a.trayPrompt(p)
	if a.available("borrow") {
		a.link(p, "loan", 0, 128, 999, 155, "+1 Borrow")
	}
	if a.available("ability") {
		a.link(p, "ability", 0, 308, 999, 168, a.view.Ability)
		if a.tool == "ability" {
			p.notched(213, 1034, 185, 39, 4, lamp)
			p.write(label, 22, 306, 1053, ink, middle, "Choose a die")
		}
	}
	if a.available("redraw") {
		a.link(p, "redraw", 0, 1634, 832, 159, "Redraw")
	}
	p.symbol("card", 1757, 831, 23, bone)
	p.write(label, 26, 1783, 832, bone, left, fmt.Sprint(b.Draw))
	p.symbol("clear", 1851, 831, 23, bone)
	p.write(label, 26, 1878, 832, bone, left, fmt.Sprint(b.Discard))
}

// Keep help close to the detail being inspected. A drag or a panel
// already has the player's attention and must never summon a second tip.
func (a *screens) hint(p pen) {
	if a.panel != "" || a.until != 0 || a.held.kind != "" {
		return
	}
	msg := a.detail(a.under())
	if msg == "" {
		return
	}
	w := min(615., a.kit.width(label, 23, msg)+38)
	x := max(14., min(wide-w-14, a.in.x-w/2))
	y := a.in.y - 79
	p.notched(x, y, w, 50, 9, ridge)
	p.notched(x+2, y+2, w-4, 46, 7, ink)
	p.fitted(label, 23, x+w/2, y+25, w-32, cream, middle, msg)
}

func (a *screens) detail(z zone) string {
	switch z.kind {
	case "die":
		return a.dieHint(z.id)
	case "card":
		return a.cardHint(z.id)
	case "ability":
		return a.view.AbilityText
	case "loan":
		return "Roll an extra die now. Roll one fewer next turn."
	case "redraw":
		return "Replace any cards once this fight."
	}
	return ""
}
