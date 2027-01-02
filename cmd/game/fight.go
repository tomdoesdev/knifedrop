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
		p.box(170, y-1.5, 1710, 3, faint(white, .7*a.waiting(y)))
		for d := range i + 1 {
			p.diamond(150-float64(d)*20, y, 7, aqua)
		}
	}
	now := p.faded(.3 + .7*a.waiting(rows[0]))
	now.box(170, rows[0]-2, 1710, 4, faint(blood, .85))
	now.write(bold, 42, 146, rows[0], red, middle, "!")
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
	a.nextTurn(p)
	a.belongings(p)
}

// Your dice and your deck are in the same place on the table and in a fight.
func (a *screens) belongings(p pen) {
	a.area("dice", 0, 1611, 0, 88, 62)
	p.symbol("die", 1655, 32, 30, pick(a.under().kind == "dice", lamp, bone))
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

func (a *screens) field(p pen) {
	b := a.view.Combat
	a.foeAreas(b.Foes)
	base, then := a.projection()
	p.actor(a.people[0], 488+a.fieldDrop(), 207+a.artHeight()*.95, a.now)
	a.heroHealth(p, then, b)
	if len(b.Auras) > 0 {
		a.area("hero", 0, 210, 260+a.clockDrop(), 250, 340+a.fieldDrop()-a.clockDrop())
		p.conditions(330, 546+a.fieldDrop(), b.Auras)
	}
	a.incoming(p, base, then)
	for i, e := range b.Foes {
		a.enemy(p, e, then)
		if e.HP > 0 {
			p.to(spot(i), 534+a.fieldDrop()).route(i+1, then.Foe(e.ID))
		}
	}
	a.links(p, b.Foes, then)
	a.feedback(p.to(0, -161+a.fieldDrop()-a.artHeight()*.5))
	if a.until == 0 && a.panel == "" {
		a.inspectEnemy(p, b.Foes, then)
		a.inspectHero(p, b.Auras)
		a.explainCard(p)
	}
}

// FoeAreas are where you point at an enemy, which is wherever it stands.
func (a *screens) foeAreas(foes []engine.Enemy) {
	for _, e := range foes {
		if who := a.people[e.ID]; who != nil && e.HP > 0 {
			a.area("foe", e.ID, who.x-100, 65, 200, 483+a.fieldDrop())
		}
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
	p.outlook(330, a.countdownRows()[0], then)
	if base.Incoming != then.Incoming {
		p.write(bold, 32, 233, a.countdownRows()[0]+1, fog, middle, fmt.Sprint(base.Incoming))
		p.box(206, a.countdownRows()[0]-2, 54, 4, fog)
	}
	// The number is right so far. Something that nobody has seen could still change it.
	if then.Open {
		p.symbol("die", 417, a.countdownRows()[0], 34, candle)
		p.write(bold, 30, 445, a.countdownRows()[0], candle, middle, "?")
	}
}

// Outlook is your health after the next turn. It can go up as well as down.
func (p pen) outlook(x, y float64, f engine.Forecast) {
	if f.Incoming < 0 {
		p.intent(x, y, green, fmt.Sprintf("+%d", -f.Incoming), "heal")
		return
	}
	p.intent(x, y, harm(f.Incoming), fmt.Sprint(f.Incoming), pick(f.Lethal, "death", "damage"))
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
	if e.Intent != "" {
		p.faded(pick(e.Stopped, .45, 1)).moveMarker(x, a.timeline(e), e)
	}
	p.to(0, a.fieldDrop()).foeHealth(x, e, f)
	p.dot(x, 536+a.fieldDrop(), pick(a.canAim(), 14., 8.), pick(a.canAim(), violet, fog))
	p.dot(x, 536+a.fieldDrop(), 5, rankFloor)
	p.conditions(x, 571+a.fieldDrop(), e.Auras)
}

// The overhead marker already gives the exact incoming total. Leave
// the end of the health bar free for the shield, even when damage gets through.
func (a *screens) heroHealth(p pen, f engine.Forecast, b *engine.Combat) {
	q := p.to(207, 495+a.fieldDrop())
	q.health(246, a.view.HP, a.view.MaxHP, pick(f.Uncertain, 0, f.Incoming), green)
	q.number(123, 11, middle, cream, fmt.Sprint(a.view.HP))
	y := 11.
	if b.Block > 0 {
		q.symbol("block", 274, y, 38, blue)
		q.number(296, y, left, blue, fmt.Sprint(b.Block))
		y -= 41
	}
	if b.Lasting > 0 {
		q.symbol("shield", 274, y, 38, candle)
		q.number(296, y, left, candle, fmt.Sprint(b.Lasting))
	}
}

// A hidden draw can obscure future incoming damage without obscuring the
// hit itself. Every enemy that the play reaches shows its own loss. What
// comes after its move is fainter, because it's too late to stop that move.
func (p pen) foeHealth(x float64, e engine.Enemy, f engine.Forecast) {
	q := p.to(x-68, 495)
	o := f.Foe(e.ID)
	q.health(136, e.HP, e.MaxHP, o.Loss, healthFoe)
	q.foeShield(e)
	if o.Kill {
		q.box(-3, -3, 142, 28, faint(ink, .72))
		q.dot(68, 11, 21, ink)
		q.symbol("death", 68, 11, 32, cream)
		return
	}
	q.number(68, 11, middle, cream, fmt.Sprint(e.HP))
	if o.Loss > 0 {
		q.number(144, 11, left, losing, fmt.Sprintf("−%d", o.Loss))
	}
	q.later(e, o)
}

func (p pen) later(e engine.Enemy, o engine.Outcome) {
	if o.Later <= 0 {
		return
	}
	hp := e.HP - o.Loss // what comes later starts from the health after the play
	w := 136 / float64(e.MaxHP)
	p.box(w*float64(hp-o.Later), 17, w*float64(o.Later), 5, candle)
	p.symbol("end_turn", 101, 39, 20, candle)
	if o.Falls {
		p.symbol("death", 126, 39, 25, candle)
		return
	}
	p.write(bold, 21, 116, 39, candle, left, fmt.Sprintf("−%d", o.Later))
}

// Both kinds sit above the bar. Beside it, they'd cover the loss of the
// enemy next door.
func (p pen) foeShield(e engine.Enemy) {
	x := 14.
	if e.Block > 0 {
		p.symbol("block", x, -23, 36, blue)
		p.number(x, -23, middle, cream, fmt.Sprint(e.Block))
		x += 40
	}
	if e.Lasting > 0 {
		p.symbol("shield", x, -23, 36, candle)
		p.number(x, -23, middle, cream, fmt.Sprint(e.Lasting))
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
	switch e.Kind {
	case "act", "plan":
		p.fitted(bold, 36, a.people[e.Source].x, 417, 330, candle, middle, engine.Happened(e)) // the last rank is near the edge
	case "aura", "cleanse":
		p.write(bold, 36, a.people[e.Target].x, 417, candle, middle, engine.Happened(e))
	case "later":
		p.write(bold, 36, a.people[0].x, 417, candle, middle, engine.Happened(e)) // the target is a die
	}
	if !painful[e.Kind] {
		return
	}
	x := a.people[e.Target].x
	p.sparks(x, 535, a.now-a.since)
	q := p.to(x, 470-(a.now-a.since)*.2)
	q.arrowed(-75, -36, 150, 72, 20, ink)
	q.write(bold, 56, -16, 0, red, middle, fmt.Sprint(e.Amount))
	q.symbol("damage", 45, 0, 47, red)
}

func (a *screens) aimLine(p pen) {
	if !a.canAim() || a.under().kind == "card" || a.under().kind == "die" {
		return
	}
	x, y := a.in.x, a.in.y
	if x == nowhere {
		return
	}
	from := a.fan.at[a.aim.card].x
	start := raisedY + a.extra - 29
	bend := math.Min(136, math.Abs(from-x)*.23)
	p.curve(from, start, x, y, bend, 14, ink)
	p.curve(from, start, x, y, bend, 7, lamp)
	q := p.to(x, y).turned(math.Atan2(y-start, x-from) * 180 / math.Pi)
	q.shape(ink, 0, 0, -54, -33, -54, 33)
	q.shape(lamp, -7, 0, -49, -24, -49, 24)
}
