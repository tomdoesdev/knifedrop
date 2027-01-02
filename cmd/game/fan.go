package main

import (
	"math"

	"knifedrop/engine"
)

// The hand has its own presentation clock. A saved game only needs the
// real card identities, never the angle or lift of a hovered copy.
type handFan struct {
	at   map[engine.ID]cardPose
	top  engine.ID
	last float64
	// Moving is true while any card is on its way.
	moving bool
}

// Rotate about the midpoint of the top edge. Width stays at 220 local
// units while the caption opens below the illustration.
type cardPose struct {
	x, y, scale, tilt float64
	open, inset, span float64
}

const (
	handCenter = 982.
	handHalf   = 550.
)

const (
	portraitScale = 1.09
	raisedHalf    = 116 * portraitScale
	raisedY       = 750.
	squaresY      = 815.
)

// The fan works in base-stage coordinates. Apply the window offset once
// per destination so the rendered pose itself remains the hit target.
func (v cardPose) lowered(by float64) cardPose {
	v.y += by
	return v
}

// Spread the resting squares in a shallow arc between dice and turn controls.
func restingCard(i, count int) cardPose {
	mid := float64(count-1) / 2
	t := (float64(i) - mid) / max(3., mid)
	step := min(218., 893./float64(max(1, count-1)))
	return cardPose{span: visibleSpan(i, count, step), x: handCenter + (float64(i)-mid)*step, y: squaresY + 35*t*t, scale: .94 - .02*t*t, tilt: 12.5 * t}
}

// Costs in an overlapping hand share its exposed edge. The last card
// has its full face available. This is independent of the draw limit.
func visibleSpan(i, count int, step float64) float64 {
	if i == count-1 {
		return 212
	}
	if count <= 5 {
		return min(212., (step-10)/.94)
	}
	return min(160, (step-8)/.94-5)
}

// A short hand stays centred. On a crowded fan, reserve a full face for
// the rightmost card only when a different card is lifted.
func focusedSpacing(count, focus int) (leftEdge, step float64) {
	if count <= 5 {
		const spacing = 193.
		// Bias the lift towards the outer cards. Otherwise a stationary
		// pointer at a far corner repeatedly lifts and releases the card.
		mid := float64(count-1) / 2
		return handCenter - raisedHalf - mid*spacing + (float64(focus)-mid)*16, spacing
	}
	room := 2 * (handHalf - raisedHalf)
	if focus == count-1 {
		return handCenter - handHalf, room / float64(count-1)
	}
	return handCenter - handHalf, (room - 202) / float64(count-2)
}

// Lay out from the edges of the raised face. Tuck the adjoining frame
// underneath, then move only its contents back into the visible portion.
func fanCard(i, count, focus int) cardPose {
	v := restingCard(i, count)
	if focus < 0 {
		return v
	}
	leftEdge, step := focusedSpacing(count, focus)
	start := leftEdge + float64(i)*step
	if i == focus {
		return cardPose{x: start + raisedHalf, y: raisedY, scale: portraitScale, open: 1, span: 212}
	}
	if i > focus {
		start += 2*raisedHalf - step
	}
	if i == focus+1 {
		const overlap = 18.
		start -= overlap
		v.inset = (overlap + 3) / v.scale
	}
	v.span = visibleSpan(i, count, step)
	t := v.tilt / 12.5
	v.y = squaresY + 3*t*t
	v.tilt *= 1.9 / 12.5
	v.x = start + v.scale*(110+105*math.Sin(v.tilt*math.Pi/180))
	return v
}

// Interpolate the frame and its hit area together, even when the pointer
// changes direction before the previous lift has finished.
func (v cardPose) toward(to cardPose, fraction float64) cardPose {
	v.x += (to.x - v.x) * fraction
	v.y += (to.y - v.y) * fraction
	v.tilt += (to.tilt - v.tilt) * fraction
	v.scale += (to.scale - v.scale) * fraction
	v.span += (to.span - v.span) * fraction
	v.open += (to.open - v.open) * fraction
	v.inset += (to.inset - v.inset) * fraction
	return v
}

// Undo the exact transform used by drawCard. Socket hits and keyword
// hovers must refer to the face under the pointer, even during a lift.
func (v cardPose) local(x, y float64) (float64, float64) {
	s, c := math.Sincos(v.tilt * math.Pi / 180)
	dx, dy := x-v.x, y-v.y
	return (c*dx+s*dy)/v.scale + 110, (c*dy - s*dx) / v.scale
}

func (v cardPose) contains(x, y float64) bool {
	if v.scale == 0 {
		return false
	}
	u, w := v.local(x, y)
	return u >= -5 && u <= 225 && w >= -9 && w <= 224+55*v.open
}

// Test the last painted faces in front-to-back order. Starting with the
// raised copy keeps the tuck from stealing a click intended for its edge.
func (a *screens) handFocus(cards []engine.Card) engine.ID {
	if a.until != 0 || a.panel != "" {
		return 0
	}
	if a.hitsCard(a.fan.top, a.in.x, a.in.y) {
		return a.fan.top
	}
	for i := len(cards) - 1; i >= 0; i-- {
		if a.hitsCard(cards[i].ID, a.in.x, a.in.y) {
			return cards[i].ID
		}
	}
	if a.underRaised(cards) {
		return a.fan.top
	}
	return a.aim.card
}

// At its outer corners, a raised card moves away from the pointer. It stays up
// while the pointer is where it rests, or it would drop and rise forever.
func (a *screens) underRaised(cards []engine.Card) bool {
	i := handIndex(cards, a.fan.top)
	return i >= 0 && restingCard(i, len(cards)).lowered(a.extra).contains(a.in.x, a.in.y)
}

// Reuse the same draw order for pointer hits and painting. Key poses by
// physical copy so duplicate cards never inherit each other's payments.
func (a *screens) handAreas() {
	focus := a.easeHand()
	for i, c := range a.view.Combat.Hand {
		if i != focus {
			a.zones = append(a.zones, zone{kind: "card", id: c.ID})
		}
	}
	if focus >= 0 {
		a.zones = append(a.zones, zone{kind: "card", id: a.fan.top})
	}
}

// EaseHand brings each card to where it is now. Doing it twice in a tick
// changes nothing, so the update can do it, and so can any drawing after it.
func (a *screens) easeHand() (focus int) {
	cards := a.view.Combat.Hand
	f := &a.fan
	f.prepare(cards, a.extra)
	f.top = a.handFocus(cards)
	focus = handIndex(cards, f.top)
	fraction := 1 - math.Exp(-max(0., a.now-f.last)/43)
	f.last, f.moving = a.now, false
	for i, c := range cards {
		to := fanCard(i, len(cards), focus).lowered(a.extra)
		at := f.at[c.ID].toward(to, fraction)
		if at.near(to) {
			at = to
		}
		f.at[c.ID], f.moving = at, f.moving || at != to
	}
	return focus
}

// A newly dealt card needs a starting pose before its first hit test.
func (f *handFan) prepare(cards []engine.Card, drop float64) {
	if f.at == nil {
		f.at = make(map[engine.ID]cardPose, len(cards))
	}
	for i, c := range cards {
		if _, ok := f.at[c.ID]; !ok {
			f.at[c.ID] = restingCard(i, len(cards)).lowered(drop)
		}
	}
}

func handIndex(cards []engine.Card, id engine.ID) int {
	for i, c := range cards {
		if c.ID == id {
			return i
		}
	}
	return -1
}
