package main

import (
	"fmt"
	"image/color"

	"knifedrop/engine"
)

const (
	visibleConditions = 2
	conditionPitch    = 31.
	conditionHalf     = 14.
)

// Conditions are short tags below a health bar. Point at whoever has them to
// read what they do. The symbol marks the harmful ones as well as the colour.
func (p pen) conditions(x, y float64, list []engine.Condition) {
	for i, c := range list {
		at := y + conditionPitch*float64(i)
		if i == visibleConditions {
			p.fitted(label, 20, x, at-2, 190, bone, middle, fmt.Sprintf("+%d more", len(list)-visibleConditions))
			return
		}
		sign, tint := conditionLook(c)
		text := engine.DescribeStacks(c)
		w := min(194., p.kit.width(label, 21, text)+48)
		q := p.to(x-w/2, at)
		q.notched(0, -conditionHalf, w, 2*conditionHalf, 7, faint(ink, .82))
		q.symbol(sign, 18, 0, 19, tint)
		q.fitted(label, 21, 33+(w-45)/2, 0, w-45, cream, middle, text)
	}
}

func conditionLook(c engine.Condition) (string, color.RGBA) {
	if c.Harmful {
		return "hurt", losing
	}
	return "star", aqua
}

// A detail is one line of a panel. Names stand out from what they do.
type detail struct {
	text string
	tint color.RGBA
}

func conditionDetails(list []engine.Condition) (out []detail) {
	for _, c := range list {
		_, tint := conditionLook(c)
		out = append(out, detail{engine.DescribeCondition(c), tint})
		for _, line := range c.Effects {
			out = append(out, detail{line, bone})
		}
	}
	return out
}

// Only the measured page is painted. Keep the wheel cue away from the title.
func (a *screens) details(p pen, kind detailKind, title string, lines []detail) pen {
	b, wrapped := a.detailLayout(kind, lines)
	page, hint := a.pages.show(a.focused(), title, wrapped, b.rows)
	p = p.to(b.x, b.y)
	p.notched(0, 0, b.w, b.h, 16, ridge)
	p.notched(4, 4, b.w-8, b.h-8, 12, faint(ink, .96))
	room := b.w - 54
	if hint != "" {
		room -= p.kit.width(label, 20, hint) + 16
		p.write(label, 20, b.w-26, b.heading, candle, right, hint)
	}
	p.fitted(bold, 32, 28, b.heading, room, bone, left, title)
	for i, line := range page {
		p.fitted(label, 22, 28, b.first+b.step*float64(i), b.w-54, line.tint, left, line.text)
	}
	return p
}

// A line that's a little too long is drawn smaller instead, so that one word
// isn't left alone.
func (k *kit) wrapDetails(lines []detail, room float64) (out []detail) {
	for _, line := range lines {
		for _, text := range k.wrap(label, smallDetail, room, line.text) {
			out = append(out, detail{text, line.tint})
		}
	}
	return out
}

// Inspect one subject at a time. An explicit hover takes precedence over
// the selected card so the same panel never paints two descriptions.
func (a *screens) inspectControl(p pen) {
	b := a.view.Combat
	z := a.under()
	if z.kind == "hero" && len(b.Auras) > 0 {
		a.details(p, textDetail, a.view.Name, conditionDetails(b.Auras))
		return
	}
	if d := a.pointedDie(); d.ID != 0 {
		a.explainDie(p, d)
		return
	}
	id := pick(z.kind == "card", z.id, a.aim.card)
	if i := handIndex(b.Hand, id); i >= 0 && len(b.Hand[i].Explains) > 0 {
		c := b.Hand[i]
		a.details(p, textDetail, c.Name, conditionDetails(c.Explains))
		return
	}
	a.pages = detailPages{}
}

// The fixed six-face header stays in view on every page.
func (a *screens) explainDie(p pen, d engine.Die) {
	q := a.details(p, dieDetail, dieTitle(d), conditionDetails(d.Explains))
	for i, face := range d.Faces {
		q.to(67+82*float64(i), 112).faceTile(face, ridge)
	}
}

// PointedDie is the die to explain, in the same panel as a card. An ordinary
// one stays quiet. So does any die while you drag something or pay for a card,
// because then you need to see the enemies.
func (a *screens) pointedDie() engine.Die {
	if a.held.kind != "" || a.aim.card != 0 {
		return engine.Die{}
	}
	die := a.dieAt(a.focused())
	for _, d := range a.view.Combat.Pool {
		if d.ID == die && (len(d.Explains) > 0 || mixedMarks(d)) {
			return d
		}
	}
	return engine.Die{}
}

// DieAt is the die that a control in the tray is about, or 0.
func (a *screens) dieAt(z zone) engine.ID {
	switch z.kind {
	case "die", "hold":
		return a.combat().rollByID(z.id).Die
	case "used":
		return z.id
	}
	return 0
}
