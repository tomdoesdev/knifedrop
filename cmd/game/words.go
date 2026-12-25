package main

import (
	"image/color"
	"math"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

// Which letters to use.
type hand int

const (
	bold  hand = iota // names, numbers, and buttons
	label             // small and strong
	plain             // for reading
)

// How to line words up against a point.
type align int

const (
	left align = iota
	middle
	right
)

func (k *kit) source(h hand) *text.GoTextFaceSource {
	return []*text.GoTextFaceSource{k.title, k.small, k.words}[h]
}

// width is how much room words take up on one line.
func (k *kit) width(h hand, size float64, s string) float64 {
	return text.AdvanceAt(s, len(s), &text.GoTextFace{Source: k.source(h), Size: size})
}

// capital is how tall a capital letter is, next to its size.
const capital = .73

// write puts words with the middle of their capitals at y.
func (p pen) write(h hand, size, x, y float64, c color.RGBA, a align, s string) {
	if s == "" || p.alpha <= 0 {
		return
	}
	grain := p.grain()
	real := max(1, math.Round(size*grain*2)/2) // so that growing something doesn't need new letters for every step
	face := &text.GoTextFace{Source: p.kit.source(h), Size: real}
	op := &text.DrawOptions{}
	op.ColorScale = p.scale(c)
	op.GeoM.Translate(-text.AdvanceAt(s, len(s), face)*float64(a)/2, real*capital/2-face.Metrics().HAscent)
	op.GeoM.Scale(size/real, size/real)
	op.GeoM.Translate(x, y)
	op.GeoM.Concat(p.m)
	text.Draw(p.on, s, face, op)
	if h != bold || c.A < 255 || p.alpha < 1 {
		return
	}
	for _, by := range []float64{-1, 1} { // it's a heavy hand, so it's thickened sideways
		again := *op
		again.GeoM = ebiten.GeoM{}
		again.GeoM.Translate(-text.AdvanceAt(s, len(s), face)*float64(a)/2+by*real*.028, real*capital/2-face.Metrics().HAscent)
		again.GeoM.Scale(size/real, size/real)
		again.GeoM.Translate(x, y)
		again.GeoM.Concat(p.m)
		text.Draw(p.on, s, face, &again)
	}
}

// carved is words with a thick edge, for on top of something busy.
func (p pen) carved(h hand, size, x, y, edge float64, c, around color.RGBA, a align, s string) {
	for i := range 12 {
		sin, cos := math.Sincos(float64(i) * math.Pi / 6)
		p.write(h, size, x+cos*edge, y+sin*edge, around, a, s)
	}
	p.write(h, size, x, y, c, a, s)
}

// wrap breaks words into lines that fit.
func (k *kit) wrap(h hand, size, room float64, s string) []string {
	var lines []string
	for _, para := range strings.Split(s, "\n") {
		line := ""
		for _, word := range strings.Fields(para) {
			if longer := strings.TrimSpace(line + " " + word); line == "" || k.width(h, size, longer) <= room {
				line = longer
				continue
			}
			lines, line = append(lines, line), word
		}
		lines = append(lines, line)
	}
	return lines
}

// paragraph writes as many lines as it needs, and says how much room they took.
func (p pen) paragraph(h hand, size, x, y, room float64, c color.RGBA, a align, s string) float64 {
	step := size * 1.24
	lines := p.kit.wrap(h, size, room, s)
	for i, line := range lines {
		p.write(h, size, x, y+step*(float64(i)+.5), c, a, line)
	}
	return step * float64(len(lines))
}

// fitted is one line, made smaller if there isn't room.
func (p pen) fitted(h hand, size, x, y, room float64, c color.RGBA, a align, s string) {
	if w := p.kit.width(h, size, s); w > room {
		size *= room / w
	}
	p.write(h, size, x, y, c, a, s)
}

// fittedParagraph is one that gets smaller until it's no taller than there's room for.
func (p pen) fittedParagraph(size, x, y, room, tall float64, c color.RGBA, s string) {
	const smallest, step = 13, 1.24
	for size > smallest && float64(len(p.kit.wrap(plain, size, room, s)))*size*step > tall {
		size--
	}
	p.paragraph(plain, size, x, y, room, c, middle, s)
}
