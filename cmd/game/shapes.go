package main

import (
	"image"
	"image/color"
	"math"
	"slices"

	"github.com/hajimehoshi/ebiten/v2"

	"knifedrop/look"
)

// Shapes are drawn as triangles, straight onto the screen. The engine can fill in a shape itself,
// but it uses another texture first, and going back and forth between the two for every few
// shapes is far too slow.

// A mesh holds triangles. Every corner is there twice, half a dot inside the shape
// and half a dot outside, and the colour fades between them so that the edge is smooth.
type mesh struct {
	corners []ebiten.Vertex
	order   []uint32
	c       ebiten.ColorScale
}

// corner adds one, on the edge. out is which way is out, and how far it is for the edge to move
// by one dot.
func (m *mesh) corner(at, out look.Point) {
	m.corners = append(m.corners, ebiten.Vertex{
		DstX: float32(at[0] - out[0]/2), DstY: float32(at[1] - out[1]/2), SrcX: dotAt, SrcY: dotAt,
		ColorR: m.c.R(), ColorG: m.c.G(), ColorB: m.c.B(), ColorA: m.c.A(),
	}, ebiten.Vertex{DstX: float32(at[0] + out[0]/2), DstY: float32(at[1] + out[1]/2), SrcX: dotAt, SrcY: dotAt})
}

// inside is a triangle between three corners.
func (m *mesh) inside(a, b, c int) { m.order = append(m.order, uint32(2*a), uint32(2*b), uint32(2*c)) }

// edge is where the colour fades, between two corners.
func (m *mesh) edge(a, b int) {
	in, out, next, beyond := uint32(2*a), uint32(2*a+1), uint32(2*b), uint32(2*b+1)
	m.order = append(m.order, in, out, next, out, beyond, next)
}

// outline is the corners of a shape, in real dots.
type outline []look.Point

// outlined is where the corners of a shape are on the screen, given as x and y after x and y.
func (p pen) outlined(o outline, points []float64) outline {
	o = o[:0]
	for i := 0; i+1 < len(points); i += 2 {
		x, y := p.m.Apply(points[i], points[i+1])
		if at := (look.Point{x, y}); len(o) == 0 || !same(o[len(o)-1], at) {
			o = append(o, at)
		}
	}
	if n := len(o); n > 1 && same(o[0], o[n-1]) {
		return o[:n-1]
	}
	return o
}

// same is whether two corners are in one place, so there's no edge between them.
func same(a, b look.Point) bool {
	dx, dy := a[0]-b[0], a[1]-b[1]
	return dx*dx+dy*dy < .01*.01
}

// around is a corner, counting on past the last one to the first.
func (o outline) around(i int) look.Point { return o[(i+len(o))%len(o)] }

// turn is how sharply you'd turn at b on your way from a to c, and which way.
func turn(a, b, c look.Point) float64 {
	return (b[0]-a[0])*(c[1]-b[1]) - (b[1]-a[1])*(c[0]-b[0])
}

const straight = 1e-6 // less of a turn than this isn't one

// way is which way round the corners go: 1 or -1, or 0 if there's nothing inside.
func (o outline) way() float64 {
	area := 0.0
	for i, at := range o {
		next := o.around(i + 1)
		area += at[0]*next[1] - next[0]*at[1]
	}
	return pick(math.Abs(area) < straight, 0, math.Copysign(1, area))
}

// convex is whether it never bends inwards.
func (o outline) convex(way float64) bool {
	for i, at := range o {
		if turn(o.around(i-1), at, o.around(i+1))*way < -straight {
			return false
		}
	}
	return true
}

// outward is how far to move a corner so that both of its edges move out by one dot.
func (o outline) outward(i int, way float64) look.Point {
	ax, ay := facing(o.around(i-1), o[i], way)
	bx, by := facing(o[i], o.around(i+1), way)
	far := 1 / max(.5, 1+ax*bx+ay*by) // a sharp point would go on for ever
	return look.Point{(ax + bx) * far, (ay + by) * far}
}

// facing is the way out through an edge.
func facing(a, b look.Point, way float64) (x, y float64) {
	dx, dy := b[0]-a[0], b[1]-a[1]
	long := math.Sqrt(dx*dx + dy*dy)
	return way * dy / long, -way * dx / long
}

// into fills it in, along with whatever's in a mesh already.
func (o outline) into(m *mesh) {
	way, first := o.way(), len(m.corners)/2
	if way == 0 {
		return
	}
	for i, at := range o {
		m.corner(at, o.outward(i, way))
		m.edge(first+i, first+(i+1)%len(o))
	}
	if !o.convex(way) {
		o.clip(m, first, way)
		return
	}
	for i := 2; i < len(o); i++ {
		m.inside(first, first+i-1, first+i)
	}
}

// clip fills in a shape that bends inwards, by cutting off one corner after another. first is
// where its corners start in the mesh.
func (o outline) clip(m *mesh, first int, way float64) {
	left := make([]int, len(o))
	for i := range left {
		left[i] = i
	}
	for len(left) > 2 {
		n := len(left)
		i := max(0, slices.IndexFunc(left, func(at int) bool { return o.canCut(left, slices.Index(left, at), way) }))
		m.inside(first+left[(i+n-1)%n], first+left[i], first+left[(i+1)%n])
		left = slices.Delete(left, i, i+1)
	}
}

// canCut is whether a corner can come off without taking any of the outside with it.
func (o outline) canCut(left []int, i int, way float64) bool {
	n := len(left)
	a, b, c := left[(i+n-1)%n], left[i], left[(i+1)%n]
	if turn(o[a], o[b], o[c])*way <= straight {
		return false
	}
	return !slices.ContainsFunc(left, func(at int) bool {
		return at != a && at != b && at != c &&
			turn(o[a], o[b], o[at])*way >= 0 && turn(o[b], o[c], o[at])*way >= 0 && turn(o[c], o[a], o[at])*way >= 0
	})
}

// line is points along a curve, in real dots.
type line []look.Point

// along is which way it's going at one of its points.
func (l line) along(i int) look.Point {
	from, to := l[max(0, i-1)], l[min(len(l)-1, i+1)]
	long := math.Hypot(to[0]-from[0], to[1]-from[1])
	if long < straight {
		return look.Point{1, 0}
	}
	return look.Point{(to[0] - from[0]) / long, (to[1] - from[1]) / long}
}

// into fills in a line this thick, with round ends. It's pairs of corners, one on each side. At the
// ends they lean further and further forwards, until they meet.
func (l line) into(m *mesh, thick float64) {
	const round = 6 // how many steps it takes to turn a corner
	last := len(l) - 1
	for i := -round; i < 0; i++ {
		m.pair(l[0], l.along(0), thick/2, math.Pi/2*float64(i)/round)
	}
	for i, at := range l {
		m.pair(at, l.along(i), thick/2, 0)
	}
	for i := 1; i <= round; i++ {
		m.pair(l[last], l.along(last), thick/2, math.Pi/2*float64(i)/round)
	}
}

// pair adds a corner on each side of a line, and joins them to the pair before.
func (m *mesh) pair(at, along look.Point, far, lean float64) {
	n := len(m.corners) / 2
	sin, cos := math.Sincos(lean)
	for _, side := range []float64{1, -1} {
		out := look.Point{along[0]*sin - along[1]*cos*side, along[1]*sin + along[0]*cos*side}
		m.corner(look.Point{at[0] + out[0]*far, at[1] + out[1]*far}, out)
	}
	if n == 0 {
		return
	}
	m.inside(n-2, n-1, n)
	m.inside(n-1, n+1, n)
	m.edge(n-2, n)
	m.edge(n-1, n+1)
}

// dotAt is the middle of the picture that newDot makes.
const dotAt = 1.5

// newDot is a plain white dot, to colour triangles with. There's more white around it, so
// nothing else can show through at its edge.
func newDot() *ebiten.Image {
	img := ebiten.NewImage(3, 3)
	img.Fill(color.White)
	return img.SubImage(image.Rect(1, 1, 2, 2)).(*ebiten.Image)
}

// blank is an empty mesh. There's only one, so that drawing doesn't leave thousands of them behind.
// Fill it in before asking for another.
func (p pen) blank(c color.RGBA) *mesh {
	m := &p.kit.spare
	m.corners, m.order, m.c = m.corners[:0], m.order[:0], p.scale(c)
	return m
}

func (p pen) fill(m *mesh) {
	if len(m.order) == 0 || p.alpha <= 0 {
		return
	}
	p.on.DrawTriangles32(m.corners, m.order, p.kit.dot, &ebiten.DrawTrianglesOptions{ColorScaleMode: ebiten.ColorScaleModePremultipliedAlpha, Filter: ebiten.FilterLinear})
}

// shape fills in an outline, given as x and y after x and y.
func (p pen) shape(c color.RGBA, points ...float64) {
	if p.alpha <= 0 || c.A == 0 {
		return
	}
	m := p.blank(c)
	p.kit.outline = p.outlined(p.kit.outline, points)
	p.kit.outline.into(m)
	p.fill(m)
}

// A rectangle needs only two vertex colours for a smooth vertical fade.
// Tint the inner vertices at the bottom, leaving the outer edge transparent
// for the same antialiasing as the other shapes.
func (p pen) gradientBox(w, h float64, top, bottom color.RGBA) {
	if w <= 0 || h <= 0 {
		return
	}
	p.kit.outline = p.outlined(p.kit.outline, []float64{0, 0, w, 0, w, h, 0, h})
	m := p.blank(top)
	p.kit.outline.into(m)
	if len(m.corners) != 8 {
		return // a subpixel rectangle can collapse as it shrinks
	}
	c := p.scale(bottom)
	for _, i := range [...]int{2, 3} {
		v := &m.corners[2*i]
		v.ColorR, v.ColorG, v.ColorB, v.ColorA = c.R(), c.G(), c.B(), c.A()
	}
	p.fill(m)
}

// Build a narrow strip outside the shape instead of shading a full
// card. Each vertex pair fades from the ink rim to the outer edge.
func (p pen) lightBand(c color.RGBA, o outline, radius float64) *mesh {
	m := p.blank(c)
	way, reach := o.way(), radius*p.grain()
	for i, at := range o {
		n := o.outward(i, way)
		dx, dy := n[0]*reach, n[1]*reach
		m.corner(look.Point{at[0] + dx/2, at[1] + dy/2}, look.Point{dx, dy})
		m.edge(i, (i+1)%len(o))
	}
	return m
}

// Cache only the thin strips of dots behind enemy moves. Uploading
// hundreds of little meshes every frame costs more than drawing the moves.
// While the camera is moving, draw directly so the edges stay sharp.
type guides struct {
	// A taller window can move the rows without changing pixel density.
	rungs        []float64
	last, cached ebiten.GeoM
	rows         []*ebiten.Image
}

// Tint each row at draw time so a moving marker never invalidates the
// cached dots. During a camera move, use the same tint on the live mesh.
func (p pen) drawGuides(rungs [4]float64, tints [4]color.RGBA) {
	if p.alpha <= 0 {
		return
	}
	rows := p.kit.guides.fixedRows(p, rungs[:])
	for i, y := range rungs {
		if rows == nil {
			p.dotted(y, tints[i])
		} else {
			p.stamp(rows[i], tints[i])
		}
	}
}

// Wait for the camera to settle before allocating screen-space images.
func (g *guides) fixedRows(p pen, rungs []float64) []*ebiten.Image {
	if p.m != g.last {
		g.last = p.m
		return nil
	}
	if p.m != g.cached || !slices.Equal(g.rungs, rungs) {
		g.rebuild(p, rungs)
	}
	return g.rows
}

// stamp copies a cached layer at its original screen coordinates.
func (p pen) stamp(img *ebiten.Image, tint color.RGBA) {
	at := img.Bounds().Min
	var op ebiten.DrawImageOptions
	op.ColorScale = p.scale(tint)
	op.GeoM.Translate(float64(at.X), float64(at.Y))
	p.on.DrawImage(img, &op)
}

// Preserve the fractional position inside each row by drawing in screen
// coordinates, with an extra pixel either side for the smoothed edge.
func (g *guides) rebuild(p pen, rungs []float64) {
	for _, row := range g.rows {
		row.Deallocate()
	}
	g.rungs = append(g.rungs[:0], rungs...)
	g.cached, g.rows = p.m, g.rows[:0]
	p.alpha, p.shade = 1, 0 // Cache only the shape, independent of scene fades.
	for _, y := range rungs {
		x, top := p.m.Apply(180, y-1.5)
		end, bottom := p.m.Apply(1883, y+1.5)
		box := image.Rect(int(math.Floor(x))-1, int(math.Floor(top))-1, int(math.Ceil(end))+1, int(math.Ceil(bottom))+1)
		p.on = ebiten.NewImageWithOptions(box, &ebiten.NewImageOptions{Unmanaged: true})
		p.dotted(y, white)
		g.rows = append(g.rows, p.on)
	}
}

func (p pen) dotted(y float64, tint color.RGBA) {
	m := p.blank(tint)
	for x := 180.; x < 1880; x += 9 {
		top, bottom, right := y-1.5, y+1.5, x+3
		p.kit.outline = p.outlined(p.kit.outline, []float64{x, top, right, top, right, bottom, x, bottom})
		p.kit.outline.into(m)
	}
	p.fill(m)
}

// The same unit circle supplies every dot, including stretched shadows.
// Transform its outline before smoothing to retain a one-pixel edge.
var circle = func() (points [32]look.Point) {
	for i := range points {
		sin, cos := math.Sincos(2 * math.Pi * float64(i) / float64(len(points)))
		points[i] = look.Point{cos, sin}
	}
	return points
}()

func (p pen) dot(x, y, r float64, c color.RGBA) {
	var points [2 * len(circle)]float64
	for i, unit := range circle {
		points[2*i], points[2*i+1] = x+r*unit[0], y+r*unit[1]
	}
	p.shape(c, points[:]...)
}

// Stroke reuses the same screen-space path for a line and its edging.
func (p pen) stroke(l line, thick float64, c color.RGBA) {
	m := p.blank(c)
	l.into(m, thick*p.grain())
	p.fill(m)
}
