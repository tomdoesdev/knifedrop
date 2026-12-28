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

// recent evicts one old entry per miss. Animated sizes and changing
// numbers must neither grow the cache forever nor flush an entire frame.
type recent[K comparable, V any] struct {
	values map[K]V
	keys   []K
	next   int
}

func (r *recent[K, V]) add(key K, value V, limit int) {
	if r.values == nil {
		r.values = make(map[K]V)
	}
	if len(r.keys) < limit {
		r.keys = append(r.keys, key)
	} else {
		delete(r.values, r.keys[r.next])
		r.keys[r.next] = key
		r.next = (r.next + 1) % limit
	}
	r.values[key] = value
}

// Layout depends on the font, actual pixel size and text. Colour,
// placement, scale and rotation remain independent on every draw.
type lettering struct {
	hand hand
	size float64
	text string
}

type printing struct {
	width, down float64
	glyphs      []text.Glyph
}

func (k *kit) lettering(h hand, size float64, s string) *printing {
	key := lettering{h, size, s}
	if line := k.prints.values[key]; line != nil {
		return line
	}
	face := &text.GoTextFace{Source: k.source(h), Size: size}
	line := &printing{width: text.AdvanceAt(s, len(s), face)}
	k.prints.add(key, line, 512)
	return line
}

func (k *kit) width(h hand, size float64, s string) float64 {
	return k.lettering(h, size, s).width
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
	line := p.kit.lettering(h, real, s)
	if line.glyphs == nil {
		// Measuring words for wrapping shouldn't rasterize any glyphs.
		face := &text.GoTextFace{Source: p.kit.source(h), Size: real}
		line.down = real*capital/2 - face.Metrics().HAscent
		line.glyphs = text.AppendGlyphs(nil, s, face, nil)
	}
	start := -line.width * float64(a) / 2
	tint := p.scale(c)
	for _, by := range pick(h == bold && c.A == 255 && p.alpha >= 1, heavy, light) {
		var m ebiten.GeoM
		m.Translate(start+by*real, line.down)
		m.Scale(size/real, size/real)
		m.Translate(x, y)
		m.Concat(p.m)
		line.draw(p.on, m, tint)
	}
}

// Reuse the engine's glyph images. Retaining their positions avoids
// shaping the same text up to three times for each bold label.
func (line *printing) draw(dst *ebiten.Image, m ebiten.GeoM, tint ebiten.ColorScale) {
	for i := range line.glyphs {
		g := &line.glyphs[i]
		if g.Image == nil {
			continue
		}
		op := ebiten.DrawImageOptions{Filter: ebiten.FilterLinear, ColorScale: tint}
		if g.Colored {
			op.ColorScale.Reset()
			op.ColorScale.ScaleAlpha(tint.A())
		}
		op.GeoM.Translate(g.X, g.Y)
		op.GeoM.Concat(m)
		dst.DrawImage(g.Image, &op)
	}
}

var light, heavy = []float64{0}, []float64{0, -.028, .028}

// engraving is words with a thick edge. They're slow to write, so they're kept.
type engraving struct {
	size, edge, grain float64
	c, around         color.RGBA
	s                 string
}

// carved is bold words with a thick edge, for on top of something busy. Their middle is at x, y.
func (p pen) carved(size, x, y, edge float64, c, around color.RGBA, s string) {
	e := engraving{size, edge, p.grain(), c, around, s}
	img := p.kit.edged.get(e, func() *ebiten.Image { return p.kit.engrave(e) }).sizes[0]
	at := img.Bounds().Size()
	u, v := p.m.Apply(x, y)
	op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear, ColorScale: p.scale(white), DisableMipmaps: true}
	op.GeoM.Translate(math.Round(u-float64(at.X)/2), math.Round(v-float64(at.Y)/2)) // on whole dots, so it's sharp
	p.on.DrawImage(img, op)
}

func (k *kit) engrave(e engraving) *ebiten.Image {
	room := 2*e.edge + e.size*.3
	w, h := (k.width(bold, e.size, e.s)+room)*e.grain, (e.size+room)*e.grain
	img := ebiten.NewImage(int(math.Ceil(w)), int(math.Ceil(h)))
	at := img.Bounds().Size()
	p := pen{on: img, alpha: 1, kit: k}.to(float64(at.X)/2, float64(at.Y)/2).sized(e.grain)
	for i := range 12 {
		sin, cos := math.Sincos(float64(i) * math.Pi / 6)
		p.write(bold, e.size, cos*e.edge, sin*e.edge, e.around, middle, e.s)
	}
	p.write(bold, e.size, 0, 0, e.c, middle, e.s)
	return img
}

type paragraphKey struct {
	lettering
	room float64
}

// Wrapped lines are shared read-only between measurement and drawing.
func (k *kit) wrap(h hand, size, room float64, s string) []string {
	key := paragraphKey{lettering{h, size, s}, room}
	if lines := k.paragraphs.values[key]; lines != nil {
		return lines
	}
	lines := k.breakLines(h, size, room, s)
	k.paragraphs.add(key, lines, 128)
	return lines
}

func (k *kit) breakLines(h hand, size, room float64, s string) []string {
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
	p.paragraph(plain, p.kit.fits(size, room, tall, s), x, y, room, c, middle, s)
}

// fittedParagraphLeft is the same, but it starts at x.
func (p pen) fittedParagraphLeft(size, x, y, room, tall float64, c color.RGBA, s string) {
	p.paragraph(plain, p.kit.fits(size, room, tall, s), x, y, room, c, left, s)
}

// fits is how big the words of a paragraph can be, for it to be no taller than this.
func (k *kit) fits(size, room, tall float64, s string) float64 {
	const smallest, step = 13, 1.24
	for size > smallest && float64(len(k.wrap(plain, size, room, s)))*size*step > tall {
		size--
	}
	return size
}
