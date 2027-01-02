package main

import (
	"fmt"
	"math"

	"knifedrop/engine"
)

// The drop target and the highlight use the same choices as activation.
// A particular roll can be ineligible even with charges left.
func (a *screens) abilityLive() bool {
	if id := a.pickedRoll(); id != 0 {
		_, ok := a.combat().about(id, "ability")
		return ok
	}
	return a.available("ability")
}

func (a *screens) abilityPlate(p pen) {
	d := a.combat().rollByID(a.pickedRoll())
	hot := a.under().kind == "ability"
	lit := a.abilityLive() && (a.aim.ability || hot || d.ID != 0)
	a.abilityFace(p.to(abilityX, a.abilityY()), lit, d)
	a.dropPreview(p, hot && a.held.kind == "die", d)
	if a.flying() {
		a.animateFlight(p, aqua)
	}
}

// The tab above the frame is also a valid drop, just like a card socket.
func (a *screens) abilityAreas() {
	if !a.abilityLive() {
		return
	}
	a.area("ability", 0, abilityX-161, a.abilityY(), 322, abilityHeight)
	a.area("ability", 0, abilityX-30, a.abilityY()-29, 60, 32)
}

// The central socket is the same size and label as a lifted card socket.
func (a *screens) abilityFace(p pen, lit bool, d engine.Roll) {
	ability := a.view.Combat.Ability
	q := p
	if ability.Remaining == 0 && !a.flying() {
		q = q.shaded(.41)
	}
	if lit || a.flying() {
		q.notched(-166, -5, 332, abilityHeight+10, 12, lamp)
	}
	q.notched(-161, 0, 322, abilityHeight, 8, pick(lit, candle, aqua))
	q.notched(-157, 4, 314, abilityHeight-8, 6, ink)
	a.abilityArt(q, lit)
	p.charges(ability)
	q.box(-154, 120, 308, 3, hex("#33737c"))
	q.fitted(bold, 31, 0, 147, 300, cream, middle, ability.Name)
	q.fitted(label, 23, 0, 189, 297, bone, middle, ability.Text)
	detail := q.to(0, 224)
	switch {
	case a.flying():
		detail.faceChange(a.flight.before.Value, a.combat().rollByID(a.current.Source).Value)
	case d.AbilityValue != 0:
		detail.faceChange(d.Value, d.AbilityValue)
	default:
		detail.fitted(label, 23, 0, 0, 295, aqua, middle, ability.Hint)
	}
	q.sized(1.08).to(0, -17).socket(engine.AbilitySocket(ability).Label)
}

// Snap the dragged die to the same socket even when dropping on the text.
func (a *screens) dropPreview(p pen, over bool, d engine.Roll) {
	if !over {
		a.arrival = dieApproach{}
		return
	}
	if a.arrival.at == 0 {
		a.arrival = dieApproach{a.now, a.in.x, a.in.y}
	}
	x, y, size := a.arrival.position(a.now, a.abilityY())
	p.pickedDie(x, y, size, d)
}

func (p pen) faceChange(before, after int) {
	p.write(bold, 27, -42, 0, bone, middle, fmt.Sprint(before))
	p.box(-17, -2, 29, 4, aqua)
	p.shape(aqua, 10, -9, 21, 0, 10, 9)
	p.write(bold, 27, 42, 0, cream, middle, fmt.Sprint(after))
}

// Use individual pips while they remain legible. A larger authored
// supply uses a meter with the exact same numeric count.
func (p pen) charges(a engine.Ability) {
	q := p.to(127, 8).sized(.81)
	inset := float64(max(0, 4-a.Charges)) * 12
	q.notched(-23, inset, 46, 135-2*inset, 8, ink)
	if a.Charges > 6 {
		h := 92 * float64(a.Remaining) / float64(a.Charges)
		q.box(-10, 10, 20, 92, ridge)
		q.box(-10, 102-h, 20, h, blue)
	} else {
		step := min(24., 96./float64(a.Charges))
		for i := range a.Charges {
			y := 106 - inset - step*float64(i+1)
			q.notched(-11, y, 22, step-3, 3, pick(i < a.Remaining, blue, ridge))
			q.notched(-8, y+3, 16, step-9, 2, pick(i < a.Remaining, hex("#64caff"), trayFloor))
			if i < a.Remaining {
				q.box(-6, y+5, 12, 3, hex("#e1faff"))
			}
		}
	}
	q.fitted(label, 20, 0, 118-inset, 44, cream, middle, fmt.Sprintf("%d/%d", a.Remaining, a.Charges))
}

// Paint the art in its own clip. The same puppet and angular shafts of
// light as the hand tie this action to the class, even without a label.
func (a *screens) abilityArt(p pen, lit bool) {
	q := p.to(-154, 5).portrait(308, 115.)
	q.box(0, 0, 308, 153, hex("#102433"))
	c := q.to(185, 59.).sized(.80)
	for i := range 13 {
		c.turned(27.692*float64(i)).shape(hex("#225765"), 0, 0, -36, 270, 44, 270)
	}
	c.glow(0, 0, 188, 153, aqua, .46)
	if a.view.Combat.Ability.Action == "rotate" {
		a.wheel(c, lit)
	} else {
		// A die between two arrows illustrates turning the die over.
		c.notched(-36, -36, 72, 72, 10, ink)
		c.notched(-32, -32, 64, 64, 8, bone)
		c.pips(0, 0, 49, 5, ink)
		for i := range 2 {
			arrow := c.turned(180 * float64(i))
			arrow.box(-34, -53, 67, 7, candle)
			arrow.shape(candle, 24, -65, 46, -50, 24, -35)
		}
	}
	a.posed(q, a.view.Art, 64, 190, 163)
	q.glow(108, 33, 42, 48, aqua, .67)
}

// Rotate the wheel only as a visual cue. The actual face comes from Core.
func (a *screens) wheel(c pen, lit bool) {
	spin := 0.
	if a.flying() {
		spin = 300 * smoothFlight((a.now-a.since)/490)
	} else if lit {
		spin = math.Mod(a.idling()/25, 360)
	}
	// Six spokes advance one face. A fixed pointer and turning disc
	// distinguish the wheel artwork from the actual drop target above it.
	r := c.turned(spin)
	r.dot(0, 0, 61, ink)
	r.dot(0, 0, 56, candle)
	r.dot(0, 0, 51, hex("#59392c"))
	r.dot(0, 0, 44, ink)
	r.dot(0, 0, 41, hex("#0c5361"))
	for i := range 6 {
		k := r.turned(60 * float64(i))
		k.box(-4, -44, 8, 39, ink)
		k.box(-1.6, -45, 3.2, 37, hex("#efb965"))
		k.diamond(0, -51, 9, ink)
		k.diamond(0, -51, 6.5, aqua)
		k.turned(30).diamond(0, -33, 5, cream)
	}
	r.dot(0, 0, 23, ink)
	r.dot(0, 0, 18, candle)
	r.dot(0, 0, 14, hex("#177d87"))
	r.diamond(0, 0, 11, cream)
	c.shape(ink, -13, -68, 13, -68, 0, -43)
	c.shape(cream, -8, -65, 8, -65, 0, -50)
}
