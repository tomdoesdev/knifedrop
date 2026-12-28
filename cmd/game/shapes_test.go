package main

import (
	"math"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"

	"knifedrop/internal/check"
	"knifedrop/look"
)

func TestWhichShapesAreConvex(t *testing.T) {
	for name, each := range map[string]struct {
		o      outline
		way    float64
		convex bool
	}{
		"box":                {outline{{0, 0}, {10, 0}, {10, 10}, {0, 10}}, 1, true},
		"the other way":      {outline{{0, 10}, {10, 10}, {10, 0}, {0, 0}}, -1, true},
		"corner in an edge":  {outline{{0, 0}, {5, 0}, {10, 0}, {10, 10}, {0, 10}}, 1, true},
		"bends inwards":      {outline{{0, 0}, {10, 0}, {3, 3}, {0, 10}}, 1, false},
		"nothing but a line": {outline{{0, 0}, {10, 0}}, 0, true},
		"nothing":            {nil, 0, true},
	} {
		if way := each.o.way(); way != each.way || each.o.convex(way) != each.convex {
			t.Errorf("%s: got %v, %v", name, way, each.o.convex(way))
		}
	}
}

// Whichever way round it goes, a shape's edge fades from half a dot inside to half outside.
func TestShapesHaveSmoothEdges(t *testing.T) {
	checkEdges(t, outline{{10, 10}, {20, 10}, {20, 30}, {10, 30}})
	checkEdges(t, outline{{10, 30}, {20, 30}, {20, 10}, {10, 10}})
}

func checkEdges(t *testing.T, o outline) {
	t.Helper()
	m := o.mesh(ebiten.ColorScale{})
	corners, order := m.corners, m.order
	check.FatalIf(t, len(corners) != 2*len(o) || len(order) != 9*len(o)-6, "got %d corners, and %d in order", len(corners), len(order))
	for i, at := range o {
		checkCorner(t, at, corners[2*i], 1, -.5)
		checkCorner(t, at, corners[2*i+1], 0, .5)
	}
}

func checkCorner(t *testing.T, at look.Point, got ebiten.Vertex, solid float32, out float64) {
	t.Helper()
	check.ErrorIf(t, got.ColorA != solid || fromMiddle(got, at) != out, "%v should be %v solid, %v outside it, and not %v", at, solid, out, got)
}

// fromMiddle is how much further a corner is from the middle of the box, at 15, 20, than it was.
func fromMiddle(v ebiten.Vertex, was look.Point) float64 {
	return math.Abs(float64(v.DstX)-15) - math.Abs(was[0]-15)
}

func TestCornersInTheSamePlace(t *testing.T) {
	if o := (pen{}).outlined(nil, []float64{1, 1, 1, 1, 5, 1, 5, 5, 1, 1}); len(o) != 3 {
		t.Errorf("there's no edge between two corners in the same place: %v", o)
	}
}

// covers is how much of the screen a mesh fills, leaving out the edges that fade. If two of its
// triangles were on top of each other, it'd be too much.
func (m mesh) covers() float64 {
	area := 0.0
	for i := 0; i+2 < len(m.order); i += 3 {
		a, b, c := m.corners[m.order[i]], m.corners[m.order[i+1]], m.corners[m.order[i+2]]
		if a.ColorA > 0 && b.ColorA > 0 && c.ColorA > 0 {
			area += math.Abs(float64((b.DstX-a.DstX)*(c.DstY-a.DstY)-(b.DstY-a.DstY)*(c.DstX-a.DstX))) / 2
		}
	}
	return area
}

// Shapes that are drawn at once mustn't join up, even if one of them bends inwards.
func TestShapesInOneMesh(t *testing.T) {
	box := []float64{0, 0, 1000, 0, 1000, 2000, 0, 2000}
	arrow := []float64{5000, 0, 9000, 2000, 5000, 4000, 6000, 2000}
	m := mesh{}
	for _, points := range [][]float64{box, arrow, box} {
		(pen{}).outlined(nil, points).into(&m)
	}
	if got, want := m.covers(), 2*2e6+areaOf(arrow); math.Abs(got/want-1) > .01 {
		t.Errorf("they fill %.0f, and not %.0f", got, want)
	}
}

// These are big enough that half a dot off each edge hardly matters.
func TestShapesAreFilledInOnce(t *testing.T) {
	bolt := []float64{-2600, 0, 400, -1300, 400, -500, 7400, -500, 7400, 500, 400, 500, 400, 1300}
	lightning := []float64{3400, 0, -4600, 33000, -400, 32200, -3800, 69000, 5800, 26200, 1200, 27200, 7000, 0}
	for name, each := range map[string]struct {
		points []float64
		want   float64
	}{
		"box":       {[]float64{0, 0, 1000, 0, 1000, 2000, 0, 2000}, 2e6},
		"bolt":      {bolt, 3000*2600/2 + 7000*1000},
		"lightning": {lightning, areaOf(lightning)},
	} {
		if got := (pen{}).outlined(nil, each.points).mesh(ebiten.ColorScale{}).covers(); math.Abs(got/each.want-1) > .01 {
			t.Errorf("%s: it fills %.0f, and not %.0f", name, got, each.want)
		}
	}
}

func areaOf(points []float64) float64 {
	area, n := 0.0, len(points)
	for i := 0; i < n; i += 2 {
		area += points[i]*points[(i+3)%n] - points[(i+2)%n]*points[i+1]
	}
	return math.Abs(area) / 2
}

// A line's as long as it should be, as thick as it should be, and has a round end on each side.
func TestLinesHaveRoundEnds(t *testing.T) {
	const long, thick = 5000.0, 1000.0
	l := line{{0, 0}, {long / 2, 0}, {long, 0}}
	want := long*thick + math.Pi*thick*thick/4
	m := mesh{}
	l.into(&m, thick)
	if got := m.covers(); math.Abs(got/want-1) > .01 {
		t.Errorf("it fills %.0f, and not %.0f", got, want)
	}
}
