package main

import (
	"fmt"
	"image/color"
	"slices"
	"strings"

	"knifedrop/engine"
)

// Keep names and explanations in the hover panel. Give effects the
// whole marker unless an attack needs the first row for its total.
func (p pen) moveMarker(x, y float64, e engine.Enemy) {
	row := p.signsFit(hitsLabel(e), sideParts(e))
	if !e.Attack {
		if len(row) == 0 {
			row = []sign{{symbol: "unknown", tint: fog}}
		}
		p.signRow(x, y, 1.75, row)
		return
	}
	if len(row) > 0 {
		p.signRow(x, y+20, 1, row)
		y -= 15
	}
	p.intent(x, y, harm(e.Damage), fmt.Sprint(e.Damage), "damage")
}

// Trace the actual glyphs and symbols so the timeline remains visible
// between them. The diagonal offsets keep the outline roughly circular.
func (p pen) rimmed(radius float64, draw func(pen)) {
	black := p.shaded(1)
	d := radius * .707
	for _, offset := range [8][2]float64{{radius, 0}, {d, d}, {0, radius}, {-d, d}, {-radius, 0}, {-d, -d}, {0, -radius}, {d, -d}} {
		draw(black.to(offset[0], offset[1]))
	}
	draw(p)
}

const amountSize, amountSymbol, amountGap = 38., 34., 7.

// The white amount carries the value and the icon carries the colour.
func (p pen) intent(x, y float64, tint color.RGBA, text, symbol string) {
	half := (p.kit.width(bold, amountSize, text) + amountGap + amountSymbol) / 2
	p.rimmed(5, func(q pen) {
		q.write(bold, amountSize, x-half, y+1, white, left, text)
		q.symbol(symbol, x+half-amountSymbol/2, y+1, amountSymbol, tint)
	})
}

func harm(damage int) color.RGBA { return pick(damage > 0, red, fog) }

// A sign stands for one part of a move, with its number or the rank that it's for.
type sign struct {
	symbol, text string
	tint         color.RGBA
}

// SideParts are the parts that the big number doesn't already count. What's
// aimed at you is red. A part for a rank where it would do nothing now is grey.
func sideParts(e engine.Enemy) (out []sign) {
	for _, x := range e.Parts {
		if len(x.Hits) == 0 {
			out = append(out, effectSign(x))
		}
	}
	return out
}

// Use the effect independently of its name. A guard gets one symbol,
// with rank, protection and duration available together on hover.
func effectSign(x engine.MovePart) sign {
	s := sign{symbol: x.Sign, tint: pick(x.Harm, red, aqua)}
	switch {
	case x.Protection > 0:
		s.symbol = "guard"
	case x.Sign == "heal":
		s.tint = green
		if x.Amount > 0 {
			s.text = fmt.Sprint(x.Amount)
		}
	case x.Rank > 0:
		s.text = fmt.Sprintf("#%d", x.Rank)
	case x.Amount > 0:
		s.text = fmt.Sprint(x.Amount)
	}
	if x.Vain != "" {
		s.tint = fog
	}
	return s
}

// HitsLabel splits a total into its hits. If they aren't all the same, the
// details list them.
func hitsLabel(e engine.Enemy) string {
	var all []int
	for _, x := range e.Parts {
		all = append(all, x.Hits...)
	}
	if len(all) < 2 {
		return ""
	}
	if slices.Min(all) != slices.Max(all) {
		return fmt.Sprintf("%d hits", len(all))
	}
	return fmt.Sprintf("%d × %d", all[0], len(all))
}

const signRoom, signSize, signGap = 152., 23., 9.

// Keep as many signs as fit. Use dots for the rest because a count
// could be mistaken for extra damage.
func (p pen) signsFit(times string, signs []sign) []sign {
	all := slices.Clone(signs)
	if times != "" {
		all = slices.Insert(all, 0, sign{text: times, tint: cream})
	}
	row := all
	for shown := len(all) - 1; p.signsWide(row) > signRoom && shown > 0; shown-- {
		row = append(slices.Clone(all[:shown]), sign{text: "…", tint: cream})
	}
	return row
}

// SignRow centres a row. One long label can still be too wide by itself.
func (p pen) signRow(x, y, scale float64, row []sign) {
	wide := p.signsWide(row)
	p = p.to(x, y).sized(min(scale, signRoom/max(1, wide)))
	p.rimmed(2.8, func(q pen) {
		at := -wide / 2
		for _, s := range row {
			at += q.sign(at, s) + signGap
		}
	})
}

func (p pen) signsWide(row []sign) float64 {
	wide := -signGap
	for _, s := range row {
		wide += p.signWide(s) + signGap
	}
	return wide
}

func (p pen) signWide(s sign) float64 {
	wide := p.kit.width(bold, 21, s.text)
	if s.symbol != "" {
		wide += signSize + pick(s.text != "", 3., 0.)
	}
	return wide
}

func (p pen) sign(x float64, s sign) float64 {
	at := x
	if s.symbol != "" {
		p.symbol(s.symbol, at+signSize/2, 0, signSize, s.tint)
		at += signSize + 3
	}
	p.write(bold, 21, at, 0, pick(s.tint == fog, fog, white), left, s.text)
	return p.signWide(s)
}

// An enemy can lose its guard without losing health or its prepared move.
// Only mention that separately when the defender survives.
func playDetails(o engine.Outcome, unknown bool) (out []detail) {
	if unknown {
		return []detail{{"Outcome unknown", candle}}
	}
	if text := engine.DescribeOutcome(o); text != "" {
		out = append(out, detail{text, candle})
	}
	if o.Releases && !o.Kill {
		out = append(out, detail{"Guard removed", candle})
	}
	return out
}

// Omit empty rows for moves with no break threshold or openings. The
// panel can then fit below a full line of enemies.
func moveDetails(e engine.Enemy) (out []detail) {
	out = append(out, detail{engine.Intent(e) + " · " + engine.Lands(e), cream})
	for _, line := range engine.Parts(e) {
		out = append(out, detail{line, cream})
	}
	if text := engine.Breaks(e); text != "" {
		out = append(out, detail{text, candle})
	}
	if text := strings.Join(engine.Openings(e), " · "); text != "" {
		out = append(out, detail{text, aqua})
	}
	return append(out, conditionDetails(e.Explains)...)
}

// Traits are what the player should know before choosing: what protects the
// enemy now, everything that it does by itself, when it changes its plan and what
// it has for a while.
func traits(e engine.Enemy) (out []detail) {
	if text := engine.Shield(e.Block, e.Lasting); text != "" {
		out = append(out, detail{text, bone})
	}
	for _, line := range slices.Concat(e.Effects, e.Plans) {
		out = append(out, detail{line, bone})
	}
	return append(out, conditionDetails(e.Auras)...)
}
