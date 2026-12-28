package main

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

// shimmer is the border of a card that's worth playing right now: light all the way round, with
// two brighter glints chasing each other along it. With less movement on, it only glows.
func (a *playfield) shimmer(p pen, f face) {
	const (
		border      = 10.0
		rings, each = 9, 3.4    // the light around the border, and how much further out each ring of it is
		beat, lap   = 420, 2600 // milliseconds
	)
	bright, at := .85, 0.0
	if !a.prefs.Still {
		bright, at = .8+.2*math.Sin(a.now/beat), a.now/lap
	}
	shape := p.kit.picture("frames/" + f.Frame + "-shadow")
	for i := rings; i > 0; i-- {
		p.faded(.24*bright*(1-float64(i)/(rings+1))).glinting(shape, border+float64(i)*each, at)
	}
	p.glinting(shape, border, at)
}

// glinting is a card's shape, bigger than the card by a little on every side. at is how many times
// the glints have been round it.
func (p pen) glinting(shape *ebiten.Image, by, at float64) {
	if shape == nil {
		return
	}
	w, h := cardWide+2*by, cardHigh+2*by
	shape = p.kit.sized(shape, w*p.grain()/float64(shape.Bounds().Dx()))
	from := shape.Bounds()
	m := &p.kit.spare
	m.corners, m.order = m.corners[:0], m.order[:0]
	corner := func(u, v float64, c color.RGBA) {
		x, y := p.m.Apply((u-.5)*w, v*h-by)
		s := p.scale(c)
		m.corners = append(m.corners, ebiten.Vertex{
			DstX: float32(x), DstY: float32(y),
			SrcX: float32(float64(from.Min.X) + u*float64(from.Dx())), SrcY: float32(float64(from.Min.Y) + v*float64(from.Dy())),
			ColorR: s.R(), ColorG: s.G(), ColorB: s.B(), ColorA: s.A(),
		})
	}
	const steps = 48
	corner(.5, .5, lamp)
	for i := range steps {
		round := float64(i) / steps
		u, v := edgeAt(round)
		corner(u, v, blend(lamp, white, glint(round-at)))
		m.order = append(m.order, 0, uint32(1+i), uint32(1+(i+1)%steps))
	}
	p.on.DrawTriangles32(m.corners, m.order, shape, &ebiten.DrawTrianglesOptions{ColorScaleMode: ebiten.ColorScaleModePremultipliedAlpha, Filter: ebiten.FilterLinear})
}

// edgeAt is a place on the edge of a box that's 1 by 1. round is how far around it is, from 0 to 1,
// with a quarter for each side.
func edgeAt(round float64) (u, v float64) {
	side, along := math.Modf(round * 4)
	switch side {
	case 0:
		return along, 0
	case 1:
		return 1, along
	case 2:
		return 1 - along, 1
	}
	return 0, 1 - along
}

// glint is how bright it is this far around from a glint, from 0 to 1. There are two of them, on
// opposite sides.
func glint(round float64) float64 { return math.Pow(math.Cos(2*math.Pi*round), 6) }

// blend is part of the way from one colour to another.
func blend(from, to color.RGBA, by float64) color.RGBA {
	part := func(a, b uint8) uint8 { return uint8(float64(a) + (float64(b)-float64(a))*by) }
	return color.RGBA{part(from.R, to.R), part(from.G, to.G), part(from.B, to.B), part(from.A, to.A)}
}
