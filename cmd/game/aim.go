package main

import (
	"math"

	"knifedrop/look"
)

// A quadratic arc lifts the arrow clear of the hand on either side.
// The final control point sets the blade's direction. End the shaft
// inside the blade on that tangent, keeping its round cap behind the tip.
func (p pen) aimArrow(x, y, tipX, tipY float64) {
	distance := math.Hypot(tipX-x, tipY-y)
	if distance < 1 {
		return
	}
	scale := min(1., distance/96)
	cx := (x + tipX) / 2
	cy := (y+tipY)/2 - min(160., math.Abs(tipX-x)*.32)
	angle := math.Atan2(tipY-cy, tipX-cx)
	sin, cos := math.Sincos(angle)
	u, v := tipX-30*scale*cos, tipY-30*scale*sin
	steps := int(min(100, 3+distance*p.grain()/10))
	path := make(line, 0, 101)
	for i := range steps + 1 {
		t := float64(i) / float64(steps)
		s := 1 - t
		dx, dy := p.m.Apply(s*s*x+2*s*t*cx+t*t*u, s*s*y+2*s*t*cy+t*t*v)
		path = append(path, look.Point{dx, dy})
	}
	p.stroke(path, 13*scale, ink)
	p.stroke(path, 7*scale, lamp)
	p.stroke(path, 2.5*scale, pale)
	p.to(tipX, tipY).turned(angle * 180 / math.Pi).sized(scale).blade()
}

// A split gold blade echoes the diamonds on the board. Its point is the
// cursor, so even small targets stay directly under the tip.
func (p pen) blade() {
	p.shape(ink, 0, 0, -57, -26, -43, 0, -57, 26)
	p.shape(lamp, -8, 0, -49, -19, -39, 0, -49, 19)
	p.shape(pale, -8, 0, -49, -19, -39, 0)
	p.diamond(-38, 0, 8, ink)
	p.diamond(-38, 0, 4, candle)
}
