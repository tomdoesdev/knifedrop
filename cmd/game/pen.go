package main

import (
	"image"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"knifedrop/look"
)

// The screen is always this big, however big the window is. Everything's placed in these.
const wide, high = 1920.0, 1080.0

// Colours that aren't about anything. The ones with a meaning are in assets/look/look.json.
var (
	ink    = hex("#120d1d")
	stone  = hex("#2f2850")
	slate  = hex("#4a4579")
	fog    = hex("#7f7cb3")
	bone   = hex("#f4e8cf")
	lamp   = hex("#ffb445")
	pale   = hex("#ffe0a0")
	blood  = hex("#d5301f")
	red    = hex("#ff5a45")
	rose   = hex("#ff9385")
	blue   = hex("#58aefc")
	green  = hex("#6fd673")
	violet = hex("#d96bf5")
	plum   = hex("#7b2f97")
	dusk   = hex("#1e1733")
	cream  = hex("#fff6e6")
)

func hex(s string) color.RGBA {
	c, err := look.Hex(s)
	if err != nil {
		panic(err) // it's a mistake in this file
	}
	return c
}

// faint is a colour you can partly see through.
func faint(c color.RGBA, by float64) color.RGBA {
	part := func(v uint8) uint8 { return uint8(float64(v) * by) }
	return color.RGBA{part(c.R), part(c.G), part(c.B), part(c.A)}
}

// pen draws on something. Moving or turning one gives you another, and leaves the first where
// it was.
type pen struct {
	on    *ebiten.Image
	m     ebiten.GeoM
	alpha float64
	kit   *kit
}

func (p pen) to(x, y float64) pen {
	var m ebiten.GeoM
	m.Translate(x, y)
	m.Concat(p.m)
	p.m = m
	return p
}

func (p pen) sized(by float64) pen { return p.stretched(by, by) }

func (p pen) stretched(x, y float64) pen {
	var m ebiten.GeoM
	m.Scale(x, y)
	m.Concat(p.m)
	p.m = m
	return p
}

func (p pen) turned(degrees float64) pen {
	var m ebiten.GeoM
	m.Rotate(degrees * math.Pi / 180)
	m.Concat(p.m)
	p.m = m
	return p
}

func (p pen) moved(at look.Place) pen {
	var m ebiten.GeoM
	m.SetElement(0, 0, at.A)
	m.SetElement(1, 0, at.B)
	m.SetElement(0, 1, at.C)
	m.SetElement(1, 1, at.D)
	m.SetElement(0, 2, at.X)
	m.SetElement(1, 2, at.Y)
	m.Concat(p.m)
	p.m = m
	return p
}

func (p pen) faded(by float64) pen {
	p.alpha *= min(1, max(0, by))
	return p
}

// grain is how many real dots there are to one of the pen's.
func (p pen) grain() float64 {
	return math.Hypot(p.m.Element(0, 0), p.m.Element(1, 0))
}

func (p pen) scale(c color.RGBA) ebiten.ColorScale {
	var s ebiten.ColorScale
	s.ScaleWithColor(c)
	s.ScaleAlpha(float32(p.alpha))
	return s
}

var white = color.RGBA{255, 255, 255, 255}

// picture draws one in a box, in its own colours.
func (p pen) picture(img *ebiten.Image, x, y, w, h float64) { p.tinted(img, x, y, w, h, white) }

// tinted is for pictures that are white, so they can be any colour.
func (p pen) tinted(img *ebiten.Image, x, y, w, h float64, c color.RGBA) {
	p.pasted(img, x, y, w, h, c, ebiten.BlendSourceOver)
}

func (p pen) pasted(img *ebiten.Image, x, y, w, h float64, c color.RGBA, how ebiten.Blend) {
	if img == nil || p.alpha <= 0 {
		return
	}
	size := img.Bounds().Size()
	op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear, ColorScale: p.scale(c), Blend: how}
	op.GeoM.Scale(w/float64(size.X), h/float64(size.Y))
	op.GeoM.Translate(x, y)
	op.GeoM.Concat(p.m)
	p.on.DrawImage(img, op)
}

// shape fills in an outline, given as x and y after x and y.
func (p pen) shape(c color.RGBA, points ...float64) {
	if p.alpha <= 0 {
		return
	}
	var path vector.Path
	for i := 0; i+1 < len(points); i += 2 {
		x, y := p.m.Apply(points[i], points[i+1])
		if i == 0 {
			path.MoveTo(float32(x), float32(y))
			continue
		}
		path.LineTo(float32(x), float32(y))
	}
	path.Close()
	p.fill(&path, c)
}

func (p pen) fill(path *vector.Path, c color.RGBA) {
	vector.FillPath(p.on, path, nil, &vector.DrawPathOptions{AntiAlias: true, ColorScale: p.scale(c)})
}

func (p pen) box(x, y, w, h float64, c color.RGBA) { p.shape(c, x, y, x+w, y, x+w, y+h, x, y+h) }

// notched is a box with its corners cut off, which is what most things are written on.
func (p pen) notched(x, y, w, h, by float64, c color.RGBA) {
	r, b := x+w, y+h
	p.shape(c, x+by, y, r-by, y, r, y+by, r, b-by, r-by, b, x+by, b, x, b-by, x, y+by)
}

// arrowed is a box that comes to a point on both sides.
func (p pen) arrowed(x, y, w, h, by float64, c color.RGBA) {
	p.shape(c, x+by, y, x+w-by, y, x+w, y+h/2, x+w-by, y+h, x+by, y+h, x, y+h/2)
}

func (p pen) diamond(x, y, r float64, c color.RGBA) { p.shape(c, x, y-r, x+r, y, x, y+r, x-r, y) }

func (p pen) dot(x, y, r float64, c color.RGBA) {
	if p.alpha <= 0 {
		return
	}
	var path vector.Path
	cx, cy := p.m.Apply(x, y)
	path.Arc(float32(cx), float32(cy), float32(r*p.grain()), 0, 2*math.Pi, vector.Clockwise)
	path.Close()
	p.fill(&path, c)
}

// curve is a thick line between two points that bends on the way. The bend is how far
// sideways it leaves and arrives.
func (p pen) curve(x, y, u, v, bend, thick float64, c color.RGBA) {
	var path vector.Path
	at := func(x, y float64) (float32, float32) { a, b := p.m.Apply(x, y); return float32(a), float32(b) }
	ax, ay := at(x, y)
	bx, by := at(x+bend, y)
	cx, cy := at(u-bend, v)
	dx, dy := at(u, v)
	path.MoveTo(ax, ay)
	path.CubicTo(bx, by, cx, cy, dx, dy)
	vector.StrokePath(p.on, &path, &vector.StrokeOptions{Width: float32(thick * p.grain()), LineCap: vector.LineCapRound, LineJoin: vector.LineJoinRound}, &vector.DrawPathOptions{AntiAlias: true, ColorScale: p.scale(c)})
}

// glow is light with no edge.
func (p pen) glow(x, y, across, down float64, c color.RGBA, how float64) {
	p.pasted(p.kit.halo, x-across, y-down, across*2, down*2, faint(c, how), ebiten.BlendSourceOver)
}

// halo is a round light that fades to nothing, to be tinted.
func newHalo() *ebiten.Image {
	const size = 256
	img := image.NewRGBA(image.Rect(0, 0, size, size))
	for y := range size {
		for x := range size {
			far := math.Hypot(float64(x)-size/2+.5, float64(y)-size/2+.5) / (size / 2)
			v := uint8(255 * math.Pow(max(0, 1-far), 1.7))
			img.SetRGBA(x, y, color.RGBA{v, v, v, v})
		}
	}
	return ebiten.NewImageFromImage(img)
}
