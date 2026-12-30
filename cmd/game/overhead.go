package main

import (
	"math"

	"knifedrop/look"
	"knifedrop/sim"
)

// overheadAt returns an upright centre in stage coordinates. Use the pose
// for placement, then leave its rotation behind so the symbol stays legible.
// Back is the preferred distance towards the outside of the fight. Edge
// reserves space already taken by another marker on the same person.
func (a *playfield) overheadAt(who *actor, tall, size, back, edge float64) look.Point {
	body := pen{kit: a.kit}.standing(who, floor, tall, a.now)
	head := a.kit.head(who.puppet)
	who.puppet.StandInto(a.kit.bones, who.pose)
	drawing := body.sized(tall/look.Tall).to(-look.Feet[0], -look.Feet[1])
	x, top := drawing.headTop(head)
	side := who.away()
	x += side * back
	if edge != 0 {
		x += side * max(0, size/2+6-(x-edge)*side)
	}
	top = drawing.clearEquipment(who, head, x, top)
	top = a.aboveSpirits(who, tall, top)
	x = a.besideSigns(who, x, top-7-size, size)
	x = min(wide-size/2-4, max(size/2+4, x))
	return look.Point{x, top - 7 - .54*size}
}

// A hex can bring a spirit to the very actor it exposes. Leave its
// existing hover and flight path intact and lift the smaller marker.
func (a *playfield) aboveSpirits(who *actor, tall, top float64) float64 {
	for _, spirit := range who.ails {
		if spirit.Hovers == look.HoversOver && spirit.is > 0 {
			at := a.hoversAt(who, tall, spirit)
			top -= min(1, 2*spirit.is) * max(0, top-(at[1]-spirit.Size/2))
		}
	}
	return top
}

// Project the head box, including the hat or plume. The vertical extent
// of the rotated box is the sum of the two projected half axes.
func (p pen) headTop(head box) (float64, float64) {
	if head.left >= head.right {
		return p.m.Apply(look.Feet[0], look.Feet[1]-look.Tall)
	}
	m := p.moved(p.kit.bones[head.bone]).m
	x, y := m.Apply((head.left+head.right)/2, (head.top+head.bottom)/2)
	extent := math.Abs(m.Element(1, 0))*(head.right-head.left) + math.Abs(m.Element(1, 1))*(head.bottom-head.top)
	return x, y - extent/2
}

// A sword or staff can sweep across the space above the head during
// recoil. Use its posed tip and taper the clearance off to either side.
// This only needs the drawing dimensions, never a GPU pixel readback.
func (p pen) clearEquipment(who *actor, head box, x, top float64) float64 {
	names := p.kit.partNames(who.puppet)
	for i, part := range who.puppet.Parts {
		if part.Bone == head.bone || part.Y >= head.top || !part.Visible(who.pose) {
			continue
		}
		img := p.kit.picture(names[i])
		if img == nil {
			continue
		}
		width := float64(img.Bounds().Dx()) / who.puppet.Scale
		posed := p.moved(p.kit.bones[part.Bone])
		top = min(top, posed.tipHeight(part, width, x))
	}
	return top
}

// A long hammer may be held by the middle. Sample along the top edge
// so either end can lift the marker as the weapon turns.
func (p pen) tipHeight(part look.Part, width, x float64) float64 {
	top := math.Inf(1)
	for i := range 5 {
		tipX, tipY := p.m.Apply(part.X+width*float64(i)/4, part.Y)
		top = min(top, tipY+max(0, math.Abs(x-tipX)-9))
	}
	return top
}

// Keep the marker under the pennant when there's room. On tall rigs and
// multi-line plans only the outer edge has room. A passing sign gets its
// own space until it fades, then the marker eases back towards the head.
func (a *playfield) besideSigns(who *actor, x, top, size float64) float64 {
	side := who.away()
	// A lunge takes the actor away from their stationary signs. Keep
	// the marker travelling with the actor instead of pinning it there.
	avoid := 1 - look.Ease(math.Abs(who.lunge)/(ranksApart/2))
	end, half := a.signBounds(who)
	if top < end {
		margin := half*min(1, (end-top)/22) + size/2 + 4
		x += avoid * side * max(0, margin-(x-who.x)*side)
	}
	for _, f := range a.floats {
		if math.Abs(f.x-who.x) > 70 {
			continue
		}
		width, pop := f.dimensions(a.kit, a.now)
		extra := max(0, (width*pop+size)/2+7-(x-f.x)*side)
		x += avoid * side * extra * (1 - look.Ease(((a.now-f.since)/floatTakes-.8)/.2))
	}
	return x
}

// signBounds measures the current hanging plan, including extra rows.
// The hero's incoming total always occupies the lowest rung.
func (a *playfield) signBounds(who *actor) (end, half float64) {
	if who == a.you() {
		return rungs[0] + 48, 60
	}
	for _, e := range a.view.Enemies {
		if a.people[e.Num] != who || len(e.Signs) == 0 {
			continue
		}
		size, width := a.kit.planDimensions(e)
		return a.signsAt[e.Num] + planDepth(e, size), width/2 + size*.32
	}
	return 0, 0
}

// Short effects follow the same head and scale as lasting markers, even
// when a large enemy has a different drawing height from its neighbours.
func (a *playfield) overheadFlare(who *actor, id sim.Subject, size float64) look.Point {
	tall := youTall
	if e := enemyIn(a.view, id); e != nil {
		tall = foeHeight(*e)
	}
	return a.overheadAt(who, tall, size, 0, 0)
}

// Render an overhead aura just once, in front. The gain clock is local
// to this actor so refilling a stack can play the opening again.
func (a *playfield) overheadAura(p pen, who *actor, tall float64, each ailment, edge float64) float64 {
	if each.Split != "" {
		frame := each.guardAt(a.now, a.prefs.Still, who == a.you())
		at := a.overheadAt(who, tall, frame.height, frame.back, edge)
		frame.draw(p.to(at[0], at[1]), each)
		return at[0] + who.away()*frame.height/2
	}
	at := a.overheadAt(who, tall, each.Size, 0, edge)
	q := p.to(at[0], at[1]).faded(each.is)
	half := each.Size / 2
	if each.Shader != "" {
		q.cast(each.Effect, beam{from: look.Point{-half, 0}, to: look.Point{half, 0}, t: a.steps(each.Takes), much: each.is, part: whole})
	}
	if each.Picture != "" {
		q.badge(each.Picture, each.Size)
	}
	return at[0] + who.away()*half
}

// Keep the original aspect ratio when using an existing picture as a marker.
func (p pen) badge(name string, height float64) {
	img := p.kit.picture("effects/" + name)
	if img == nil {
		return
	}
	w := height * float64(img.Bounds().Dx()) / float64(img.Bounds().Dy())
	p.picture(img, -w/2, -height/2, w, height)
}
