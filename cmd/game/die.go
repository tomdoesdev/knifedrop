package main

import (
	"cmp"
	"image/color"
	"math"
	"slices"

	"knifedrop/look"
)

// A die is a solid cube with round edges. It's turned in 3 dimensions, and then each side you can see
// is drawn flat, like any other shape. x goes right, y goes down, and z comes towards you.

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

// side is one side of a die. right and down are along its edges, as you'd look at it.
type side struct {
	shows            int
	out, right, down point3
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

// atRest is a die with a number towards you.
func atRest(shows int) attitude {
	i := slices.IndexFunc(dieFaces[:], func(s side) bool { return s.shows == shows })
	s := dieFaces[max(0, i)]
	return leaning.after(attitude{s.right, s.down, s.out})
}

const (
	dieRound = .24 // how round its edges are, next to half of its size
	dieFlat  = .86 // how far across the flat part of a side goes
	dieNear  = .11 // how much bigger the near side looks
	pipApart = .47
	pipWide  = .17
)

// lampAt is where the light on dice comes from.
var lampAt = point3{-.25, -.55, .8}.unit()

// solid is a die that's about to be drawn. half is half of how wide it is.
type solid struct {
	x, y, half float64
	turned     attitude
}

// flat is where a point on it goes on the screen, and how big something there looks.
func (s solid) flat(p point3) (x, y, size float64) {
	p = s.turned.apply(p)
	size = s.half * (1 + dieNear*p[2])
	return s.x + p[0]*size, s.y + p[1]*size, size
}

// die draws one with its middle at x, y. edge is the colour around it.
func (p pen) die(x, y, size float64, turned attitude, edge color.RGBA) {
	s := solid{x, y, size * .41, turned}
	p.shape(edge, s.silhouette(size*.06)...)
	p.shape(dieEdge, s.silhouette(0)...)
	for _, face := range dieFaces {
		if out := turned.apply(face.out); out[2] > dieNear {
			p.dieSide(s, face, .22+.8*max(0, out.dot(lampAt)))
		}
	}
}

func (p pen) dieSide(s solid, face side, light float64) {
	on := func(u, v float64) (x, y float64) {
		var at point3
		for i := range at {
			at[i] = face.out[i] + face.right[i]*u + face.down[i]*v
		}
		x, y, _ = s.flat(at)
		return x, y
	}
	round := func(u, v, r float64, from, to int) []float64 {
		var points []float64
		for i := from; i <= to; i++ {
			sin, cos := math.Sincos(float64(i) * math.Pi / 8)
			px, py := on(u+r*cos, v+r*sin)
			points = append(points, px, py)
		}
		return points
	}
	const in = dieFlat - dieRound
	q := p.shaded(1 - light)
	q.shape(dieFace, slices.Concat(round(in, in, dieRound, 0, 4), round(-in, in, dieRound, 4, 8), round(-in, -in, dieRound, 8, 12), round(in, -in, dieRound, 12, 16))...)
	for _, at := range pips[face.shows] {
		wide := pick(face.shows == 1, pipWide*1.45, pipWide)
		q.shape(pick(face.shows == 1, dieOne, diePip), round(at[0]*pipApart, at[1]*pipApart, wide, 0, 15)...)
	}
}

// silhouette is the outside of it. Each corner's a ball, so this goes round all of them.
func (s solid) silhouette(more float64) []float64 {
	const in = 1 - dieRound
	points := make([]look.Point, 0, 8*16)
	for corner := range 8 {
		sign := func(bit int) float64 { return pick(corner&bit != 0, -in, in) }
		x, y, size := s.flat(point3{sign(1), sign(2), sign(4)})
		for i := range 16 {
			sin, cos := math.Sincos(float64(i) * math.Pi / 8)
			r := size*dieRound + more
			points = append(points, look.Point{x + r*cos, y + r*sin})
		}
	}
	return hull(points)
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
