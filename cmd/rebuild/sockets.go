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
	return v.hitsTab(u, w, len(engine.Sockets(a.cardInHand(id))))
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
	slots := engine.Sockets(a.cardInHand(id))
	for i := range slots {
		dx, dy := v.socket(i, len(slots)).local(x, y)
		if math.Abs(dx) <= 26 && dy >= -9 && dy <= 60 {
			return i
		}
	}
	return -1
}

// The reserved roll goes only on this physical copy. Draw it on the
// same socket even while the player inspects a different card.
func (a *screens) handSockets(p pen, c engine.Card, v cardPose) {
	slots := engine.Sockets(c)
	if len(slots) == 0 {
		s := v.socket(0, 0)
		p.to(s.x, s.y).sized(s.scale).socket(0, "0")
	}
	for i, slot := range slots {
		s := v.socket(i, len(slots))
		q := p.to(s.x, s.y).sized(s.scale)
		if id := a.aim.seats[i]; a.aim.card == c.ID && id != 0 {
			q.seated(a.rollByID(id))
		} else {
			q.socket(0, slot.Label)
		}
	}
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

// A reserved roll shows both pips and the same badge as the dice tray.
// Low-chroma metal and dark pips distinguish a paid die from the warm,
// still-empty socket. Keep the actual roll's enchantment intact.
func (q pen) seated(die engine.Roll) {
	q.notched(-26, -8, 52, 50, 9, hex("#68777e"))
	q.notched(-23, -5, 46, 44, 7, hex("#abbac0"))
	q.notched(-20, -2, 40, 38, 5, hex("#96a8b0"))
	q.box(-16, -2, 32, 2, hex("#c5ced1"))
	q.pips(0, 17, 32, die.Value, hex("#25343e"))
	q.shaded(.16).dieBadge(die, 0, 44, 25)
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
		if onBadge(a.in.x-x, a.in.y-a.diceY()-.515*size, .47*size) {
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
		dx, dy := a.pose(id).socket(0, 0).local(x, y)
		if c.Cost == "free" && math.Abs(dx) <= 26 && math.Abs(dy-17) <= 25 {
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
		d := a.rollByID(a.aim.seats[slot])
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
	lines := handLines(c)
	for i, text := range lines {
		if !strings.HasSuffix(text, " with "+c.Mark) {
			continue
		}
		size, cy := handLine(i, len(lines))
		w := a.kit.width(label, size, text)
		scale := min(1., 193/w)
		rightEdge := 110 + w*scale/2
		leftEdge := rightEdge - a.kit.width(label, size, c.Mark)*scale
		if withinWord(x, y, leftEdge, rightEdge, cy, size*scale) {
			return fmt.Sprintf("Spend a die marked %s for +%d damage.", c.Mark, c.Bonus)
		}
	}
	return ""
}

// A fitted word can be much smaller than the entire line.
func withinWord(x, y, x0, x1, cy, size float64) bool {
	return x >= x0 && x <= x1 && math.Abs(y-cy) <= size*.58
}

func cardLine(i, count int) (float64, float64) {
	return min(23., 100./float64(count)), 204 + float64(i)*min(34, 110./float64(count))
}
