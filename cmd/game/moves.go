package main

import (
	"fmt"
	"image/color"
	"slices"
	"strings"

	"knifedrop/engine"
)

// MoveMarker is the move over an enemy. One hit is only a number. Anything
// more gets a second row, so that no part of it comes as a surprise.
func (p pen) moveMarker(x, y float64, e engine.Enemy) {
	signs := sideParts(e)
	times := hitsLabel(e)
	if e.Attack && times == "" && len(signs) == 0 {
		p.intent(x, y, harm(e.Damage), fmt.Sprint(e.Damage), "damage")
		return
	}
	row, wide := p.signsFit(times, signs)
	top, tall := y-15, 76.
	if len(row) == 0 { // only a name
		top, tall = y, 50
	}
	if e.Attack {
		p.plate(x, y, max(wide, p.amountWide(fmt.Sprint(e.Damage))), tall)
		p.amount(x, top, harm(e.Damage), fmt.Sprint(e.Damage), "damage")
	} else {
		p.plate(x, y, max(wide, min(150, p.kit.width(label, 24, e.Intent))), tall)
		p.fitted(label, 24, x, top, 150, cream, middle, e.Intent)
	}
	p.signRow(x, y+20, row)
}

// Plate is a quiet shadow behind a number. It's only as big as it has to be, so
// that it doesn't hide whoever stands behind it.
func (p pen) plate(x, y, w, h float64) {
	p.notched(x-w/2-14, y-h/2, w+28, h, 9, faint(ink, .74))
}

// Intent is one number on the timeline.
func (p pen) intent(x, y float64, tint color.RGBA, text, symbol string) {
	p.plate(x, y, p.amountWide(text), 50)
	p.amount(x, y, tint, text, symbol)
}

const amountSize, amountSymbol, amountGap = 38., 34., 7.

func (p pen) amountWide(text string) float64 {
	return p.kit.width(bold, amountSize, text) + amountGap + amountSymbol
}

// Amount is a number and what it does. The symbol has the colour, and the
// number stays pale so that it's easy to read.
func (p pen) amount(x, y float64, tint color.RGBA, text, symbol string) {
	at := x - p.amountWide(text)/2
	p.write(bold, amountSize, at, y+1, cream, left, text)
	p.symbol(symbol, x+p.amountWide(text)/2-amountSymbol/2, y+1, amountSymbol, tint)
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
			out = append(out, sign{x.Sign, signText(x, len(e.Parts) == 1), pick(x.Vain != "", fog, pick(x.Harm, red, aqua))})
		}
	}
	return out
}

// SignText keeps to what matters most when a part shares the row. The details
// have the rest.
func signText(x engine.MovePart, alone bool) string {
	switch {
	case x.Protection > 0 && alone:
		return fmt.Sprintf("Rank %d · %d%%", x.Rank, x.Protection)
	case x.Rank > 0:
		return fmt.Sprint(x.Rank)
	case x.Amount > 0:
		return fmt.Sprint(x.Amount)
	}
	return ""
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

// SignsFit is what fits in a row, and how wide that is. Dots stand for the
// rest, because a number could look like more damage.
func (p pen) signsFit(times string, signs []sign) ([]sign, float64) {
	all := slices.Clone(signs)
	if times != "" {
		all = slices.Insert(all, 0, sign{text: times, tint: cream})
	}
	row := all
	for shown := len(all) - 1; p.signsWide(row) > signRoom && shown > 0; shown-- {
		row = append(slices.Clone(all[:shown]), sign{text: "…", tint: cream})
	}
	return row, min(signRoom, p.signsWide(row))
}

// SignRow centres a row. One long label can still be too wide by itself.
func (p pen) signRow(x, y float64, row []sign) {
	wide := p.signsWide(row)
	p = p.to(x, y).sized(min(1, signRoom/max(1, wide)))
	at := -wide / 2
	for _, s := range row {
		at += p.sign(at, s) + signGap
	}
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
	p.write(bold, 21, at, 0, s.tint, left, s.text)
	return p.signWide(s)
}

// Put the move explanation on the opposite side from its owner.
func (a *screens) inspectEnemy(p pen, foes []engine.Enemy, f engine.Forecast) {
	for _, e := range foes {
		if a.under().id == e.ID {
			x := a.people[e.ID].x
			o := f.Foe(e.ID)
			a.details(p, pick(x < 1300, 1344., x-680), e.Name, 212, slices.Concat(moveDetails(e, o), traits(e))).enemyMove(e)
		}
	}
}

func (p pen) enemyMove(e engine.Enemy) {
	p.fitted(label, 27, 28, 92, 490, cream, left, engine.Intent(e)+" · "+engine.Lands(e))
	p.fitted(label, 22, 28, 179, 490, aqua, left, strings.Join(engine.Openings(e), " · "))
	p.fitted(label, 25, 28, 134, 490, candle, left, engine.Breaks(e))
}

// MoveDetails is what you're about to do, and then what the move does and gives.
func moveDetails(e engine.Enemy, o engine.Outcome) (out []detail) {
	if text := engine.DescribeOutcome(o); text != "" {
		out = append(out, detail{text, candle})
	}
	for _, line := range engine.Parts(e) {
		out = append(out, detail{line, cream})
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
