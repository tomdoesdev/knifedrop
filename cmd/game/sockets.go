package main

import (
	"fmt"
	"math"
	"slices"

	"knifedrop/engine"
)

// A covered socket is smaller, but has the same local coordinates
// for drawing its label, dropping a die and inspecting the result.
type seatPose struct{ x, y, scale float64 }

// Keep sockets next to each other, centred on the exposed portion of
// a square. Both targets stay at equal distances from the centre on lift.
func (v cardPose) socket(i, n int) seatPose {
	count := float64(max(1, n))
	span := min(v.span, 212-v.inset)
	center := 4 + v.inset + span/2
	scale := min(1.08, (span-4)/(count*57))
	offset := (float64(i) - (count-1)/2) * 57 * scale
	return seatPose{center + offset, -17 * scale, scale}
}

// Only the protruding tabs extend the hit area, never empty air on either side.
func (a *screens) hitsCard(id engine.ID, x, y float64) bool {
	v, ok := a.fan.at[id]
	if !ok {
		return false
	}
	if v.contains(x, y) {
		return true
	}
	u, w := v.local(x, y)
	if w >= 0 || w < -29 {
		return false
	}
	return v.hitsTab(u, w, len(engine.Sockets(a.combat().cardInHand(id))))
}

// Inspect the actual socket rectangles after the inverse fan transform.
func (v cardPose) hitsTab(u, w float64, n int) bool {
	for i := 0; i < max(n, 1); i++ {
		dx, dy := v.socket(i, n).local(u, w)
		if math.Abs(dx) <= 26 && dy >= -9 && dy <= 42 {
			return true
		}
	}
	return false
}
func (s seatPose) local(x, y float64) (float64, float64) {
	return (x - s.x) / s.scale, (y - s.y) / s.scale
}

// The visible pose owns live input. Before the first draw there is no
// animation to follow, so use the lifted position of the selected copy.
func (a *screens) pose(id engine.ID) cardPose {
	if v, ok := a.fan.at[id]; ok {
		return v
	}
	cards := a.view.Combat.Hand
	i := handIndex(cards, id)
	return fanCard(i, len(cards), i).lowered(a.extra)
}

func (a *screens) cardPoint(id engine.ID) (float64, float64) {
	return a.pose(id).local(a.in.x, a.in.y)
}

// A seated badge can extend below the socket's printed cost.
func (a *screens) socketAt(id engine.ID) int {
	v := a.pose(id)
	x, y := v.local(a.in.x, a.in.y)
	slots := engine.Sockets(a.combat().cardInHand(id))
	for i := range slots {
		dx, dy := v.socket(i, len(slots)).local(x, y)
		if math.Abs(dx) <= 26 && dy >= -9 && dy <= 60 {
			return i
		}
	}
	return -1
}

// All card views use this geometry. A seated die replaces exactly one
// label on the live copy, without changing the printed cost elsewhere.
func (v cardPose) drawSockets(p pen, c engine.Card, paid [3]engine.Roll) {
	slots := engine.Sockets(c)
	if len(slots) == 0 {
		s := v.socket(0, 0)
		p.to(s.x, s.y).sized(s.scale).socket("0")
	}
	for i, slot := range slots {
		s := v.socket(i, len(slots))
		q := p.to(s.x, s.y).sized(s.scale)
		if paid[i].ID != 0 {
			q.seated(paid[i])
		} else {
			q.socket(pick(slot.Same, "=", slot.Label)) // the word is too small to read on a narrow card
		}
	}
}

func (p pen) socket(caption string) {
	p.notched(-26, -8, 52, 50, 10, candle)
	p.notched(-23, -5, 46, 44, 8, trayFloor)
	p.fitted(label, 24, 0, 17, 43, bone, middle, caption)
}

// A reserved roll shows both pips and the same badges as the dice tray.
// Low-chroma metal and dark pips distinguish a paid die from the warm,
// still-empty socket. Show the mark of the actual roll.
func (q pen) seated(die engine.Roll) {
	q.notched(-26, -8, 52, 50, 9, hex("#68777e"))
	q.notched(-23, -5, 46, 44, 7, hex("#abbac0"))
	q.notched(-20, -2, 40, 38, 5, hex("#96a8b0"))
	q.box(-16, -2, 32, 2, hex("#c5ced1"))
	q.pips(0, 17, 32, die.Value, hex("#25343e"))
	q.shaded(.16).markBadge(die, 0, 44, 25)
	q.shaded(.16).enchantBadge(die, 23, -5, 25)
}
func markHint(name string) string {
	return name + " · Triggers matching bonuses when spent."
}

// Limit help about a mark to its icon. The rest of a die says what's on it if
// there's an enchant or it grew, and ordinary dice stay quiet.
func (a *screens) dieHint(id engine.ID) string {
	i := slices.IndexFunc(a.view.Combat.Rolls, func(d engine.Roll) bool { return d.ID == id })
	d := a.view.Combat.Rolls[i]
	x, size := a.dieSlot(i)
	switch {
	case d.MarkID != "" && onBadge(a.in.x-x, a.in.y-a.diceY()-.515*size, .47*size):
		return markHint(d.Mark)
	case engine.Besides(d) != "":
		return engine.Face(d)
	}
	return ""
}
func onBadge(x, y, size float64) bool { return math.Abs(x) <= size/2 && math.Abs(y) <= size/2 }

func (a *screens) cardHint(id engine.ID) string {
	c := a.combat().cardInHand(id)
	x, y := a.cardPoint(id)
	slot := a.socketAt(id)
	if slot < 0 {
		dx, dy := a.pose(id).socket(0, 0).local(x, y)
		if math.Abs(dx) <= 26 && math.Abs(dy-17) <= 25 && len(engine.Sockets(c)) == 0 {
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
	x, y = a.pose(c.ID).socket(slot, len(slots)).local(x, y)
	if a.aim.card == c.ID {
		d := a.combat().rollByID(a.aim.seats[slot])
		if d.Mark != "" && onBadge(x, y-44, 25) {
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
	if c.Mark == "" || a.pose(c.ID).open < .75 {
		return ""
	}
	desc := handLines(c)
	if desc.BonusLine < 0 {
		return ""
	}
	size, lines := a.kit.handText(c, desc)
	cy := lines[desc.BonusLine].y
	w := a.kit.width(label, size, desc.Lines[desc.BonusLine])
	scale := min(1., detailWidth/w)
	rightEdge := 110 + w*scale/2
	leftEdge := rightEdge - a.kit.width(label, size, c.Mark)*scale
	if withinWord(x, y, leftEdge, rightEdge, cy, size*scale) {
		return fmt.Sprintf(pick(c.Hits > 1, "Spend a die marked %s for +%d damage on each hit.", "Spend a die marked %s for +%d damage."), c.Mark, c.Bonus)
	}
	return ""
}

// A fitted word can be much smaller than the entire line.
func withinWord(x, y, x0, x1, cy, size float64) bool {
	return x >= x0 && x <= x1 && math.Abs(y-cy) <= size*.58
}
