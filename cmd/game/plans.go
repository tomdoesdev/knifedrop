package main

import (
	"fmt"
	"image/color"
	"slices"
	"strings"

	"knifedrop/engine"
)

// PlanMarker is the move over an enemy. One hit is only a number. Anything
// more gets a second row, so that no part of it comes as a surprise.
func (p pen) planMarker(x, y float64, e engine.Enemy) {
	signs := sidePlans(e)
	switch times := hitsLabel(e); {
	case e.Attack && times == "" && len(signs) == 0:
		p.intent(x, y, pick(e.Damage > 0, blood, slate), fmt.Sprint(e.Damage), "damage")
	case e.Attack:
		p.plate(x, y, pick(e.Damage > 0, blood, slate))
		p.write(bold, 40, x-18, y-13, cream, middle, fmt.Sprint(e.Damage))
		p.symbol("damage", x+27, y-13, 36, cream)
		p.signRow(x, y+22, times, signs)
	default:
		p.plate(x, y, slate)
		p.fitted(label, 24, x, y-14, 150, cream, middle, e.Intent)
		p.signRow(x, y+19, "", signs)
	}
}

func (p pen) plate(x, y float64, tint color.RGBA) {
	p.notched(x-88, y-42, 176, 88, 12, ink)
	p.notched(x-82, y-36, 164, 76, 10, tint)
}

// A sign stands for one part of a move, with its number or the rank that it's for.
type sign struct {
	symbol, text string
	tint         color.RGBA
}

// SidePlans are the parts that the big number doesn't already count. What's
// aimed at you is red, or cream where the plate itself is red.
func sidePlans(e engine.Enemy) (out []sign) {
	for _, x := range e.Parts {
		if len(x.Hits) == 0 {
			out = append(out, sign{x.Sign, signText(x, len(e.Parts) == 1), pick(x.Harm, pick(e.Attack, cream, red), aqua)})
		}
	}
	return out
}

// SignText keeps to what matters most when a part shares the row. The details
// have the rest.
func signText(x engine.Plan, alone bool) string {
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

// SignRow centres what fits. Dots stand for the rest, because a number could
// look like more damage.
func (p pen) signRow(x, y float64, times string, signs []sign) {
	all := slices.Clone(signs)
	if times != "" {
		all = slices.Insert(all, 0, sign{text: times, tint: cream})
	}
	row := all
	for shown := len(all) - 1; p.signsWide(row) > signRoom && shown > 0; shown-- {
		row = append(slices.Clone(all[:shown]), sign{text: "…", tint: cream})
	}
	// One long label can still be too wide by itself.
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
			a.details(p, pick(x < 1300, 1344., x-680), e.Name, 212, slices.Concat(planDetails(e, o), traits(e))).enemyPlan(e, o)
		}
	}
}

func (p pen) enemyPlan(e engine.Enemy, o engine.Outcome) {
	p.fitted(label, 27, 28, 92, 490, cream, left, planLabel(e))
	p.fitted(label, 22, 28, 179, 490, aqua, left, strings.Join(engine.Openings(e), " · "))
	text := engine.DescribeOutcome(o)
	if text == "" {
		text = engine.Breaks(e)
	}
	p.fitted(label, 25, 28, 134, 490, candle, left, text)
}

func planLabel(e engine.Enemy) string {
	switch e.Due {
	case 0:
		return engine.Intent(e) + " · now"
	case 1:
		return engine.Intent(e) + " · this turn"
	}
	return engine.Intent(e) + fmt.Sprintf(" · in %d turns", e.Due)
}

// PlanDetails is what a move does and gives. What you're about to do takes
// the place of how to break the move, so that moves down here.
func planDetails(e engine.Enemy, o engine.Outcome) (out []detail) {
	if text := engine.Breaks(e); text != "" && engine.DescribeOutcome(o) != "" {
		out = append(out, detail{text, candle})
	}
	for _, line := range engine.Parts(e) {
		out = append(out, detail{line, cream})
	}
	return append(out, conditionDetails(e.Explains)...)
}

// Traits are what the player should know before choosing: what protects the
// enemy now, everything that it does by itself, and what it has for a while.
func traits(e engine.Enemy) (out []detail) {
	if text := engine.Shield(e.Block, e.Lasting); text != "" {
		out = append(out, detail{text, bone})
	}
	for _, line := range e.Effects {
		out = append(out, detail{line, bone})
	}
	return append(out, conditionDetails(e.Auras)...)
}
