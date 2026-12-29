package main

import (
	"image/color"
	"math"

	"knifedrop/look"
)

// An effect that lasts can have a picture that hovers near someone, such as a spirit. It's there to
// remind you that they have something. The symbols under them say how many.

// hue is the colour for as many stacks as they have.
func (o *ailment) hue() color.RGBA {
	if len(o.Colours) == 0 {
		return white
	}
	return hex(o.Colours[min(max(1, o.stacks), len(o.Colours))-1])
}

// hoverSpot is how far something hovers from the middle of someone, and how far up them it is, from 0 to 1.
type hoverSpot struct{ back, up float64 }

// They're in an arc, so that 3 fit without covering each other, or the number of the next hit.
var hoverSpots = map[look.Hover]hoverSpot{
	look.HoversHigh:   {180, .94},
	look.HoversMiddle: {256, .55},
	look.HoversLow:    {188, .23},
	look.HoversOver:   {58, 1},
}

// besides is how much further back and further up each one goes if there are others in the same spot. So you can
// see them all, and they move up as the ones before them go.
var besides = []hoverSpot{{0, 0}, {46, -.38}, {32, -.76}}

// spot is where this one hovers, or somewhere between two places if it's moving.
func (o *ailment) spot() hoverSpot {
	at, last := hoverSpots[o.Hovers], len(besides)-1
	from := min(int(o.place), last)
	a, b, part := besides[from], besides[min(from+1, last)], o.place-float64(from)
	return hoverSpot{at.back + a.back + (b.back-a.back)*part, at.up + a.up + (b.up-a.up)*part}
}

// before is how many others hover in the same spot, and came first.
func (a *actor) before(i int) int {
	n := 0
	for _, o := range a.ails[:i] {
		if o.Hovers != "" && o.Hovers == a.ails[i].Hovers {
			n++
		}
	}
	return n
}

// hovering draws one that drifts up and down, and a little from side to side. It stays at their back,
// where nothing covers it, so you can tell what it is at any moment.
func (a *playfield) hovering(p pen, who *actor, tall float64, each ailment) {
	img := p.kit.picture("effects/" + each.Picture)
	if img == nil {
		return
	}
	size := img.Bounds().Size()
	wide, high := each.Size, each.Size*float64(size.Y)/float64(size.X)
	at := a.hoversAt(who, tall, each) // it stays upright, even if they fall
	p.to(at[0], at[1]).stretched(-who.away(), 1).
		faded(each.is*.92).tinted(img, -wide/2, -high/2, wide, high, each.tint)
}

// hoversAt is where one is on the stage now.
func (a *playfield) hoversAt(who *actor, tall float64, each ailment) look.Point {
	const drifts, rises = 4, 5 // how far it goes each way
	at, turn := each.spot(), a.steps(each.Takes)*2*math.Pi
	return look.Point{who.x + who.lunge + (at.back-drifts*math.Cos(turn))*who.away(), floor + rises*math.Sin(turn*2) - at.up*who.top(tall)}
}
