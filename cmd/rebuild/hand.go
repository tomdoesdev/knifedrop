package main

import (
	"fmt"
	"math"

	"knifedrop/engine"
)

// Position references use the physical card ID. Identical faces can move
// independently when their neighbours leave the hand.
func (a *app) cardX(id engine.ID) float64 {
	hand := a.view.Combat.Hand
	for i, c := range hand {
		if c.ID == id {
			return 987 + (float64(i)-float64(len(hand)-1)/2)*min(204., 1020/float64(len(hand)))
		}
	}
	return 987
}

// Register both sides of a payment before the forecast is drawn. This
// keeps the timeline and the end-turn meter in sync during a drag.
func (a *app) paymentAreas() {
	b := a.view.Combat
	for _, c := range b.Hand {
		a.area("card", c.ID, a.cardX(c.ID)-100, 785, 200, 286)
	}
	for i, d := range b.Rolls {
		x, size := a.dieSlot(i)
		a.area("die", d.ID, x-size*.61, 894-size*.65, size*1.22, size*1.3)
	}
}

func (a *app) hand(p pen) {
	hand := a.view.Combat.Hand
	for _, c := range hand {
		if !a.raised(c.ID) {
			a.drawCard(p, c)
		}
	}
	for _, c := range hand {
		if a.raised(c.ID) {
			a.drawCard(p, c)
		}
	}
}

func (a *app) raised(id engine.ID) bool {
	return a.aim.card == id || a.under().id == id
}

func (a *app) drawCard(p pen, c engine.Card) {
	x := a.cardX(c.ID)
	scale, y := .86, 793.
	if a.raised(c.ID) {
		scale, y = 1.02, 751
	}
	if a.current.Kind == "turn" || a.current.Kind == "redraw" {
		// Deal into the hand in sequence while the dice are still tumbling.
		delay := (x - 450) * .20
		y += 360 * math.Pow(1-min(1, max(0, (a.now-a.since-delay)/285)), 2)
	}
	q := p.to(x, y).sized(scale).to(-110, 0)
	style := pick(c.Damage > 0, "attack", "defend")
	if a.raised(c.ID) {
		q.tinted(a.kit.picture("frames/"+style+"-shadow"), -7, -7, 234, 326, lamp)
	}
	if a.dimCard(c.ID) {
		q = q.shaded(.49)
	}
	a.face(q, c)
	if a.aim.card == c.ID {
		a.socket(q)
	}
}

// Payment highlights follow legal commands, including zero-cost cards.
func (a *app) dimCard(id engine.ID) bool {
	if a.until != 0 || a.raised(id) {
		return false
	}
	if a.canAim() {
		return true
	}
	roll := a.pickedRoll()
	for _, c := range a.choices {
		if matches(c, id, roll) {
			return false
		}
	}
	return true
}

func (a *app) face(q pen, c engine.Card) {
	style := pick(c.Damage > 0, "attack", "defend")
	q.picture(a.kit.picture("frames/"+style), 0, 0, 220, 312)
	q.picture(a.kit.art(style, c.Art), 0, 0, 220, 312)
	q.fitted(label, 19, 110, 164, 176, bone, middle, c.Name)
	q.cardText(c)
	q.notched(-9, -8, 52, 50, 10, candle)
	q.notched(-6, -5, 46, 44, 8, trayFloor)
	q.fitted(label, 24, 17, 17, 43, bone, middle, map[string]string{"any": "1–6", "high": "4–6", "odd": "Odd", "even": "Even", "free": "0"}[c.Cost])
}

// Render known effects without naming the options hidden behind a reveal.
func (q pen) cardText(c engine.Card) {
	lines := []string{}
	if c.Block > 0 {
		lines = append(lines, fmt.Sprintf("Block %d", c.Block))
	}
	if c.Damage > 0 {
		lines = append(lines, fmt.Sprintf("Deal %d damage", c.Damage))
	}
	if c.Mark != "" {
		lines = append(lines, fmt.Sprintf("+%d with %s", c.Bonus, c.Mark))
	}
	if c.ExtraDice > 0 {
		lines = append(lines, pick(c.ExtraDice == 1, "+1 combat die", fmt.Sprintf("+%d combat dice", c.ExtraDice)))
	}
	if c.Reveals {
		lines = append(lines, "Keep one of three")
	}
	if c.ThenBlock > 0 {
		lines = append(lines, fmt.Sprintf("Then block %d", c.ThenBlock))
	}
	for i, text := range lines {
		size := min(23., 100./float64(len(lines)))
		q.fitted(label, size, 110, 204+float64(i)*min(34, 110./float64(len(lines))), 187, pick(i == 0, cream, violet), middle, text)
	}
}

func (a *app) socket(p pen) {
	for _, die := range a.view.Combat.Rolls {
		if die.ID == a.aim.roll {
			p.notched(-9, -8, 52, 50, 10, lamp)
			p.notched(-6, -5, 46, 44, 8, material(die).lit(.9))
			p.pips(17, 17, 32, die.Value, pick(die.Value == 1, blood, ink))
		}
	}
}

func (a *app) tray(p pen) {
	p.notched(33, 790, 375, 265, 12, ridge)
	p.notched(37, 794, 367, 257, 10, ink)
	p.fitted(bold, 31, 54, 825, 111, bone, left, a.view.Name)
	p.notched(52, 841, 336, 110, 8, trayFloor)
	for i, d := range a.view.Combat.Rolls {
		a.die(p, i, d)
	}
	if a.until == 0 {
		_, f := a.projection()
		p.symbol("heart", 1740, 1010, 30, losing)
		p.write(bold, 32, 1714, 1010, losing, right, pick(f.Uncertain, "?", fmt.Sprint(f.Incoming)))
	}
	a.combatButtons(p)
	a.area("end", 0, 1564, 878, 322, 121)
	p.box(1580, 885, 278, 3, red)
	p.diamond(1720, 887, 7, red)
	p.write(bold, 47, 1720, 931, pick(a.under().kind == "end", candle, bone), middle, "End turn")
	p.box(1580, 976, 278, 3, red)
}

func (a *app) dieSlot(i int) (float64, float64) {
	count := len(a.view.Combat.Rolls)
	size := min(64., 262/float64(count))
	x := 221 + (float64(i)-float64(count-1)/2)*size*1.29
	return x, size
}

func (a *app) die(p pen, i int, d engine.Roll) {
	x, size := a.dieSlot(i)
	y := 894.
	rot := atRest(d.Face)
	body := material(d)
	if a.current.Kind == "turn" {
		x, y, size, rot = a.tumble(i, x, y, size, rot)
	}
	// A die on a card is already shown in its socket.
	if a.dragging(d.ID) || (a.aim.card != 0 && a.aim.roll == d.ID) {
		return
	}
	if a.pickedRoll() == d.ID {
		p.pickedDie(x, y, size, d)
		return
	}
	if a.under().id == d.ID {
		p.glow(x, y, 83, 83, lamp, .57)
	}
	p.die(x, y, size, body, rot, ink)
}

// Use the same roll for the gold rim and the payment hints. Picking up
// another die takes priority over a previous click, even for equal rolls.
func (a *app) pickedRoll() engine.ID {
	if a.held.kind == "die" {
		return a.held.id
	}
	return a.aim.roll
}

// Match the original tray's gold rim and halo, scaled for the drag sprite.
func (p pen) pickedDie(x, y, size float64, d engine.Roll) {
	p.glow(x, y, size*1.15, size*1.15, lamp, .85)
	p.die(x, y, size, material(d), atRest(d.Face), lamp)
}

func material(d engine.Roll) dieBody {
	body := dieBody{numbers: d.Faces}
	if d.Mark != "" {
		body.framed = true
		body.tone = ember
	}
	return body
}

// Follow a fixed arc and settle on the face the engine already rolled.
func (a *app) tumble(i int, x, y, size float64, rot attitude) (float64, float64, float64, attitude) {
	t := max(0, a.now-a.since-55*float64(i))
	by := min(1, t/820)
	rot = rotation(point3{1, 2, 1}.unit(), (1-by)*math.Pi*4.2).after(rot)
	away := min(1, max(0, (1170-t)/160))
	x += (700 + float64(i)*155 - x) * away
	y -= (284 + math.Sin(by*math.Pi)*116) * away
	return x, y, size + 40*away, rot
}
