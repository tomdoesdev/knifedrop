package main

import (
	"fmt"
	"math"

	"knifedrop/engine"
)

// A small hour hand curling back over a die means borrowing a roll
// from next turn. Keep a text label so the symbol needn't be learned first.
func (p pen) borrowSign(x, y float64) {
	q := p.to(x, y)
	q.notched(-12, -11, 25, 25, 5, cream)
	q.notched(-9, -8, 19, 19, 3, ink)
	q.pips(1, 1, 16, 3, cream)
	for i := range 19 {
		q.turned(float64(i)*11-39).box(-2.8, -20, 5.8, 3.4, candle)
	}
	q.shape(candle, -18, -10, -7, -8, -11, -20)
}

// The outlined slot is a choice, not a roll. Reuse the die geometry for
// its hit area so the chooser can close back to this exact spot.
func (a *screens) loanControl(p pen) {
	rolls := a.view.Combat.Rolls
	if a.enchanting() {
		p.fitted(label, 20, abilityX, a.diceY()-65, 340, candle, middle, "Choose a die to enchant")
	}
	if !a.view.Combat.LoanOpen {
		return
	}
	x, s := a.dieSlot(len(rolls))
	if a.available("borrow") {
		a.area("loan", 0, x-.59*s, a.diceY()-.59*s, 1.18*s, 1.18*s)
	}
	hot := a.under().kind == "loan"
	b := p.to(x, a.diceY()).sized(s / 64)
	if hot {
		b.glow(0, 0, 78, 78, candle, .38)
	}
	b.notched(-36, -36, 72, 72, 11, pick(hot, cream, hex("#be9359")))
	b.notched(-33, -33, 66, 66, 9, pick(hot, hex("#543921"), hex("#271e17")))
	b.borrowSign(0, -10)
	b.fitted(label, 17, 0, 20, 62, pick(hot, cream, candle), middle, "Borrow")
}

// A single layer owns the chooser. Closing it and simply hovering dice
// never roll anything. Resolve the chosen physical ID even for identical dice.
func (a *screens) loan(p pen) {
	cy := (high + a.extra) / 2
	b := a.view.Combat
	count := len(b.Owned)
	pitch := min(312., 1710./float64(max(1, count)))
	width := pitch*float64(count) + 76
	q := p.to(wide/2, cy)
	q.notched(-width/2-4, -306, width+8, 620, 25, ink)
	q.notched(-width/2, -308, width, 616, 23, ridge)
	q.notched(-width/2+3, -305, width-6, 610, 21, hex("#121013"))
	q.box(-120, -307, 240, 3, candle)
	q.diamond(0, -306, 8, candle)
	q.write(bold, 49, 0, -248, cream, middle, "Borrow a die")
	q.write(label, 26, 0, -196, bone, middle, "Choose a die for an extra roll. It sits out next turn.")
	for i, d := range b.Owned {
		x, scale := a.loanSlot(i)
		if _, ok := a.action("borrow", d.ID); !ok {
			continue
		}
		a.area("borrow", d.ID, x-145*scale, cy-145*scale, 290*scale, 338*scale)
		hot := a.highlighted("borrow", d.ID)
		a.loanDie(p.to(x, cy).sized(scale), i, hot, (a.in.x-x)/scale, (a.in.y-cy)/scale)
	}
	a.link(p, "close", 0, wide/2, cy+249, 242, "Cancel")
	a.loanDetails(p, cy-145)
}

// What a die does goes beside it, on the side with more room. However long it
// is, it never covers the die that it's about.
func (a *screens) loanDetails(p pen, top float64) {
	for i, d := range a.view.Combat.Owned {
		if a.highlighted("borrow", d.ID) && len(d.Effects) > 0 {
			x, scale := a.loanSlot(i)
			lines := p.kit.wrapDetails(dieDetails(d))
			h := detailsTall(92, lines)
			y := max(0, min(top, a.bottom()-h))
			p.to(loanPanelX(x, scale), y).detailPanel(d.Name, 92, h, lines)
		}
	}
}

func loanPanelX(x, scale float64) float64 {
	return pick(x < wide/2, x+157*scale, x-157*scale-544)
}

func (a *screens) loanSlot(i int) (x, scale float64) {
	count := float64(max(1, len(a.view.Combat.Owned)))
	pitch := min(312., 1710/count)
	return wide/2 + (float64(i)-(count-1)/2)*pitch, pitch / 312
}

// The die stays identifiable after its current roll is used. Show its
// unique position and all six real faces. The large cube is a model,
// never a prediction of the new roll. Hovering any face inspects it.
func (a *screens) loanDie(p pen, i int, hot bool, mx, my float64) {
	b := a.view.Combat
	d := b.Owned[i]
	face, status := loanStatus(d, b.Rolls)
	peek := hoverFace(hot, mx, my)
	if peek >= 0 {
		face = peek
	}
	model := d.Faces[face]
	tone := bone
	if model.MarkID != "" {
		_, tone = p.kit.badge(model.MarkID)
	}
	edge := pick(hot, candle, blend(ridge, tone, .22))
	p.notched(-145, -145, 290, 338, 13, edge)
	p.notched(-141, -141, 282, 330, 11, blend(ink, tone, pick(hot, .14, .055)))
	p.glow(0, -20, 140, 124, tone, pick(hot, .26, .105))
	p.fitted(label, 21, -119, -116, 115, tone, left, fmt.Sprintf("Die %d", i+1))
	p.fitted(label, 20, 119, -116, 115, pick(status == "Spent", fog, bone), right, status)
	pose := atRest(model.Face)
	if hot && peek < 0 {
		pose = rotation(point3{0, 1, 0}, .125*math.Sin(a.now/250)).after(pose)
	}
	p.roll(0, -34, pick(hot, 95., 87.), model, pose, pick(hot, candle, ink))
	p.fitted(bold, 30, 0, 58, 257, cream, middle, pick(d.Name == "", "Die", d.Name))
	mixed := mixedMarks(d)
	p.fitted(label, 21, 0, 94, 254, tone, middle, markSummary(model, mixed, peek))
	p.faceStrip(d, peek, mixed)
}

// A tray value picks an illustrative face, never the outcome of a fresh roll.
func loanStatus(d engine.Die, rolls []engine.Roll) (int, string) {
	for _, r := range rolls {
		if r.Die == d.ID {
			return r.Face - 1, "In tray"
		}
	}
	return 0, "Spent"
}

func hoverFace(hot bool, mx, my float64) int {
	if !hot || my <= 111 || my >= 184 || mx < -123 || mx >= 123 {
		return -1
	}
	return int((mx + 123) / 41)
}

func mixedMarks(d engine.Die) bool {
	for _, s := range d.Faces {
		if s.MarkID != d.Faces[0].MarkID {
			return true
		}
	}
	return false
}

func markSummary(face engine.Roll, mixed bool, peek int) string {
	if !mixed {
		return pick(face.Mark == "", "Unmarked", face.Mark+" on all faces")
	}
	if peek < 0 {
		return "Marked faces"
	}
	return fmt.Sprintf("Face %d · %s", peek+1, pick(face.Mark == "", "Unmarked", face.Mark))
}

// Draw the six actual carvings, including separate marks on equal values.
func (p pen) faceStrip(d engine.Die, peek int, mixed bool) {
	for j, s := range d.Faces {
		x := (float64(j) - 2.5) * 41
		y := pick(mixed, 136., 148.)
		q := p.to(x, y)
		color := bone
		if s.MarkID != "" {
			_, color = p.kit.badge(s.MarkID)
		}
		q.notched(-18, -18, 36, 36, 6, pick(j == peek, candle, blend(ridge, color, .45)))
		q.notched(-16, -16, 32, 32, 5, pick(j == peek, slate, ink))
		q.pips(0, 0, 27, s.Value, color)
		if mixed {
			q.dieBadge(s, 0, 28, 24)
		}
	}
}
