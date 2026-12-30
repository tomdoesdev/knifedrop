package main

import (
	"fmt"

	"knifedrop/player"
	"knifedrop/sim"
)

// Your own dice, between fights: all of them beside your deck, and choosing one for what a stop offers you.

const (
	ownDieWide = 676.0 // one to choose
	ownDieTall = 172.0
	ownAcross  = 2
)

// ownDice is every die you have, under your equipment.
func (a *deckPanel) ownDice(p pen, x, bottom, w float64) {
	const size, across = 58.0, 4
	dice := a.view.OwnDice
	if len(dice) == 0 {
		return
	}
	rows := float64((len(dice) + across - 1) / across)
	top := bottom - rows*(size+34)
	p.write(bold, 26, x, top-30, bone, left, "Your dice")
	step := w / across
	for i, n := range dice {
		cx, cy := x+step*(float64(i%across)+.5), top+float64(i/across)*(size+34)+size/2
		p.blankDie(n, cx, cy, size)
		p.dieMarks(sim.EveryMark(n), cx, cy+size*.5, 20)
		a.zone(zone{id: fmt.Sprintf("die%d", i+1), x: cx - step/2, y: cy - size/2 - 6, w: step, h: size + 28, tip: func() *tip { return aboutDie(n, n.Name, roomFor(n)) }})
	}
}

func roomFor(n sim.DieNet) string {
	switch n.Room {
	case 0:
		return "It has no room for more enchantments"
	case 1:
		return "It has room for 1 more enchantment"
	}
	return fmt.Sprintf("It has room for %d more enchantments", n.Room)
}

// choosingDie shows every side of each die. If you need to choose a side, you click that instead of the die.
func (a *cardPanel) choosingDie(p pen, o player.Offer) {
	const x = 1660.0
	for i, d := range o.Dice {
		a.ownDie(p, d, visitGrid.x+float64(i%ownAcross)*(ownDieWide+20), visitGrid.y+float64(i/ownAcross)*(ownDieTall+16))
	}
	die, way := a.chosenDie(o)
	if way == nil {
		p.write(plain, 30, x, 540, pale, middle, pick(onSides(o), "Choose a side of a die", "Choose a die"))
		return
	}
	p.fitted(bold, 36, x, 200, 400, lamp, middle, "It turns into this")
	p.fitted(bold, 28, x, 250, 400, bone, middle, way.After.Name)
	p.net(way.After, x-210, 290, 420)
	y := 410.0
	for _, m := range sim.EveryMark(way.After) {
		p.dieMark(m, x-190, y+16, 32)
		p.fitted(bold, 25, x-158, y+14, 360, bone, left, m.Name)
		y += 34 + p.paragraph(plain, 21, x-158, y+34, 360, pale, left, sentence(markWords(m))) + 14
	}
	words := pick(o.Price > 0, fmt.Sprintf("Pay %d", o.Price), "Do it")
	a.confirming(p, x, way.Can, words, sim.Command{Kind: sim.TakeOffer, Offer: o.Index, Die: die.Own, Side: way.Side})
}

// chosenDie is nothing until you've chosen a side too, if it needs one.
func (a *cardPanel) chosenDie(o player.Offer) (*player.ForDie, *player.DieWay) {
	die := first(o.Dice, func(d player.ForDie) bool { return d.Own == a.which })
	if die == nil {
		return nil, nil
	}
	return die, first(die.Ways, func(w player.DieWay) bool { return w.Side == a.into })
}

func onSides(o player.Offer) bool { return len(o.Dice) > 0 && len(o.Dice[0].Ways) > 1 }

func (a *cardPanel) ownDie(p pen, d player.ForDie, x, y float64) {
	id := fmt.Sprintf("die%d", d.Own)
	bySide := len(d.Ways) > 1
	q := p.faded(pick(d.Can, 1, .45))
	q.notched(x, y, ownDieWide, ownDieTall, 14, pick(a.which == d.Own, lamp, pick(d.Can && !bySide && a.hot(id), pale, slate)))
	q.notched(x+4, y+4, ownDieWide-8, ownDieTall-8, 12, ink)
	q.fitted(bold, 28, x+22, y+32, 330, bone, left, d.Now.Name)
	why := pick(d.Why == "", fmt.Sprintf("Room for %d more", d.Now.Room), sentence(d.Why))
	q.fitted(plain, 21, x+ownDieWide-22, y+32, 300, pick(d.Can, pale, rose), right, why)
	do := pick(d.Can && !bySide, func() { a.which, a.into = d.Own, 0 }, nil)
	a.zone(zone{id: id, x: x, y: y, w: ownDieWide, h: ownDieTall, do: do})
	a.zone(zone{id: id + " about", x: x, y: y, w: 124, h: ownDieTall, do: do, tip: func() *tip { return aboutDie(d.Now, d.Now.Name, roomFor(d.Now)) }})
	a.wholeMarks(q, d, x, y)
	a.ownSides(q, d, x+130, y+96)
}

// wholeMarks is what's on all of it, beside its sides.
func (a *cardPanel) wholeMarks(p pen, d player.ForDie, x, y float64) {
	p.blankDie(d.Now, x+68, y+96, 62)
	p.dieMarks(d.Now.Marks, x+68, y+130, 26)
}

func (a *cardPanel) ownSides(p pen, d player.ForDie, x, y float64) {
	const size, step = 58.0, 88.0
	body := p.kit.bodyOf(d.Now)
	for i, s := range d.Now.Sides {
		cx := x + step*(float64(i)+.5)
		if way := first(d.Ways, func(w player.DieWay) bool { return w.Side == i+1 }); way != nil && !way.Can {
			p.faded(.4).flatSide(body, s, cx, y, size, false)
		} else {
			p.flatSide(body, s, cx, y, size, way != nil && a.sideToChoose(d.Own, i+1, cx-step/2, y-40, step, 90))
		}
	}
}

// sideToChoose is whether it stands out, because you're pointing at it or you've chosen it.
func (a *cardPanel) sideToChoose(own, side int, x, y, w, h float64) bool {
	id := fmt.Sprintf("die%d side%d", own, side)
	a.zone(zone{id: id, x: x, y: y, w: w, h: h, do: func() { a.which, a.into = own, side }})
	return a.hot(id) || a.which == own && a.into == side
}
