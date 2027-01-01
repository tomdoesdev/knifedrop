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
	h := detailsTall(top, lines)
	return p.to(x, a.panelTop(h)).detailPanel(title, top, h, lines)
}

func detailsTall(top float64, lines []detail) float64 { return top + 33*float64(len(lines)) + 1 }

func (p pen) detailPanel(title string, top, h float64, lines []detail) pen {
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
// plans as long as the pointer is there.
func (a *screens) inspectHero(p pen, list []engine.Condition) {
	if a.under().kind == "hero" && len(list) > 0 {
		a.details(p, 560, a.view.Name, 92, conditionDetails(list))
	}
}

// A card names the conditions it gives. Say what they do before it's played.
func (a *screens) explainCard(p pen) {
	if d := a.pointedDie(); d.ID != 0 {
		a.details(p, 1344, d.Name, 92, dieDetails(d))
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

// PointedDie is the die to explain, in the same panel as a card. An ordinary
// one stays quiet, and so does any die while you drag something.
func (a *screens) pointedDie() engine.Die {
	z := a.under()
	if a.held.kind != "" {
		return engine.Die{}
	}
	var die engine.ID
	switch z.kind {
	case "die":
		die = a.rollByID(z.id).Die
	case "used":
		die = z.id
	}
	for _, d := range a.view.Combat.Pool {
		if d.ID == die && len(d.Effects) > 0 {
			return d
		}
	}
	return engine.Die{}
}

func dieDetails(d engine.Die) (out []detail) {
	for _, line := range d.Effects {
		out = append(out, detail{line, bone})
	}
	return append(out, conditionDetails(d.Explains)...)
}
