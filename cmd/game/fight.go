package main

import (
	"fmt"
	"image/color"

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
	rows := a.countdownRows()
	// Keep the cord left of the countdown diamonds and the lamp below
	// the active row, even as a taller window spreads the rows apart.
	a.lamplight(p, 72, rows[0]+78, .68)
	tints, urgency := a.guideTints(rows)
	p.drawGuides(rows, tints)
	for i, y := range rows[1:] {
		for d := range i + 1 {
			p.diamond(150-float64(d)*20, y, 7, aqua)
		}
	}
	p.faded(urgency).write(bold, 42, 146, rows[0], red, middle, "!")
	a.combatHeader(p)
	a.paymentAreas()
	a.foeAreas(a.view.Combat.Foes)
	turn := a.projection()
	a.field(p, &turn)
	a.hand(p)
	a.aimLine(p)
	a.tray(p, turn.lethalEnd())
	a.hint(p)
	a.dragged(p)
}

// All rows share a dotted pattern. The red dots and exclamation mark
// fade together so the current turn remains distinct even when empty.
func (a *screens) guideTints(rows [4]float64) (tints [4]color.RGBA, urgency float64) {
	urgency = .3 + .7*a.waiting(rows[0])
	tints[0] = faint(blood, .85*urgency)
	for i, y := range rows[1:] {
		tints[i+1] = blend(faint(bone, .17), faint(white, .5), a.waiting(y))
	}
	return tints, urgency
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

// Ending now and playing a card first answer different questions. Resolve
// both after registering targets so every part of the frame agrees.
type turnPreview struct {
	end, after engine.Forecast
	playing    bool
}

// Held dice and the End turn button both need the actual end of this
// turn, regardless of which card the pointer is passing over.
func (a *screens) endForecast() (engine.Forecast, bool) {
	if a.until != 0 {
		return engine.Forecast{}, false
	}
	end, ok := a.action("end", 0)
	if !ok {
		return engine.Forecast{}, false
	}
	return a.forecast(end), true
}

func (a *screens) projection() turnPreview {
	base, ok := a.endForecast()
	if !ok {
		return turnPreview{}
	}
	if c, ok := a.considered(); ok {
		return turnPreview{end: base, after: a.forecast(c), playing: c.Action == "play" || c.Action == "charge" || c.Action == "ability"}
	}
	return turnPreview{end: base, after: base}
}

// The button commits the unmodified turn. A possible death behind an
// unseen choice deserves a question mark in the forecast, not a skull here.
func (t *turnPreview) lethalEnd() bool {
	return t.end.Lethal && !t.end.Uncertain && !t.end.Open
}

// A play can remove a threat or remove the actor that would have stopped
// it. Use the forecast for the proposed play instead of combining timelines.
func (t *turnPreview) fadedMove(e engine.Enemy) bool {
	if !t.playing {
		return e.Stopped
	}
	return !t.after.UnknownTarget && t.after.Foe(e.ID).Cancelled
}

func (a *screens) field(p pen, turn *turnPreview) {
	b := a.view.Combat
	hover := a.inspectField(b.Foes, turn)
	a.lightActors(p, hover)
	p.actor(a.people[0], 488+a.fieldDrop(), 207+a.artHeight()*.95, a.now)
	a.heroHealth(p, turn.after, b)
	if len(b.Auras) > 0 {
		a.area("hero", 0, 210, 260+a.clockDrop(), 250, 340+a.fieldDrop()-a.clockDrop())
		p.conditions(330, 546+a.fieldDrop(), b.Auras)
	}
	a.incoming(p, turn.end, turn.after)
	for i, e := range b.Foes {
		a.enemy(p, e, turn)
		if e.HP > 0 {
			p.to(spot(i), 534+a.fieldDrop()).route(i+1, turn.after.Foe(e.ID))
		}
	}
	a.feedback(p.to(0, -161+a.fieldDrop()-a.artHeight()*.5))
	a.showInspection(p, hover)
}

// FoeAreas are where you point at an enemy, which is wherever it stands.
func (a *screens) foeAreas(foes []engine.Enemy) {
	for _, e := range foes {
		if who := a.people[e.ID]; who != nil && e.HP > 0 {
			a.area("foe", e.ID, who.x-100, 65, 200, 483+a.fieldDrop())
			if len(guardsFor(foes, e.ID)) > 0 {
				a.area("guarded", e.ID, who.x-25, a.statusY()-guardHalf, 50, 2*guardHalf)
			}
		}
	}
}

// A fully blocked hit clears the whole marker, including the old amount
// while aiming. A hidden outcome still needs a warning, even at zero.
func (a *screens) incoming(p pen, base, then engine.Forecast) {
	y := a.countdownRows()[0]
	switch {
	case a.until != 0:
		return
	case then.Uncertain || then.Open && then.Incoming == 0:
		p.rimmed(5, func(q pen) { q.write(bold, 54, 330, y, candle, middle, "?") })
		return
	case then.Incoming == 0:
		return
	}
	p.outlook(330, y, then)
	if base.Incoming != 0 && base.Incoming != then.Incoming {
		was := fmt.Sprint(base.Incoming)
		p.rimmed(3.75, func(q pen) {
			q.write(bold, 32, 233, y+1, fog, middle, was)
			q.box(206, y-2, 54, 4, fog)
		})
	}
	if then.Open {
		p.rimmed(3.75, func(q pen) {
			q.symbol("die", 417, y, 34, candle)
			q.write(bold, 30, 445, y, candle, middle, "?")
		})
	}
}

// Outlook is your health after the next turn. It can go up as well as down.
func (p pen) outlook(x, y float64, f engine.Forecast) {
	if f.Incoming < 0 {
		p.intent(x, y, green, fmt.Sprint(-f.Incoming), "heal")
		return
	}
	p.intent(x, y, harm(f.Incoming), fmt.Sprint(f.Incoming), pick(f.Lethal, "death", "damage"))
}

func (a *screens) enemy(p pen, e engine.Enemy, turn *turnPreview) {
	who := a.people[e.ID]
	if who == nil {
		return
	}
	x := who.x
	p.actor(who, 488+a.fieldDrop(), 216+a.artHeight(), a.now)
	if e.HP == 0 {
		return
	}
	if e.Intent != "" {
		p.faded(pick(turn.fadedMove(e), .45, 1)).moveMarker(x, a.timeline(e), e)
	}
	p.to(0, a.fieldDrop()).foeHealth(x, e, turn.after)
	p.dot(x, 536+a.fieldDrop(), pick(a.canAim(), 14., 8.), pick(a.canAim(), violet, fog))
	p.dot(x, 536+a.fieldDrop(), 5, rankFloor)
	a.enemyStatuses(p, x, e, turn.after)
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
	q := p.to(x-68, foeBarY)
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

const barHeight = 22.
const foeBarY = 495.

// Paint remaining health, the predicted loss and existing wounds as
// separate intervals. All three share the same maximum-health scale.
func (p pen) health(w float64, hp, total, loss int, tint color.RGBA) {
	unit := w / float64(total)
	lost := min(hp, max(0, loss))
	left := unit * float64(hp-lost)
	p.box(-3, -3, w+6, barHeight+6, ink)
	p.box(0, 0, w, barHeight, healthLost)
	p.gradientBox(left, barHeight, blend(tint, cream, .22), blend(tint, ink, .25))
	if lost > 0 {
		p.box(left, 0, unit*float64(lost), barHeight, healthRisk)
	}
	p.healthTicks(w)
}

// Ten equal sections measure a share of maximum health on every actor.
// Keep the lower half continuous and draw the nine strokes as one mesh.
func (p pen) healthTicks(w float64) {
	m := p.blank(faint(ink, .72))
	for i := 1; i < 10; i++ {
		x := w * float64(i) / 10
		p.kit.outline = p.outlined(p.kit.outline, []float64{x - 1, 0, x + 1, 0, x + 1, barHeight / 2, x - 1, barHeight / 2})
		p.kit.outline.into(m)
	}
	p.fill(m)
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
	p.aimArrow(a.fan.at[a.aim.card].x, raisedY+a.extra-29, x, y)
}
