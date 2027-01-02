package main

import (
	"fmt"
	"math"

	"knifedrop/engine"
)

// Pass wins the hit test before lighting the face. Draw the reminder
// last so the light underneath cannot obscure a known card's name.
func (a *screens) roomControls(p pen, i int, r engine.Room) {
	if _, ok := a.action("pass", r.ID); ok && !a.tools.aiming {
		a.link(p, "pass", r.ID, 407, 53, 134, "× Pass")
	}
	if a.roomHovered(r.ID) {
		a.roomAura(p, r.Kind)
	}
	if known := a.view.Below[i]; known.ID != 0 && !a.lifting(i) {
		a.link(p, "below", r.ID, 250, 722, 439, "Below · "+known.Name)
	}
}

func (a *screens) combatButtons(p pen) {
	b := a.view.Combat

	if a.available("redraw") {
		a.link(p, "redraw", 0, 1634, 832+a.buttonDrop(), 159, "Redraw")
	}
	p = p.to(0, a.buttonDrop())
	p.symbol("card", 1757, 831, 23, bone)
	p.write(label, 26, 1783, 832, bone, left, fmt.Sprint(b.Draw))
	p.symbol("clear", 1851, 831, 23, bone)
	p.write(label, 26, 1878, 832, bone, left, fmt.Sprint(b.Discard))
	if b.Gone > 0 {
		p.symbol("forget", 1851, 788, 23, bone)
		p.write(label, 26, 1878, 789, bone, left, fmt.Sprint(b.Gone))
	}
}

// Keep help close to the detail being inspected. A drag or a panel
// already has the player's attention and must never summon a second tip.
func (a *screens) hint(p pen) {
	if a.panel != "" || a.until != 0 || a.held.kind != "" {
		return
	}
	target := a.under()
	msg := a.detail(target)
	if msg == "" {
		return
	}
	w := min(615., a.kit.width(label, 23, msg)+38)
	x := max(14., min(wide-w-14, a.in.x-w/2))
	y := a.in.y - 79
	// Socket hints sit on the art. Put other hints beside their own
	// controls so they never cover a die, readout or enemy.
	if target.kind == "card" && a.in.y < (raisedY+a.extra)+88 {
		y = (raisedY + a.extra) + 82
	}
	switch target.kind {
	case "die", "hold", "loan", "used":
		x, y = a.trayHintX(), a.diceY()-26
	case "ability":
		x, y = 412, a.abilityY()-70
	}
	p.notched(x, y, w, 50, 9, ridge)
	p.notched(x+2, y+2, w-4, 46, 7, ink)
	p.fitted(label, 23, x+w/2, y+25, w-32, cream, middle, msg)
}

func (a *screens) detail(z zone) string {
	switch z.kind {
	case "die":
		return a.dieHint(z.id)
	case "hold":
		return a.holdHint(z.id)
	case "used":
		return a.usedHint(z.id)
	case "card":
		return a.cardHint(z.id)
	case "ability":
		if math.Abs(a.in.x-abilityX) < 30 && math.Abs(a.in.y-a.abilityY()) < 28 {
			return engine.AbilitySocket(a.view.Combat.Ability).Hint
		}
		return ""
	case "loan":
		return "One extra roll now. One fewer next turn."
	case "redraw":
		return "Replace any cards once this fight."
	}
	return ""
}
