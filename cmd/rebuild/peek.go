package main

import (
	"math"
	"slices"

	"github.com/hajimehoshi/ebiten/v2"

	"knifedrop/engine"
)

// A Lantern peek is disposable presentation. The run already knows the
// card below the top. Reopening or dismissing it never spends another tool.
type peekPanel struct {
	stack     int
	start     float64
	returning bool
	face      *ebiten.Image
}

const liftTime, returnTime = 560., 380.

// Hide this stack's heading and reminder while the moving card has
// its own caption, so the labels don't overlap or spoil the reveal.
func (a *screens) lifting(i int) bool {
	return a.panel == "below" && a.peek.stack == i
}

// Both the Lantern and the Below reminder name the exposed copy. The
// face behind it must have been disclosed by the engine before we draw it.
func (a *app) showBelow(top engine.ID) {
	for i, r := range a.view.Stacks {
		if r.ID == top && a.view.Below[i].ID != 0 {
			a.clear()
			a.panel = "below"
			a.peek = peekPanel{stack: i, start: a.now}
			return
		}
	}
}

// Hold the face up indefinitely. Consume the entire dismissing click and
// the return motion here, even if the pointer is over a live room or tool.
func (a *app) peekInput() {
	elapsed := a.now - a.peek.start
	if a.peek.returning {
		if elapsed >= returnTime {
			a.clear()
		}
		return
	}
	if slices.Contains(a.in.keys, ebiten.KeySpace) {
		a.peek.start = a.now - liftTime
		return
	}
	if a.in.released || a.in.cancel || containsEnter(a.in.keys) || slices.Contains(a.in.keys, ebiten.KeyEscape) {
		a.peek.returning = true
		a.peek.start = a.now - returnTime*(1-min(1, elapsed/liftTime))
		a.hear("slide")
	}
}

// The card slides sideways across an adjacent pile until it clears the
// original top, then comes back over that same stack. Reverse to put it back.
func (a *screens) review(p pen) {
	t := min(1, (a.now-a.peek.start)/liftTime)
	if a.peek.returning {
		t = max(0, 1-(a.now-a.peek.start)/returnTime)
	}
	i := a.peek.stack
	x := stackX(i)
	direction := pick(i == 2, -1., 1.)
	fade := min(1, t*2)
	a.veil(p, faint(ink, .76*fade))
	p.glow(x, 466, 495, 536, lamp, .38*t)
	title := p.faded(fade)
	title.notched(x-266, 68, 532, 54, 10, ink)
	title.fitted(label, 29, x, 95, 500, candle, middle, "Beneath "+a.view.Stacks[i].Name)
	// The original top occludes the trailing edge until the card clears it.
	if t < .5 {
		p = p.beside(x, direction)
	}
	slide := math.Pow(math.Sin(math.Pi*t), 2)
	q := p.to(x+direction*562*slide, 479-31*slide+9*t).turned(4 * direction * slide)
	q = q.sized(1 + .075*t*t*(3-2*t))
	q.to(6, 13).notched(-253, -336, 506, 672, 24, faint(ink, .45))
	if t == 1 {
		a.room(q.to(-250, -333), a.view.Below[i], true)
		return
	}
	a.liftedCard(q, direction*.37*slide)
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

// Capture the real room once for the moving face. Its portrait, frame and
// lettering tilt together. At rest the live room is drawn at native density.
func (a *screens) liftedCard(p pen, angle float64) {
	if a.peek.face == nil {
		scale := p.grain()
		a.peek.face = ebiten.NewImage(int(math.Ceil(512*scale)), int(math.Ceil(678*scale)))
		face := pen{kit: p.kit, on: a.peek.face, alpha: 1}
		a.room(face.sized(scale).to(6, 6), a.view.Below[a.peek.stack], true)
	}
	p.tiltCard(a.peek.face, angle)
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
				ColorR: 1, ColorG: 1, ColorB: 1, ColorA: 1})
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
