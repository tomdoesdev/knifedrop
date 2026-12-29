package main

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"knifedrop/sim"
)

// A word can cross several spans: "({icon})," has no legal break inside.
// Measure the pieces as a group before deciding which line receives them.
type wordFlow struct {
	descriptionLines
	parts []inlineWord
	gap   float64
	start bool
}

func (k *kit) flow(words sim.Description, l descriptionLines) descriptionLines {
	f := wordFlow{descriptionLines: l, start: true}
	for _, span := range words {
		switch {
		case span.Image != "":
			f.parts = append(f.parts, inlineWord{Span: span, width: l.size})
		case span.Icon != "":
			width := k.width(label, l.size, span.Text) + l.size
			if span.Boosted {
				width += 2 * bonusPad * l.size
			}
			f.parts = append(f.parts, inlineWord{Span: span, width: width})
		default:
			f.prose(k, span.Text)
		}
	}
	f.flush()
	return f.descriptionLines
}

func (f *wordFlow) prose(k *kit, text string) {
	start := 0
	for i, r := range text {
		if unicode.IsSpace(r) {
			f.appendText(k, text[start:i])
			f.space(r)
			_, n := utf8.DecodeRuneInString(text[i:])
			start = i + n
		}
	}
	f.appendText(k, text[start:])
}

func (f *wordFlow) appendText(k *kit, text string) {
	if text != "" {
		f.parts = append(f.parts, inlineWord{Span: sim.Span{Text: text}, width: k.width(label, f.size, text)})
	}
}

func (f *wordFlow) space(c rune) {
	f.flush()
	if c == '\n' {
		if f.start {
			f.lines = append(f.lines, textLine{})
		}
		f.gap, f.start = 0, true
	} else {
		f.gap += f.size * .22
	}
}

func (f *wordFlow) flush() {
	if len(f.parts) == 0 {
		return
	}
	var width float64
	for _, w := range f.parts {
		width += w.width
	}
	if f.start || f.lines[len(f.lines)-1].width+width+f.gap > f.room {
		f.lines = append(f.lines, textLine{})
		if !f.start {
			f.gap = 0
		}
	}
	line := &f.lines[len(f.lines)-1]
	f.parts[0].gap = f.gap
	line.words = append(line.words, f.parts...)
	line.width += width + f.gap
	f.parts, f.start, f.gap = f.parts[:0], false, 0
}

// Symbols use the same palette as built-ins. Full-colour images retain
// their aspect ratio and alpha inside a one-em square at any card scale.
func (p pen) inlineImage(w inlineWord, x, y, size float64) {
	img := p.kit.picture(w.Image)
	if img == nil {
		p.fitted(label, size, x, y, w.width, cardWords, left, w.Text)
		return
	}
	if name, ok := strings.CutPrefix(w.Image, "symbols/"); ok {
		p.symbol(name, x+size/2, y, .86*size, p.kit.colour(name, onDark))
		return
	}
	b := img.Bounds()
	scale := size / float64(max(b.Dx(), b.Dy()))
	iw, ih := float64(b.Dx())*scale, float64(b.Dy())*scale
	p.picture(img, x+(size-iw)/2, y-ih/2, iw, ih)
}
