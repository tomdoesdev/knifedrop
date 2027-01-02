package main

import (
	"fmt"
	"image/color"

	"knifedrop/engine"
)

// Conditions are short tags below a health bar. Point at whoever has them to
// read what they do. The symbol marks the harmful ones as well as the colour.
func (p pen) conditions(x, y float64, list []engine.Condition) {
	const most = 2
	for i, c := range list {
		at := y + 31*float64(i)
		if i == most {
			p.fitted(label, 20, x, at-2, 190, bone, middle, fmt.Sprintf("+%d more", len(list)-most))
			return
		}
		sign, tint := conditionLook(c)
		text := engine.DescribeStacks(c)
		w := min(194., p.kit.width(label, 21, text)+48)
		q := p.to(x-w/2, at)
		q.notched(0, -14, w, 28, 7, faint(ink, .82))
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

const smallDetail = 19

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

// A long line continues on the next one, because it's the only place to read
// it. Move a tall panel up so that all of it stays on the screen.
func (a *screens) details(p pen, x float64, title string, top float64, lines []detail) pen {
	lines = p.kit.wrapDetails(lines)
	h := top + 33*float64(len(lines)) + 1
	p = p.to(x, a.panelTop(h))
	p.notched(0, 0, 544, h, 16, ridge)
	p.notched(4, 4, 536, h-8, 12, faint(ink, .96))
	p.fitted(bold, 32, 28, 43, 490, bone, left, title)
	for i, line := range lines {
		p.fitted(label, 22, 28, top+33*float64(i), 490, line.tint, left, line.text)
	}
	return p
}

// The hand and the buttons are drawn over a panel, so a tall one starts higher.
func (l screenLayout) panelTop(h float64) float64 {
	return max(0, min(299+l.clockDrop(), l.abilityY()-h))
}

// A line that's a little too long is drawn smaller instead, so that one word
// isn't left alone.
func (k *kit) wrapDetails(lines []detail) (out []detail) {
	for _, line := range lines {
		for _, text := range k.wrap(label, smallDetail, 490, line.text) {
			out = append(out, detail{text, line.tint})
		}
	}
	return out
}

// The player’s own conditions open beside the hero, clear of the enemies’
// moves as long as the pointer is there.
func (a *screens) inspectHero(p pen, list []engine.Condition) {
	if a.under().kind == "hero" && len(list) > 0 {
		a.details(p, 560, a.view.Name, 92, conditionDetails(list))
	}
}

// A card names the conditions it gives. Say what they do before it's played.
func (a *screens) explainCard(p pen) {
	if d := a.pointedDie(); d.ID != 0 {
		a.explainDie(p, d)
		return
	}
	id := a.aim.card
	if z := a.under(); z.kind == "card" {
		id = z.id
	}
	for _, c := range a.view.Combat.Hand {
		if c.ID != id || len(c.Explains) == 0 || a.under().kind == "foe" {
			continue
		}
		a.details(p, 1344, c.Name, 92, conditionDetails(c.Explains))
	}
}

func (a *screens) explainDie(p pen, d engine.Die) {
	q := a.details(p, 1344, dieTitle(d), 176, conditionDetails(d.Explains))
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
