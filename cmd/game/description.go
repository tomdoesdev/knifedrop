package main

import (
	"strings"

	"knifedrop/sim"
)

// inlineWord is the smallest unit that can wrap. A number stays beside
// its icon, even when the card is small or the number includes several hits.
type inlineWord struct {
	sim.Span
	width, gap float64
}

type textLine struct {
	words []inlineWord
	width float64
}

type descriptionLines struct {
	lines []textLine
	size  float64
	room  float64
}

func (l descriptionLines) height() float64 { return l.size * lineHigh * float64(len(l.lines)) }

// joinedWords attaches punctuation and suffixes to the preceding prose.
// A placeholder can end halfway through a sentence or immediately before a period.
func joinedWords(words sim.Description) sim.Description {
	var joined sim.Description
	for _, span := range words {
		n := len(joined)
		switch {
		case n == 0, span.Icon != "":
			joined = append(joined, span)
		case joined[n-1].Icon == "":
			joined[n-1].Text += span.Text
		default:
			// A period after an icon must never wrap onto its own line.
			if rest, end := strings.CutPrefix(span.Text, "."); end {
				span.Text = "\n" + strings.TrimLeft(rest, " \n")
			}
			joined = append(joined, span)
		}
	}
	return joined
}

// descriptionLayout measures the same runs used to paint a card and its tip.
// Explicit line breaks let authors separate a conditional effect from the hit.
func (k *kit) descriptionLayout(words sim.Description, size, room float64) descriptionLines {
	l := descriptionLines{size: size, room: room}
	if words.Custom() {
		return k.flow(words, l)
	}
	return k.compactWords(words, l)
}

func (k *kit) compactWords(words sim.Description, l descriptionLines) descriptionLines {
	start := true
	for _, span := range joinedWords(words) {
		for i, part := range strings.Split(span.Text, "\n") {
			start = start || i > 0
			for _, word := range strings.Fields(part) {
				span.Text = word
				l.add(k, span, start)
				start = false
			}
		}
	}
	return l
}

// add wraps before a word. Icons are just under cap height plus a small gap.
func (l *descriptionLines) add(k *kit, span sim.Span, start bool) {
	width := k.width(label, l.size, span.Text)
	if span.Icon != "" {
		width += l.size
	}
	if span.Boosted {
		width += 2 * bonusPad * l.size
	}
	gap := l.size * .22
	if start || l.lines[len(l.lines)-1].width+width+gap > l.room {
		l.lines = append(l.lines, textLine{})
		gap = 0
	}
	line := &l.lines[len(l.lines)-1]
	line.words = append(line.words, inlineWord{span, width, gap})
	line.width += width + gap
}

// caption leaves the shield point, range dots and item counters unobstructed.
// Unusually long modded descriptions stay available in full in the tooltip.
func (p pen) caption(f face) {
	l, mid := p.kit.cardLayout(f)
	p.description(l, cardWide/2, mid-l.height()/2, middle)
}

// cardLayout is shared with the readability check for every shipped card.
func (k *kit) cardLayout(f face) (descriptionLines, float64) {
	bottom := 294.0
	switch {
	case f.Frame == string(sim.Defend):
		bottom = pick(len(f.Range) > 0, 251.0, 271.0)
	case len(f.Range) > 0 || f.Calls || f.Hold > 0 || f.Uses > 0:
		bottom = 278
	}
	const top = 185.0
	return k.fitDescription(f.Words, 185, bottom-top), (top + bottom) / 2
}

// smallestType is as small as a card's text gets before the rest is left for its tip.
const smallestType = 15.0

// fitDescription uses the largest legible type that fits the frame.
func (k *kit) fitDescription(words sim.Description, room, height float64) descriptionLines {
	for size := 23.0; ; size-- {
		l := k.descriptionLayout(words, size, room)
		if l.height() <= height {
			return k.balanceLastLine(words, l)
		}
		if size <= smallestType {
			l.lines = l.lines[:int(height/(size*lineHigh))]
			l.lines[len(l.lines)-1] = k.descriptionLayout(sim.Description{{Text: "More…"}}, size, room).lines[0]
			return l
		}
	}
}

// balanceLastLine trades a little type size for one fewer line when a
// single word such as “attack” would otherwise sit alone below the rest.
func (k *kit) balanceLastLine(words sim.Description, l descriptionLines) descriptionLines {
	n := len(l.lines)
	if n < 2 || len(l.lines[n-1].words) != 1 {
		return l
	}
	for size := l.size - 1; size >= max(smallestType, l.size-4); size-- {
		if compact := k.descriptionLayout(words, size, l.room); len(compact.lines) < n {
			return compact
		}
	}
	return l
}

func (p pen) description(l descriptionLines, x, y float64, a align) {
	for i, line := range l.lines {
		mid := y + (float64(i)+.5)*lineHigh*l.size
		// An unbroken run can contain several adjacent icons or a long
		// fallback. Fit them together so punctuation remains attached.
		row, room := p, l.room
		if line.width > room {
			row = p.to(x, mid).sized(room/line.width).to(-x, -mid)
			room = line.width
		}
		at := x - line.width*float64(a)/2
		for _, word := range line.words {
			at += word.gap
			row.inline(word, at, mid, l.size, room)
			at += word.width
		}
	}
}

// A tinted backing separates purple bonuses from plain threat symbols
// and keeps the distinction visible even with the colour turned down.
const bonusPad = .16

// inline keeps the original symbol shape when highlighting a bonus.
func (p pen) inline(w inlineWord, x, y, size, room float64) {
	if w.Image != "" {
		p.inlineImage(w, x, y, size)
		return
	}
	if w.Icon == "" {
		p.fitted(label, size, x, y, room, cardWords, left, w.Text)
		return
	}
	c := p.kit.colour(w.Icon, onDark)
	if w.Boosted {
		p.notched(x, y-size*.55, w.width, size*1.1, size*.18, cardBoost)
		c = p.kit.colour(sim.SignBonusCard, onDark)
		x += bonusPad * size
		w.width -= 2 * bonusPad * size
	}
	p.write(label, size, x, y, c, left, w.Text)
	p.symbol(w.Icon, x+w.width-size*.45, y, pick(w.Icon == sim.SignBonusCard, 1.0, .86)*size, c)
}
