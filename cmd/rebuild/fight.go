package main

import (
	"fmt"
	"image/color"
	"math"

	"knifedrop/engine"
)

func (a *screens) fight(p pen) {
	ground := a.fieldDrop()
	// Continue the hall’s dark floor under the controls on taller displays.
	p.box(0, 0, wide, high+a.extra, ink)
	// The background's horizontal floor line passes the actors' feet.
	// For tall windows extend the architecture instead of exposing a seam.
	top := min(0., ground-176)
	a.backdrop(p.to(0, top).stretched(1, 1+max(0., ground-176)/665), "halls/"+a.view.Hall, 8)
	a.lamplight(p, 512, 170+a.clockDrop(), .68)
	rows := a.countdownRows()
	p.drawGuides(rows[1:])
	for i, y := range rows[1:] {
		for d := range i + 1 {
			p.diamond(150-float64(d)*20, y, 7, aqua)
		}
	}
	p.box(170, rows[0]-2, 1710, 4, faint(blood, .85))
	p.symbol("end_turn", 146, rows[0], 30, red)
	a.combatHeader(p)
	a.paymentAreas()
	a.field(p)
	a.hand(p)
	a.aimLine(p)
	a.tray(p)
	a.hint(p)
	a.dragged(p)
}

// Keep run management on the board. The fight needs the chapter and
// the next roll count, which can differ from the dice still in the tray.
func (a *screens) combatHeader(p pen) {
	p.box(0, 0, wide, 61, faint(ink, .72))
	p.fitted(bold, 30, 41, 31, 680, bone, left, a.view.Chapter)
	n := a.view.Combat.NextDice
	count := fmt.Sprintf("%d %s", n, pick(n == 1, "die", "dice"))
	midpoint := (wide + a.kit.width(label, 25, "Next turn") - a.kit.width(bold, 28, count)) / 2
	p.write(label, 25, midpoint-9, 31, bone, right, "Next turn")
	p.write(bold, 28, midpoint+9, 31, candle, left, count)
	a.deckCounter(p)
}

// Exploration and combat share the same deck affordance and hitbox.
func (a *screens) deckCounter(p pen) {
	a.area("deck", 0, 1711, 0, 118, 62)
	shade := pick(a.under().kind == "deck", lamp, bone)
	p.symbol("card", 1760, 32, 27, shade)
	p.write(label, 30, 1784, 31, shade, left, fmt.Sprint(len(a.view.Deck)))
}

// Cache only for this decision. The engine returns the result for an exact
// payment and target. No preview survives a command or a restart.
func (a *screens) forecast(c engine.Command) engine.Forecast {
	if f, ok := a.forecasts[c]; ok {
		return f
	}
	f, err := a.preview(c)
	if err != nil {
		f.Uncertain = true
	}
	a.forecasts[c] = f
	return f
}

func (a *screens) projection() (engine.Forecast, engine.Forecast) {
	if a.until != 0 {
		return engine.Forecast{}, engine.Forecast{}
	}
	end, ok := a.action("end", 0)
	if !ok {
		return engine.Forecast{}, engine.Forecast{}
	}
	base := a.forecast(end)
	if c, ok := a.considered(); ok {
		f := a.forecast(c)
		return base, f
	}
	return base, base
}

func targetOutcome(f engine.Forecast, intent string) string {
	if f.UnknownTarget {
		return "Target outcome unknown"
	}
	text := fmt.Sprintf("Target loses %d health", f.Loss)
	if f.Interrupted {
		text += " · Interrupted"
	}
	if f.Delay > 0 {
		text += fmt.Sprintf(" · Delay %d", f.Delay)
	}
	if f.Kill {
		return text + "    ·    Lethal"
	}
	if f.Break {
		return text + "    ·    Break " + intent
	}
	return text
}

// Forecast through the same selection path as a click or a drag, without
// committing a partial payment or silently replacing the player's roll.
func (a *screens) considered() (engine.Command, bool) {
	z := a.under()
	if z.kind == "foe" {
		s := a.aim
		if a.held.kind == "card" {
			s = a.quick(a.held.id)
		}
		return a.payment(s, z.id)
	}
	s, ok := a.hoverPayment(z)
	if !ok {
		return engine.Command{}, false
	}
	return a.payment(s, 0)
}

// The held die or card takes priority over the previous selection when
// previewing a drag. Releasing will use exactly these two controls.
func (a *screens) paymentPair(z zone) (engine.ID, engine.ID) {
	card, roll := a.aim.card, a.aim.loose
	for _, item := range [2]zone{z, a.held} {
		switch item.kind {
		case "card":
			card = item.id
		case "die":
			roll = item.id
		}
	}
	return card, roll
}

func (a *screens) hoverPayment(z zone) (selection, bool) {
	card, roll := a.paymentPair(z)
	if card == 0 || (roll == 0 && z.kind != "card") {
		return selection{}, false
	}
	if roll == 0 {
		return a.quick(card), true
	}
	if a.enchanting() && z.kind == "die" {
		s := a.aim
		s.modify = roll
		return s, true
	}
	return a.place(card, roll, a.socketAt(card))
}

func (a *screens) field(p pen) {
	b := a.view.Combat
	for i, e := range b.Foes {
		if e.HP > 0 {
			a.area("foe", e.ID, 600+float64(i)*210, 65, 200, 483+a.fieldDrop())
		}
	}
	base, then := a.projection()
	p.actor(a.people[0], 488+a.fieldDrop(), 207+a.artHeight()*.95, a.now)
	a.heroHealth(p, then, b.Block)
	a.incoming(p, base, then)
	for _, e := range b.Foes {
		a.enemy(p, e, then)
	}
	a.links(p, b.Foes, then)
	a.feedback(p.to(0, -161+a.fieldDrop()-a.artHeight()*.5))
	if a.until == 0 && a.panel == "" {
		a.inspectEnemy(p, b.Foes, then)
	}
}

func (a *screens) incoming(p pen, base, then engine.Forecast) {
	if a.until != 0 {
		return
	}
	if then.Uncertain {
		p.write(bold, 54, 330, a.countdownRows()[0], candle, middle, "?")
		return
	}
	// Keep a fatal warning on the number it qualifies, including while aiming.
	a.intent(p, 330, a.countdownRows()[0], then.Incoming, pick(then.Lethal, "death", "damage"))
	if base.Incoming != then.Incoming {
		p.write(bold, 32, 233, a.countdownRows()[0]+1, fog, middle, fmt.Sprint(base.Incoming))
		p.box(206, a.countdownRows()[0]-2, 54, 4, fog)
	}
}

func (a *screens) enemy(p pen, e engine.Enemy, f engine.Forecast) {
	who := a.people[e.ID]
	if who == nil {
		return
	}
	x := who.x
	aimed := a.under().id == e.ID
	if aimed {
		p.glow(x, 380+a.fieldDrop()-a.artHeight()*.5, 196, 157+a.artHeight()*.5, violet, .35)
	}
	p.actor(who, 488+a.fieldDrop(), 216+a.artHeight(), a.now)
	if e.HP == 0 {
		return
	}
	y := a.timeline(e)
	a.planMarker(p, x, y, e)
	p.to(0, a.fieldDrop()).foeHealth(x, e, aimed, f)
	p.dot(x, 536+a.fieldDrop(), pick(a.canAim(), 14., 8.), pick(a.canAim(), violet, fog))
	p.dot(x, 536+a.fieldDrop(), 5, rankFloor)
}

func (a *screens) intent(p pen, x, y float64, n int, symbol string) {
	q := p.to(x, y)
	q.shape(ink, -60, -36, 60, -36, 60, 25, 0, 48, -60, 25)
	q.shape(pick(n > 0, blood, slate), -54, -30, 54, -30, 54, 20, 0, 41, -54, 20)
	q.write(bold, 45, -18, 1, cream, middle, fmt.Sprint(n))
	q.symbol(symbol, 27, 1, 44, cream)
}

// The overhead marker already gives the exact incoming total. Leave
// the end of the health bar free for the shield, even when damage gets through.
func (a *screens) heroHealth(p pen, f engine.Forecast, block int) {
	q := p.to(207, 495+a.fieldDrop())
	q.health(246, a.view.HP, a.view.MaxHP, pick(f.Uncertain, 0, f.Incoming), green)
	q.number(123, 11, middle, cream, fmt.Sprint(a.view.HP))
	if block > 0 {
		q.symbol("block", 274, 11, 38, blue)
		q.number(296, 11, left, blue, fmt.Sprint(block))
	}
}

// A hidden draw can obscure future incoming damage without obscuring the
// hit itself. Only the forecast for this particular target can mark a kill.
func (p pen) foeHealth(x float64, e engine.Enemy, aimed bool, f engine.Forecast) {
	q := p.to(x-68, 495)
	known := aimed && !f.UnknownTarget
	loss := pick(known, f.Loss, 0)
	q.health(136, e.HP, e.MaxHP, loss, healthFoe)
	if known && f.Kill {
		q.box(-3, -3, 142, 28, faint(ink, .72))
		q.dot(68, 11, 21, ink)
		q.symbol("death", 68, 11, 32, cream)
		return
	}
	q.number(68, 11, middle, cream, fmt.Sprint(e.HP))
	if loss > 0 {
		q.number(144, 11, left, losing, fmt.Sprintf("−%d", loss))
	}
}

// Hatch only the interval between remaining and current health. Existing
// wounds stay dark and the original current-health number stays readable.
func (p pen) health(w float64, hp, total, loss int, tint color.RGBA) {
	end := w * float64(hp) / float64(total)
	start := end - w*float64(min(hp, max(0, loss)))/float64(total)
	p.box(-3, -3, w+6, 28, ink)
	p.box(0, 0, w, 22, healthLost)
	p.box(0, 0, end, 22, tint)
	if end <= start {
		return
	}
	p.box(start, 0, end-start, 22, blood)
	for x := start; x+5 < end; x += 11 {
		p.shape(losing, x+5, 0, min(x+10, end), 0, x+5, 22, x, 22)
	}
}

// Contrast the small numbers against both the lit floor and the bar.
func (p pen) number(x, y float64, anchor align, c color.RGBA, s string) {
	for _, d := range [][2]float64{{-2, -2}, {-2, 2}, {2, 2}, {2, -2}} {
		p.write(bold, 25, x+d[0], y+d[1], ink, anchor, s)
	}
	p.write(bold, 25, x, y, c, anchor, s)
}

func (a *screens) feedback(p pen) {
	e := a.current
	if e.Kind == "break" {
		p.write(bold, 50, a.people[e.Target].x, 417, candle, middle, "Break!")
	}
	if e.Kind != "hit" && e.Kind != "hurt" {
		return
	}
	x := a.people[e.Target].x
	p.sparks(x, 535, a.now-a.since)
	q := p.to(x, 470-(a.now-a.since)*.2)
	q.arrowed(-75, -36, 150, 72, 20, ink)
	q.write(bold, 56, -16, 0, red, middle, fmt.Sprint(e.Amount))
	q.symbol("damage", 45, 0, 47, red)
}

func hasTargetOutcome(f engine.Forecast) bool {
	return f.Loss > 0 || f.Break || f.Interrupted || f.Delay > 0 || f.UnknownTarget
}

// Put the move explanation on the opposite side from its owner.
func (a *screens) inspectEnemy(p pen, foes []engine.Enemy, f engine.Forecast) {
	for _, e := range foes {
		if a.under().id != e.ID {
			continue
		}
		x := a.people[e.ID].x
		q := p.to(pick(x < 1300, 1344., x-680), 299+a.clockDrop())
		q.notched(0, 0, 544, 213, 16, ridge)
		q.notched(4, 4, 536, 205, 12, faint(ink, .96))
		q.fitted(bold, 32, 28, 43, 490, bone, left, e.Name)
		q.fitted(label, 27, 28, 92, 490, cream, left, planLabel(e))
		q.fitted(label, 22, 28, 179, 490, aqua, left, permissions(e))
		if hasTargetOutcome(f) {
			q.fitted(label, 25, 28, 134, 490, candle, left, targetOutcome(f, e.Intent))
		} else if e.Break > 0 {
			q.write(label, 24, 28, 134, candle, left, fmt.Sprintf("Break with %d more damage", e.Break))
		}
	}
}

func (a *screens) aimLine(p pen) {
	if !a.canAim() || a.under().kind == "card" || a.under().kind == "die" {
		return
	}
	x, y := a.in.x, a.in.y
	from := a.fan.at[a.aim.card].x
	start := raisedY + a.extra - 29
	bend := math.Min(136, math.Abs(from-x)*.23)
	p.curve(from, start, x, y, bend, 14, ink)
	p.curve(from, start, x, y, bend, 7, lamp)
	q := p.to(x, y).turned(math.Atan2(y-start, x-from) * 180 / math.Pi)
	q.shape(ink, 0, 0, -54, -33, -54, 33)
	q.shape(lamp, -7, 0, -49, -24, -49, 24)
}
