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
		art, _ := badgeArt(c.MarkID)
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
	if len(lines) == 0 {
		return
	}
	if len(lines) == 1 {
		p.fitted(label, 20, x, 185, width, cream, middle, lines[0])
		return
	}
	p.fitted(label, 18, x, 173, width, cream, middle, lines[0])
	p.fitted(label, 18, x, 196, width, cream, middle, pick(len(lines) > 2, "…", lines[1]))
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
		if len(lines) > 1 {
			extra += "…"
		}
		p.fitted(label, 18, x, 202, v.span-4, cream, middle, extra)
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
	for i, line := range lines {
		size, cy := handLine(i, len(lines))
		tint := pick(i == desc.BonusLine, violet, bone)
		offset := 0.
		// Authored effects come last. Leave scripts without a known outcome unmarked.
		j := i - (len(lines) - len(c.Effects))
		if j >= 0 && j < len(c.EffectSigns) && c.EffectSigns[j] != "" {
			details.symbol(c.EffectSigns[j], 24, cy, size, candle)
			offset = size / 2
		}
		details.fitted(label, size, 110+offset, cy, detailWidth-2*offset, tint, middle, line)
	}
	if b.value == 0 {
		p.symbol(b.symbol, 64, h-35, 30, cream)
		p.write(label, 23, 131, h-35, cream, middle, b.caption)
		return
	}
	b.stat(p, 63, h-35, 36)
	p.fitted(label, 23, 158, h-35, 101, cream, middle, b.caption)
}

const detailWidth = 193.

func handLine(i, count int) (size, y float64) {
	step := min(25., 49./float64(max(1, count)))
	return min(21., step*.88), 178 + (float64(i)-float64(count-1)/2)*step
}
