package main

import (
	"fmt"
	"image"
	"image/color"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"

	"knifedrop/engine"
)

// Pair colour with a symbol so the value can be scanned without relying
// on hue. A utility card must never claim it gives zero block.
type cardBand struct {
	fill, rim       color.RGBA
	symbol, caption string
	value           int
}

func bandFor(c engine.Card) cardBand {
	switch {
	case c.Damage > 0:
		return cardBand{attackBand, attackRim, "damage", "Damage", c.Damage}
	case c.Block > 0:
		return cardBand{defenseBand, defenseRim, "block", "Block", c.Block}
	default:
		return cardBand{slate, candle, "card", "Effect", 0}
	}
}

// Ask for the card's actual text, omitting only the stat already drawn
// in the band. Editing the local copy leaves forecasts and the deck alone.
func handLines(c engine.Card) engine.CardDescription {
	if c.Damage > 0 {
		c.Damage = 0
	} else {
		c.Block = 0
	}
	return engine.DescribeCard(c)
}

// A single shape expands vertically. Changing the caption area leaves
// the illustration, type, dice and text at their natural proportions.
func (v cardPose) drawFace(p pen, c engine.Card, selected bool, paid [3]engine.Roll) {
	h := 220 + 55*v.open
	if selected {
		p.notched(-6, -6, 232, h+12, 10, lamp)
	}
	p.notched(-2, -2, 224, h+4, 7, ink)
	p.notched(0, 0, 220, h, 6, pick(selected, candle, ridge))
	p.box(4, 4, 212, h-8, ink)
	v.illustration(p, c.Art)
	artEnd := 105 + 17*v.open
	p.box(4, artEnd, 212, h-artEnd-4, ink)
	b := bandFor(c)
	p.box(4, h-67, 212, 63, b.fill)
	p.box(4, h-67, 212, 2, b.rim)
	desc := handLines(c)
	if v.open > .02 {
		v.expanded(p, c, b, desc, h, artEnd)
	} else {
		v.summary(p, c, b, desc)
	}
	v.drawSockets(p, c, paid)
}

// Crop the existing art around its centre when the next card covers it.
// The title strip masks the lower edge while the frame grows.
func (v cardPose) illustration(p pen, name string) {
	img := p.kit.picture("cards/" + name)
	if img == nil {
		return
	}
	bounds := img.Bounds()
	dx, dy := bounds.Dx(), bounds.Dy()
	left := 0
	if v.span < 190 {
		left = max(0, int(float64(dx)*(.5-(v.span+2*v.inset)/440)))
	}
	top := int(float64(dy) * .17 * (1 - .55*v.open))
	crop := image.Rect(bounds.Min.X+left, bounds.Min.Y+top, bounds.Max.X, bounds.Max.Y)
	art := img.SubImage(crop).(*ebiten.Image)
	p.picture(art, 4, 4, 212*float64(dx-left)/float64(dx), 146*float64(dy-top)/float64(dy))
}

// Make shortened names and secondary effects legible in the exposed
// strip. The entire rules text is available on the lifted copy.
func (v cardPose) summary(p pen, c engine.Card, b cardBand, desc engine.CardDescription) {
	lines := desc.Lines
	if v.span < 190 {
		v.compact(p, c, b, desc)
		return
	}
	width := min(v.span, 212-v.inset)
	x := 4 + v.inset + width/2
	p.fitted(label, 24, x, 129, width-12, cream, middle, c.Name)
	if b.value == 0 {
		p.effectSummary(lines, x, width-20)
		return
	}
	if len(lines) == 0 {
		b.stat(p, x, 185, 39)
		return
	}
	divider := 4 + v.inset + .41*width
	b.stat(p, 4+v.inset+.20*width, 185, .15*width)
	p.box(divider, 163, 1.5, 44, faint(cream, .55))
	if desc.BonusLine == 0 && len(lines) == 1 {
		art, _ := p.kit.looks.mark(c.MarkID)
		if img := p.kit.picture(art); img != nil {
			p.fitted(label, 24, divider+width*.18, 185, width*.31, cream, middle, fmt.Sprintf("+%d", c.Bonus))
			p.tinted(img, divider+width*.42-18, 167, 36, 36, cream)
			return
		}
	}
	p.effectSummary(lines, divider+.29*width, .54*width)
}

// Keep the resting hand compact even for authored cards with many lines.
func (p pen) effectSummary(lines []string, x, width float64) {
	rows := p.kit.brief(lines, width, 2)
	if len(rows) == 1 {
		p.fitted(label, 20, x, 185, width, cream, middle, rows[0])
		return
	}
	for i, row := range rows {
		p.fitted(label, 18, x, 173+23*float64(i), width, cream, middle, row)
	}
}

// Brief is the start of what a card says, in words that are still big enough
// to read. Dots show that the lifted card says more.
func (k *kit) brief(lines []string, width float64, most int) (rows []string) {
	const readable = 15
	for _, line := range lines {
		rows = append(rows, k.wrap(label, readable, width, line)...)
	}
	if len(rows) > most {
		rows = rows[:most]
		rows[most-1] += "…"
	}
	return rows
}

func (v cardPose) compact(p pen, c engine.Card, b cardBand, desc engine.CardDescription) {
	lines := desc.Lines
	x := 4 + v.inset + v.span/2
	words := strings.Fields(c.Name)
	split := (len(words) + 1) / 2
	p.fitted(label, 20, x, 118, v.span-5, cream, middle, strings.Join(words[:split], " "))
	p.fitted(label, 20, x, 141, v.span-5, cream, middle, strings.Join(words[split:], " "))
	if b.value == 0 {
		p.effectSummary(lines, x, v.span-4)
		return
	}
	b.stat(p, x, pick(len(lines) > 0, 176., 185.), min(32., v.span/2.64))
	if len(lines) > 0 {
		extra := lines[0]
		if desc.BonusLine == 0 {
			extra = fmt.Sprintf("+%d %s", c.Bonus, c.Mark)
		}
		rows := p.kit.brief(append([]string{extra}, lines[1:]...), v.span-16, 1)
		p.fitted(label, 18, x, 202, v.span-16, cream, middle, rows[0])
	}
}

// The sword points up, distinct from the downward incoming attack.
func (b cardBand) stat(p pen, x, y, size float64) {
	mark := p.to(x-size*.79, y)
	if b.symbol == "damage" {
		mark = mark.turned(-136)
	}
	mark.symbol(b.symbol, 0, 0, size, cream)
	p.write(bold, size, x+size*.49, y+1, cream, middle, fmt.Sprint(b.value))
}

// Fade in extra lines after they have room. Share their exact placement
// with the keyword hit test. Leave simple cards free of filler text.
func (v cardPose) expanded(p pen, c engine.Card, b cardBand, desc engine.CardDescription, h, artEnd float64) {
	lines := desc.Lines
	y := pick(len(lines) == 0, (h-67+artEnd)/2, artEnd+19)
	p.fitted(label, 25, 110, y, 199, cream, middle, c.Name)
	details := p.faded((v.open - .68) / .32)
	size, placed := p.kit.handText(c, desc)
	for i, line := range placed {
		tint := pick(i == desc.BonusLine, violet, bone)
		if line.sign != "" {
			details.symbol(line.sign, 110-detailWidth/2+size/2, line.y+size*rowStep*float64(len(line.rows)-1)/2, size, candle)
		}
		for j, row := range line.rows {
			details.fitted(label, size, line.x, line.y+size*rowStep*float64(j), line.room, tint, middle, row)
		}
	}
	if b.value == 0 {
		p.symbol(b.symbol, 64, h-35, 30, cream)
		p.write(label, 23, 131, h-35, cream, middle, b.caption)
		return
	}
	b.stat(p, 63, h-35, 36)
	p.fitted(label, 23, 158, h-35, 101, cream, middle, b.caption)
}

const (
	detailWidth = 193. // room for the words across a lifted card
	detailTall  = 49.  // and down it
	rowStep     = 1.14 // from one row to the next, for words of size 1
)

// A handLine is one thing that a card says, on as many rows as it needs.
type handLine struct {
	rows       []string
	sign       string
	x, y, room float64 // the middle of the first row, and its width
}

// HandText places everything a lifted card says, in the biggest words that
// fit. The drawing and the keyword hints both use it.
func (k *kit) handText(c engine.Card, desc engine.CardDescription) (size float64, out []handLine) {
	rows := 0
	for size = 21; ; size-- {
		if out, rows = k.handRows(c, desc, size); size <= 8 || float64(rows)*size*rowStep <= detailTall {
			break
		}
	}
	// So much text that even the smallest words don't fit gets smaller still.
	size = min(size, detailTall/rowStep/float64(max(1, rows)))
	y := 178 - size*rowStep*float64(rows-1)/2
	for i := range out {
		out[i].y = y
		y += size * rowStep * float64(len(out[i].rows))
	}
	return size, out
}

// HandRows breaks each line where it gets too long. Authored effects come
// last. Scripts without a known outcome have no sign. A bonus stays on one
// row, so that its mark is always the last word of it.
func (k *kit) handRows(c engine.Card, desc engine.CardDescription, size float64) (out []handLine, rows int) {
	for i, text := range desc.Lines {
		line := handLine{rows: []string{text}, x: 110, room: detailWidth}
		if j := i - (len(desc.Lines) - len(c.Effects)); j >= 0 && j < len(c.EffectSigns) && c.EffectSigns[j] != "" {
			line.sign, line.x, line.room = c.EffectSigns[j], 110+size/2, detailWidth-size
		}
		if i != desc.BonusLine {
			line.rows = k.wrap(label, size, line.room, text)
		}
		out, rows = append(out, line), rows+len(line.rows)
	}
	return out, rows
}
