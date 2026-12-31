package main

import (
	"math"

	"github.com/hajimehoshi/ebiten/v2"

	"knifedrop/engine"
)

// Lantern and Hook pull the same way until the face is clear. A peek
// stays lifted for reading, while a swap lands flush on the new top.
func (p pen) pull(i int, t, lift float64) (pen, float64) {
	x := stackX(i)
	direction := pick(i == 2, -1., 1.)
	if t < .5 {
		p = p.beside(x, direction)
	}
	slide := math.Pow(math.Sin(math.Pi*t), 2)
	q := p.to(x+direction*562*slide, 479-31*slide+9*lift).turned(4 * direction * slide)
	q = q.sized(1 + .075*lift)
	q.to(6, 13).notched(-253, -336, 506, 672, 24, faint(ink, .45*min(1, slide+lift)))
	return q, direction * .37 * slide
}

// Only one stack can be in motion. Capture its moving face once so the
// illustration, text and trim share the same transform and clipping.
func (a *screens) captureRoom(p pen, r engine.Room, preview bool) *ebiten.Image {
	if a.movingFace == nil {
		scale := p.grain()
		a.movingFace = ebiten.NewImage(int(math.Ceil(512*scale)), int(math.Ceil(678*scale)))
		face := pen{kit: p.kit, on: a.movingFace, alpha: 1}
		a.room(face.sized(scale).to(6, 6), r, preview)
	}
	return a.movingFace
}

// Clip in stage coordinates so all three stacks behave identically at
// standard and Retina resolutions.
func (p pen) beside(x, direction float64) pen {
	edge, _ := p.m.Apply(x+direction*254, 0)
	r := p.on.Bounds()
	if direction > 0 {
		r.Min.X = int(math.Ceil(edge))
	} else {
		r.Max.X = int(math.Floor(edge))
	}
	p.on = p.on.SubImage(r).(*ebiten.Image)
	return p
}

// Project a rigid card around its vertical axis. Subdivide both ways
// so perspective stays smooth across the text and horizontal rules.
func (p pen) tiltCard(face *ebiten.Image, angle float64) {
	const cells = 16
	turn := rotation(point3{0, 1, 0}, angle)
	size := face.Bounds().Size()
	m := p.blank(white)
	for i := 0; i <= cells; i++ {
		u := float64(i) / cells
		edge := turn.apply(point3{(u - .5) * 512, 0, 0})
		k := 1500 / (1500 - edge[2])
		for j := 0; j <= cells; j++ {
			v := float64(j) / cells
			x, y := p.m.Apply(edge[0]*k, (v-.5)*678*k)
			m.corners = append(m.corners, ebiten.Vertex{DstX: float32(x), DstY: float32(y),
				SrcX: float32(u * float64(size.X)), SrcY: float32(v * float64(size.Y)),
				ColorR: 1, ColorG: 1, ColorB: 1, ColorA: float32(p.alpha)})
		}
	}
	for i := range cells {
		for j := range cells {
			n := uint32(i*(cells+1) + j)
			next := n + cells + 1
			m.order = append(m.order, n, n+1, next, next, n+1, next+1)
		}
	}
	p.on.DrawTriangles32(m.corners, m.order, face, &ebiten.DrawTrianglesOptions{Filter: ebiten.FilterLinear})
}
