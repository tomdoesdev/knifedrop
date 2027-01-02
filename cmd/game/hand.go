package main

import (
	"math"

	"knifedrop/engine"
)

// The hand moves around these points.
func (a *screens) cardX(id engine.ID) float64 {
	cards := a.view.Combat.Hand
	i := handIndex(cards, id)
	return slotX(987, i, len(cards), 1020)
}

// Slots keep their distance until there are too many for the room.
func slotX(center float64, i, n int, room float64) float64 {
	return center + (float64(i)-float64(n-1)/2)*min(204., room/float64(n))
}

// Register both sides of a payment before the forecast is drawn. This
// keeps the timeline and the end-turn meter in sync during a drag. Used dice
// go here too, because their panel is drawn before the tray.
func (a *screens) paymentAreas() {
	b := a.view.Combat
	a.usedAreas() // a raised card wins where they meet
	a.handAreas()
	a.abilityAreas()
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
	if a.dealt(c.ID) {
		// Deal the cards in sequence while the dice are tumbling.
		delay := (v.x - 450) * .2
		v.y += 360 * math.Pow(1-min(1, max(0, (a.now-a.since-delay)/285)), 2)
	}
	q := p.to(v.x, v.y).turned(v.tilt).sized(v.scale).to(-110, 0)
	if a.dimCard(c.ID) {
		q = q.shaded(.42)
	}
	v.drawFace(q, c, c.ID == a.aim.card || c.ID == a.fan.top, a.reservedRolls(c.ID))
}

// Dealt says if a card is on its way into your hand. New cards join at the end.
func (a *screens) dealt(id engine.ID) bool {
	switch a.current.Kind {
	case "redraw":
		return true
	case "turn":
		return !a.cardStayed(id)
	case "draw":
		cards := a.view.Combat.Hand
		return handIndex(cards, id) >= len(cards)-a.current.Amount
	}
	return false
}

// Identify the hand copy before looking up its rolls. Two cards with
// identical art and costs can never share a reservation.
func (a *screens) reservedRolls(card engine.ID) (paid [3]engine.Roll) {
	if card != a.aim.card {
		return paid
	}
	for i, id := range a.aim.seats {
		if id != 0 {
			paid[i] = a.combat().rollByID(id)
		}
	}
	return paid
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

// Static panels show the full hand face with room for its socket tabs.
// Reservations belong to the live hand, even when inspecting the same copy.
func (p pen) cardPortrait(c engine.Card) {
	v := cardPose{open: 1, span: 212}
	v.drawFace(p.to(0, 28), c, false, [3]engine.Roll{})
}
