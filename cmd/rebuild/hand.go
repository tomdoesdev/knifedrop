package main

import (
	"math"

	"knifedrop/engine"
)

// The Redraw panel uses fixed slots independently of the moving hand.
func (a *screens) cardX(id engine.ID) float64 {
	cards := a.view.Combat.Hand
	i := handIndex(cards, id)
	return 987 + (float64(i)-float64(len(cards)-1)/2)*min(204., 1020/float64(len(cards)))
}

// Register both sides of a payment before the forecast is drawn. This
// keeps the timeline and the end-turn meter in sync during a drag.
func (a *screens) paymentAreas() {
	b := a.view.Combat
	a.handAreas()
	for i, d := range b.Rolls {
		if a.aim.holds(d.ID) {
			continue
		}
		x, size := a.dieSlot(i)
		height := pick(d.MarkID != "", 1.42, 1.3)
		a.area("die", d.ID, x-size*.61, a.diceY()-size*.65, size*1.22, size*height)
	}
}

// The lifted copy always covers both neighbours. A reserved die stays
// visible on its own card even while inspecting another one.
func (a *screens) hand(p pen) {
	cards := a.view.Combat.Hand
	focus := handIndex(cards, a.fan.top)
	for i, c := range cards {
		if i != focus {
			a.drawCard(p, c)
		}
	}
	if focus >= 0 {
		a.drawCard(p, cards[focus])
	}
}

func (a *screens) drawCard(p pen, c engine.Card) {
	v := a.fan.at[c.ID]
	if a.current.Kind == "turn" || a.current.Kind == "redraw" {
		// Deal the cards in sequence while the dice are tumbling.
		delay := (v.x - 450) * .2
		v.y += 360 * math.Pow(1-min(1, max(0, (a.now-a.since-delay)/285)), 2)
	}
	q := p.to(v.x, v.y).turned(v.tilt).sized(v.scale).to(-110, 0)
	if a.dimCard(c.ID) {
		q = q.shaded(.42)
	}
	v.drawFace(q, c, c.ID == a.aim.card || c.ID == a.fan.top)
	a.handSockets(q, c, v)
}

// Payment highlights follow legal commands, including zero-cost cards.
func (a *screens) dimCard(id engine.ID) bool {
	if a.until != 0 || a.aim.card == id || a.fan.top == id {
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

func (a *screens) face(q pen, c engine.Card) {
	style := pick(c.Damage > 0, "attack", "defend")
	q.picture(a.kit.picture("frames/"+style), 0, 0, 220, 312)
	q.picture(a.kit.art(style, c.Art), 0, 0, 220, 312)
	q.fitted(label, 19, 110, 164, 176, bone, middle, c.Name)
	q.cardText(c)
	q.sockets(c)
}

// Render known effects without naming the options hidden behind a reveal.
func (q pen) cardText(c engine.Card) {
	lines := engine.CardText(c)
	for i, text := range lines {
		size, y := cardLine(i, len(lines))
		offset := 0.
		j := i - (len(lines) - len(c.EffectSigns))
		if j >= 0 && c.EffectSigns[j] != "" {
			q.symbol(c.EffectSigns[j], 24, y, size, candle)
			offset = size / 2
		}
		q.fitted(label, size, 110+offset, y, 187-2*offset, pick(i == 0, cream, violet), middle, text)
	}
}
