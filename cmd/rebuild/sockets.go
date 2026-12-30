package main

import (
	"fmt"
	"math"
	"strings"

	"knifedrop/engine"
)

// Leave the illustration visible between a pair. A third socket goes
// midway across. Positions stay inside the hand even on a raised card.
func socketX(i, n int) float64 {
	if n < 2 {
		return 17
	}
	return 26 + float64(i)*168/float64(n-1)
}

// Match pointer coordinates to the same card pose that draws the sockets.
// An unselected card lifts when the mouse enters its original bounds.
func (a *screens) cardPoint(id engine.ID) (float64, float64) {
	return (a.in.x-a.cardX(id))/1.02 + 110, (a.in.y - 751) / 1.02
}

// Keep a socket under the pointer during the initial hover lift. The short
// extension also includes the mark on a die seated at the bottom edge.
func (a *screens) socketAt(id engine.ID) int {
	x, y := a.cardPoint(id)
	if y < -9 || y > 60 {
		return -1
	}
	slots := engine.Sockets(a.cardInHand(id))
	for i := range slots {
		if math.Abs(x-socketX(i, len(slots))) <= 26 {
			return i
		}
	}
	return -1
}

// Deck, reward, upgrade and hand faces all show the actual requirements.
func (p pen) sockets(c engine.Card) {
	slots := engine.Sockets(c)
	if len(slots) == 0 {
		p.socket(17, "0")
	}
	for i, s := range slots {
		p.socket(socketX(i, len(slots)), s.Label)
	}
}
func (p pen) socket(x float64, caption string) {
	p.notched(x-26, -8, 52, 50, 10, candle)
	p.notched(x-23, -5, 46, 44, 8, trayFloor)
	p.fitted(label, 24, x, 17, 43, bone, middle, caption)
}

// Only the selected hand copy shows reservations. Keep the badges on
// those exact rolls so the player can distinguish two identical values.
func (a *screens) seated(p pen, c engine.Card) {
	n := len(engine.Sockets(c))
	for i, id := range a.aim.seats {
		if id == 0 {
			continue
		}
		die := a.rollByID(id)
		q := p.to(socketX(i, n), 0)
		q.notched(-26, -8, 52, 50, 10, lamp)
		q.notched(-23, -5, 46, 44, 8, material(die).lit(.9))
		q.pips(0, 17, 32, die.Value, pick(die.Value == 1, blood, ink))
		q.dieBadge(die, 0, 44, 25)
	}
}

func markHint(name string) string {
	return name + " · Triggers matching bonuses when spent."
}

// Limit help to the icon. Ordinary dice and the surrounding die body
// stay quiet, even if a different die has just been picked up.
func (a *screens) dieHint(id engine.ID) string {
	for i, d := range a.view.Combat.Rolls {
		if d.ID != id || d.MarkID == "" {
			continue
		}
		x, size := a.dieSlot(i)
		if onBadge(a.in.x-x, a.in.y-894-.515*size, .47*size) {
			return markHint(d.Mark)
		}
	}
	return ""
}
func onBadge(x, y, size float64) bool { return math.Abs(x) <= size/2 && math.Abs(y) <= size/2 }

func (a *screens) cardHint(id engine.ID) string {
	c := a.cardInHand(id)
	x, y := a.cardPoint(id)
	slot := a.socketAt(id)
	if slot < 0 {
		if c.Cost == "free" && math.Abs(x-17) <= 26 && math.Abs(y-17) <= 25 {
			return "Free · No die required."
		}
		return a.keywordHint(c, x, y)
	}
	return a.socketHint(c, slot, x, y)
}

// A badge on a reserved roll can extend past the cost icon. Keep the
// extra space clickable without displaying a tooltip over empty artwork.
func (a *screens) socketHint(c engine.Card, slot int, x, y float64) string {
	slots := engine.Sockets(c)
	if a.aim.card == c.ID {
		d := a.rollByID(a.aim.seats[slot])
		if d.Mark != "" && onBadge(x-socketX(slot, len(slots)), y-44, 25) {
			return markHint(d.Mark)
		}
	}
	if y > 42 {
		return ""
	}
	return slots[slot].Hint
}

// The highlighted word and its hit area use the actual fitted text width.
// A bonus describes the die spent, never a mark elsewhere in the tray.
func (a *screens) keywordHint(c engine.Card, x, y float64) string {
	if c.Mark == "" {
		return ""
	}
	lines := engine.CardText(c)
	for i, text := range lines {
		if !strings.HasSuffix(text, " with "+c.Mark) {
			continue
		}
		size, cy := cardLine(i, len(lines))
		w := a.kit.width(label, size, text)
		scale := min(1., 187/w)
		rightEdge := 110 + w*scale/2
		leftEdge := rightEdge - a.kit.width(label, size, c.Mark)*scale
		if x >= leftEdge && x <= rightEdge && math.Abs(y-cy) <= size*scale*.58 {
			return fmt.Sprintf("Spend a die marked %s for +%d damage.", c.Mark, c.Bonus)
		}
	}
	return ""
}

func cardLine(i, count int) (float64, float64) {
	return min(23., 100./float64(count)), 204 + float64(i)*min(34, 110./float64(count))
}
