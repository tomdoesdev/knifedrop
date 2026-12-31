package main

import (
	"image"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"

	"knifedrop/internal/picture"
	"knifedrop/look"
)

// The stage is always this wide. Taller windows add space to the base height.
const wide, high = 1920.0, 1080.0

// hexes is every colour that's been read. Reading one is slow, and they're used in every frame.
var hexes = map[string]color.RGBA{}

func hex(s string) color.RGBA {
	if c, ok := hexes[s]; ok {
		return c
	}
	c, err := look.Hex(s)
	if err != nil {
		panic(err) // it's a mistake in the code
	}
	hexes[s] = c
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
	shade float64 // how much darker everything is than its own colour. 1 is black
	kit   *kit
}

// Apply each local transform before its parent's so a rotation or
// stretch keeps the same anchor throughout an animation.
func (p pen) transformed(m ebiten.GeoM) pen {
	m.Concat(p.m)
	p.m = m
	return p
}

func (p pen) to(x, y float64) pen {
	var m ebiten.GeoM
	m.Translate(x, y)
	return p.transformed(m)
}

func (p pen) sized(by float64) pen { return p.stretched(by, by) }

func (p pen) stretched(x, y float64) pen {
	var m ebiten.GeoM
	m.Scale(x, y)
	return p.transformed(m)
}

func (p pen) turned(degrees float64) pen {
	var m ebiten.GeoM
	m.Rotate(degrees * math.Pi / 180)
	return p.transformed(m)
}

func (p pen) moved(at look.Place) pen {
	var m ebiten.GeoM
	m.SetElement(0, 0, at.A)
	m.SetElement(1, 0, at.B)
	m.SetElement(0, 1, at.C)
	m.SetElement(1, 1, at.D)
	m.SetElement(0, 2, at.X)
	m.SetElement(1, 2, at.Y)
	return p.transformed(m)
}

func (p pen) faded(by float64) pen {
	p.alpha *= min(1, max(0, by))
	return p
}

// shaded draws as if there's less light, but you still can't see through it.
func (p pen) shaded(by float64) pen {
	p.shade = 1 - (1-p.shade)*(1-min(1, max(0, by)))
	return p
}

// grain is how many real dots there are to one of the pen's.
func (p pen) grain() float64 {
	return math.Hypot(p.m.Element(0, 0), p.m.Element(1, 0))
}

// tallness is the same, up and down. It's only different if the pen's been stretched.
func (p pen) tallness() float64 {
	return math.Hypot(p.m.Element(0, 1), p.m.Element(1, 1))
}

func (p pen) scale(c color.RGBA) ebiten.ColorScale {
	var s ebiten.ColorScale
	s.ScaleWithColor(c)
	s.Scale(float32(1-p.shade), float32(1-p.shade), float32(1-p.shade), 1)
	s.ScaleAlpha(float32(p.alpha))
	return s
}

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
	img = p.kit.sized(img, max(w*p.grain()/float64(size.X), h*p.tallness()/float64(size.Y)))
	size = img.Bounds().Size()
	op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear, ColorScale: p.scale(c), Blend: how, DisableMipmaps: size.X < picture.Background}
	op.GeoM.Scale(w/float64(size.X), h/float64(size.Y))
	op.GeoM.Translate(x, y)
	op.GeoM.Concat(p.m)
	p.on.DrawImage(img, op)
}

func (p pen) box(x, y, w, h float64, c color.RGBA) { p.shape(c, x, y, x+w, y, x+w, y+h, x, y+h) }

// notched is a box with its corners cut off, which is what most things are written on.
func (p pen) notched(x, y, w, h, by float64, c color.RGBA) {
	points := notchPoints(x, y, w, h, by)
	p.shape(c, points[:]...)
}

// Keep the face and any lighting around its rim on exactly the same path.
func notchPoints(x, y, w, h, by float64) [16]float64 {
	r, b := x+w, y+h
	return [16]float64{x + by, y, r - by, y, r, y + by, r, b - by, r - by, b, x + by, b, x, b - by, x, y + by}
}

// arrowed is a box that comes to a point on both sides.
func (p pen) arrowed(x, y, w, h, by float64, c color.RGBA) {
	p.shape(c, x+by, y, x+w-by, y, x+w, y+h/2, x+w-by, y+h, x+by, y+h, x, y+h/2)
}

func (p pen) diamond(x, y, r float64, c color.RGBA) { p.shape(c, x, y-r, x+r, y, x, y+r, x-r, y) }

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

func pick[T any](yes bool, a, b T) T {
	if yes {
		return a
	}
	return b
}

// blend is part of the way from one colour to another.
func blend(from, to color.RGBA, by float64) color.RGBA {
	part := func(a, b uint8) uint8 { return uint8(float64(a) + (float64(b)-float64(a))*by) }
	return color.RGBA{part(from.R, to.R), part(from.G, to.G), part(from.B, to.B), part(from.A, to.A)}
}

func (p pen) symbol(means string, x, y, size float64, c color.RGBA) {
	img := p.kit.picture("symbols/" + means)
	s := size * 72 / 64
	p.tinted(img, x-s/2, y-s/2, s, s, c)
}
