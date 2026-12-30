package main

import (
	"cmp"
	"image/color"
	"math"
	"slices"

	"knifedrop/look"
	"knifedrop/sim"
)

// A die is a lump of old bone, cut into a cube with chipped corners. It's turned in 3 dimensions, and then each side
// you can see is drawn flat, with ink between them, like everything else here. x goes right, y goes down, and z comes towards you.

type point3 [3]float64

func (a point3) dot(b point3) float64 { return a[0]*b[0] + a[1]*b[1] + a[2]*b[2] }

func (a point3) unit() point3 {
	long := math.Sqrt(a.dot(a))
	return point3{a[0] / long, a[1] / long, a[2] / long}
}

// attitude is which way something's turned. Each row is one line of a rotation.
type attitude [3]point3

func (m attitude) apply(p point3) point3 { return point3{m[0].dot(p), m[1].dot(p), m[2].dot(p)} }

func (m attitude) flipped() attitude {
	return attitude{{m[0][0], m[1][0], m[2][0]}, {m[0][1], m[1][1], m[2][1]}, {m[0][2], m[1][2], m[2][2]}}
}

// after turns one way, and then another.
func (m attitude) after(first attitude) attitude {
	by := first.flipped()
	var both attitude
	for i, row := range m {
		both[i] = by.apply(row)
	}
	return both
}

// rotation turns around a line through the middle, which has a length of 1.
func rotation(axis point3, angle float64) attitude {
	sin, cos := math.Sincos(angle)
	x, y, z, rest := axis[0], axis[1], axis[2], 1-cos
	return attitude{
		{cos + x*x*rest, x*y*rest - z*sin, x*z*rest + y*sin},
		{y*x*rest + z*sin, cos + y*y*rest, y*z*rest - x*sin},
		{z*x*rest - y*sin, z*y*rest + x*sin, cos + z*z*rest},
	}
}

// turning is the shortest way from one attitude to another.
func turning(from, to attitude) (axis point3, angle float64) {
	m := to.after(from.flipped())
	angle = math.Acos(max(-1, min(1, (m[0][0]+m[1][1]+m[2][2]-1)/2)))
	switch {
	case angle < .001:
		return point3{0, 0, 1}, 0
	case angle < math.Pi-.001:
		return point3{m[2][1] - m[1][2], m[0][2] - m[2][0], m[1][0] - m[0][1]}.unit(), angle
	}
	// Halfway round, both ways are as short. The longest column still points along the axis.
	longest := point3{}
	for i := range 3 {
		column := point3{m[0][i], m[1][i], m[2][i]}
		column[i]++
		if column.dot(column) > longest.dot(longest) {
			longest = column
		}
	}
	return longest.unit(), math.Pi
}

// side is one side of a die, from 1 to 6. right and down are along its edges, as you'd look at it.
type side struct {
	num              int
	out, right, down point3
}

// dieBody is what a die's made of, and what's cut into each side.
type dieBody struct {
	numbers [6]int
	tone    color.RGBA // mixed into the bone
	framed  bool       // it's a special kind, so there's a line round the inside of each side
}

var plainBody = dieBody{numbers: [6]int{1, 2, 3, 4, 5, 6}}

func (k *kit) bodyOf(n sim.DieNet) dieBody {
	b := dieBody{framed: n.Kind != sim.PlainDie, tone: k.colour(string(n.Kind), onDark)}
	for i, s := range n.Sides {
		b.numbers[i] = s.Shows
	}
	return b
}

// Opposite sides add up to 7.
var dieFaces = [6]side{
	{1, point3{0, 0, 1}, point3{1, 0, 0}, point3{0, 1, 0}},
	{6, point3{0, 0, -1}, point3{-1, 0, 0}, point3{0, 1, 0}},
	{2, point3{0, -1, 0}, point3{1, 0, 0}, point3{0, 0, 1}},
	{5, point3{0, 1, 0}, point3{1, 0, 0}, point3{0, 0, -1}},
	{3, point3{1, 0, 0}, point3{0, 0, -1}, point3{0, 1, 0}},
	{4, point3{-1, 0, 0}, point3{0, 0, 1}, point3{0, 1, 0}},
}

// pips is where the spots go on each side, from its middle.
var pips = [7][][2]float64{
	1: {{0, 0}},
	2: {{-1, -1}, {1, 1}},
	3: {{-1, -1}, {0, 0}, {1, 1}},
	4: {{-1, -1}, {1, -1}, {-1, 1}, {1, 1}},
	5: {{-1, -1}, {1, -1}, {0, 0}, {-1, 1}, {1, 1}},
	6: {{-1, -1}, {1, -1}, {-1, 0}, {1, 0}, {-1, 1}, {1, 1}},
}

// leaning is how a die sits. You look down on it, so the number that it shows is on the top, which is the biggest side
// and the brightest. You can see a little of 2 more under it.
var leaning = rotation(point3{1, 0, 0}, .44).after(rotation(point3{0, 0, 1}, .1)).after(rotation(point3{0, 1, 0}, .3))

// atRest is a die with one of its sides towards you.
func atRest(up int) attitude {
	i := slices.IndexFunc(dieFaces[:], func(s side) bool { return s.num == up })
	s := dieFaces[max(0, i)]
	return leaning.after(attitude{s.right, s.down, s.out})
}

const (
	dieNear  = .11  // how much bigger the near side looks
	dieInk   = .05  // the line between its sides, next to how big it is
	dieRim   = .085 // and the one round the outside
	pipApart = .46
	pipWide  = .24
)

// lampAt is where the light on dice comes from.
var lampAt = point3{-.25, -.55, .8}.unit()

// solid is a die that's about to be drawn. half is half of how wide it is.
type solid struct {
	x, y, half float64
	turned     attitude
	body       dieBody
}

// flat is where a point on it goes on the screen, and how big something there looks.
func (s solid) flat(p point3) (x, y, size float64) {
	p = s.turned.apply(p)
	size = s.half * (1 + dieNear*p[2])
	return s.x + p[0]*size, s.y + p[1]*size, size
}

// chipped is how much is cut off each corner, along each of its 3 edges. Whoever made these did it by hand, so no 2
// are the same.
var chipped = [8]point3{
	{.36, .24, .42}, {.22, .46, .3}, {.5, .3, .24}, {.28, .36, .5}, {.26, .5, .32}, {.44, .22, .36}, {.34, .28, .26}, {.2, .42, .46},
}

// cracks are in some of its sides, from the edge in. They go between the spots.
var cracks = map[int][][2]float64{
	1: {{.3, -1}, {.42, -1}, {.3, -.66}, {.42, -.46}, {.2, -.62}},
	2: {{-1, .2}, {-1, .34}, {-.62, .26}, {-.4, .42}, {-.6, .14}},
	4: {{.08, 1}, {-.06, 1}, {-.02, .64}, {.1, .4}, {.1, .66}},
	5: {{1, -.06}, {1, .1}, {.7, .06}, {.44, -.06}, {.7, -.08}},
	6: {{-.08, -1}, {.08, -1}, {.06, -.6}, {-.06, -.34}, {-.04, -.62}},
}

// corner is one of 8, by which way it is along each axis.
func corner(at point3) (which int) {
	for i, v := range at {
		if v < 0 {
			which |= 1 << i
		}
	}
	return which
}

// cut is where a corner's edge ends, along one axis.
func cut(at point3, axis int) point3 {
	at[axis] *= 1 - chipped[corner(at)][axis]
	return at
}

// on is a place on a side, from its middle.
func (s side) on(u, v float64) (at point3) {
	for i := range at {
		at[i] = s.out[i] + s.right[i]*u + s.down[i]*v
	}
	return at
}

// edge is all the way round a side.
func (s side) edge() []point3 {
	along := func(way point3) int { return slices.IndexFunc(way[:], func(v float64) bool { return v != 0 }) }
	across, down := along(s.right), along(s.down)
	a, b, c, d := s.on(-1, -1), s.on(1, -1), s.on(1, 1), s.on(-1, 1)
	return []point3{cut(a, across), cut(b, across), cut(b, down), cut(c, down), cut(c, across), cut(d, across), cut(d, down), cut(a, down)}
}

// die draws one with its middle at x, y. edge is the colour around it.
func (p pen) die(x, y, size float64, b dieBody, turned attitude, edge color.RGBA) {
	s := solid{x, y, size * .4, turned, b}
	outside := s.outside()
	p.shape(edge, swollen(outside, size*dieRim)...)
	p.shape(ink, swollen(outside, size*dieInk)...)
	for which := range 8 {
		sign := func(bit int) float64 { return pick(which&bit != 0, -1.0, 1) }
		at := point3{sign(1), sign(2), sign(4)}
		p.facet(s, at.unit(), []point3{cut(at, 0), cut(at, 1), cut(at, 2)})
	}
	for _, face := range dieFaces {
		if p.facet(s, face.out, face.edge()) {
			p.marks(s, face, s.turned.apply(face.out).dot(lampAt) > .38)
		}
	}
}

// facet is one flat piece of it. It's false if that's facing away from you.
func (p pen) facet(s solid, out point3, edge []point3) bool {
	out = s.turned.apply(out)
	if out[2] < dieNear {
		return false
	}
	points := swollen(s.flats(edge), -s.half*dieInk)
	light := out.dot(lampAt)
	p.shape(s.body.lit(light), points...)
	// The light stops at a hard edge, like everything else that's drawn here. It's always on the side by the lamp,
	// whichever way the die's turned.
	x, y := centre(points)
	if dark := beyond(points, x+s.half*.16, y+s.half*.2, .5, .87); len(dark) > 4 {
		p.shape(s.body.lit(light-.2), dark...)
	}
	return true
}

// marks is what's cut into a side. The far edge of each cut catches the light, if there is any.
func (p pen) marks(s solid, face side, lit bool) {
	at := func(all ...[2]float64) []float64 {
		var points []point3
		for _, uv := range all {
			points = append(points, face.on(uv[0], uv[1]))
		}
		return s.flats(points)
	}
	shows := s.body.shows(face)
	if s.body.framed {
		p.inlay(at, s.body.lit(.5))
	}
	if crack := cracks[shows]; crack != nil && !s.body.framed {
		p.shape(faint(ink, .75), at(crack...)...)
	}
	p.pipsCut(at, shows, lit)
}

func (p pen) pipsCut(at func(...[2]float64) []float64, shows int, lit bool) {
	for _, pip := range pips[shows] {
		u, v, wide := pip[0]*pipApart, pip[1]*pipApart, pick(shows == 1, pipWide*1.7, pipWide)
		diamond := func(by, over float64) []float64 {
			return at([2]float64{u, v - by + over}, [2]float64{u + by*.86, v + over}, [2]float64{u, v + by + over}, [2]float64{u - by*.86, v + over})
		}
		if lit {
			p.shape(boneShine, diamond(wide, .06)...)
		}
		p.shape(pick(shows == 1, blood, ink), diamond(wide, 0)...)
	}
}

// inlay is 4 thin lines, just inside the edge of a side.
func (p pen) inlay(at func(...[2]float64) []float64, c color.RGBA) {
	const out, in = .8, .71
	for _, turn := range [4]func(u, v float64) [2]float64{
		func(u, v float64) [2]float64 { return [2]float64{u, v} }, func(u, v float64) [2]float64 { return [2]float64{-v, u} },
		func(u, v float64) [2]float64 { return [2]float64{-u, -v} }, func(u, v float64) [2]float64 { return [2]float64{v, -u} },
	} {
		p.shape(blend(c, ink, .45), at(turn(-out, -out), turn(out, -out), turn(in, -in), turn(-in, -in))...)
	}
}

func (b dieBody) shows(s side) int { return b.numbers[s.num-1] }

// lit is the colour of the die in this much light.
func (b dieBody) lit(light float64) color.RGBA {
	if !b.framed {
		return boneLit(light)
	}
	return blend(boneLit(light), blend(b.tone, ink, max(0, .55-.5*light)), .42)
}

// pips draws a number flat, for somewhere that's too small for a die.
func (p pen) pips(x, y, size float64, shows int, c color.RGBA) {
	r := size * pick(shows == 1, .23, .15)
	for _, at := range pips[max(0, min(6, shows))] {
		px, py := x+at[0]*size*.29, y+at[1]*size*.29
		p.shape(c, px, py-r, px+r*.9, py, px, py+r, px-r*.9, py)
	}
}

// boneLit is the colour of old bone in this much light. There are only a few, so it looks painted.
func boneLit(light float64) color.RGBA {
	switch {
	case light > .82:
		return boneLight
	case light > .6:
		return boneWarm
	case light > .38:
		return boneDim
	case light > .12:
		return boneDark
	}
	return boneBlack
}

func (s solid) flats(all []point3) []float64 {
	var points []float64
	for _, at := range all {
		x, y, _ := s.flat(at)
		points = append(points, x, y)
	}
	return points
}

// outside is the edge of it, from here.
func (s solid) outside() []float64 {
	var points []look.Point
	for _, face := range dieFaces {
		for _, at := range face.edge() {
			x, y, _ := s.flat(at)
			points = append(points, look.Point{x, y})
		}
	}
	return hull(points)
}

func centre(points []float64) (x, y float64) {
	n := float64(len(points) / 2)
	for i := 0; i < len(points); i += 2 {
		x, y = x+points[i]/n, y+points[i+1]/n
	}
	return x, y
}

// swollen moves each corner away from the middle, or towards it.
func swollen(points []float64, by float64) []float64 {
	x, y := centre(points)
	all := slices.Clone(points)
	for i := 0; i < len(all); i += 2 {
		dx, dy := all[i]-x, all[i+1]-y
		k := max(.4, 1+by/max(.001, math.Hypot(dx, dy)))
		all[i], all[i+1] = x+dx*k, y+dy*k
	}
	return all
}

// beyond is the part of a shape on the far side of a line. The line goes through x, y, and dx, dy points across it.
func beyond(points []float64, x, y, dx, dy float64) []float64 {
	var part []float64
	n := len(points)
	for i := 0; i < n; i += 2 {
		ax, ay, bx, by := points[i], points[i+1], points[(i+2)%n], points[(i+3)%n]
		a, b := (ax-x)*dx+(ay-y)*dy, (bx-x)*dx+(by-y)*dy
		if a >= 0 {
			part = append(part, ax, ay)
		}
		if a*b < 0 {
			t := a / (a - b)
			part = append(part, ax+(bx-ax)*t, ay+(by-ay)*t)
		}
	}
	return part
}

// hull is the points on the outside, in order, as x and y after x and y.
func hull(points []look.Point) []float64 {
	slices.SortFunc(points, func(a, b look.Point) int { return cmp.Or(cmp.Compare(a[0], b[0]), cmp.Compare(a[1], b[1])) })
	half := func(all []look.Point) []look.Point {
		var edge []look.Point
		for _, at := range all {
			for len(edge) > 1 && turn(edge[len(edge)-2], edge[len(edge)-1], at) <= straight {
				edge = edge[:len(edge)-1]
			}
			edge = append(edge, at)
		}
		return edge[:len(edge)-1]
	}
	over := half(points)
	slices.Reverse(points)
	var flat []float64
	for _, at := range slices.Concat(over, half(points)) {
		flat = append(flat, at[0], at[1])
	}
	return flat
}
