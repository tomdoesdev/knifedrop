package main

import (
	"fmt"
	"image"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"

	"knifedrop/player"
	"knifedrop/sim"
)

// Your exertion is oil in a lamp. It burns down as you play cards, and it's topped up between turns. If a card
// would use it all, you overexert, and the flame goes out.
const (
	tankX, tankY       = 58.0, 842.0 // the glass
	tankWide, tankTall = 76.0, 188.0
	perOil             = tankTall / sim.BarSize
	under              = 5.0   // how far the glass and the oil go under the frame, so there's never a gap
	besideX            = 168.0 // what's written beside it
	flameX, flameY     = tankX + tankWide/2, tankY - 31
)

// oilNow is everything the lamp shows.
type oilNow struct {
	left, then int // before and after the card you're holding
	locked     int
	over       bool
	locks      int      // how much more would lock, if it's over
	costly     bool     // it would lose you your next turn
	next       *sim.Bar // if it's known
}

func (a *combatScene) oilNow() oilNow {
	v := a.view
	o := oilNow{left: v.Left(), locked: v.Locked, over: a.wouldOverexert(), next: a.nextTurn()}
	o.then = pick(o.over, 0, max(0, o.left-a.costNow()))
	if o.over {
		o.locks, o.costly = a.overexertionCosts(o.next)
	}
	return o
}

// overexertionCosts is how much would lock, and whether you'd lose your next turn. Neither happens if you defeat
// someone. If it's known what the card does, but there's no next turn, that's because the fight would be over.
func (a *combatScene) overexertionCosts(next *sim.Bar) (locks int, costly bool) {
	v := a.view
	switch {
	case next != nil:
		return next.Locked - v.Locked, next.Winded
	case a.aftermath().Turn != nil:
		return 0, false
	}
	return v.Locks, v.CostsATurn
}

// nextTurn is your exertion next turn, after whatever you're holding. Before you aim it, it's only known if it's
// the same whoever you choose.
func (a *combatScene) nextTurn() *sim.Bar {
	c := a.considering()
	if c == nil || !c.Playable {
		next := a.view.Next()
		return &next
	}
	if a.selectedTarget() != nil {
		return a.aftermath().Next
	}
	return afterCard(*c)
}

func afterCard(c player.Card) *sim.Bar {
	if c.Targeted {
		return sameNext(c.Targets)
	}
	return c.Then.Next
}

func sameNext(targets []player.Target) *sim.Bar {
	var same *sim.Bar
	for i, t := range targets {
		if t.Then.Next == nil || i > 0 && *t.Then.Next != *same {
			return nil
		}
		same = t.Then.Next
	}
	return same
}

func (a *combatScene) lamp(p pen) {
	o := a.oilNow()
	p.box(tankX-under, tankY-under, tankWide+2*under, tankTall+2*under, glass)
	a.oil(p, o)
	for i := 1; i < sim.BarSize; i++ {
		long := pick(i == sim.BarSize/2, 24.0, 13)
		p.box(tankX+tankWide-long, oilLevel(i)-1, long, 2, faint(bone, .5))
	}
	p.picture(a.kit.picture("lamp/tank"), tankX-14, tankY-42, 104, 244)
	p.lockedOil(o.locked)
	if o.next != nil && !o.over {
		y := oilLevel(o.next.Left())
		p.shape(bone, tankX+tankWide+10, y, tankX+tankWide+21, y-7, tankX+tankWide+21, y+7)
	}
	a.flame(p, o)
	a.zone(zone{id: "lamp", x: tankX - 14, y: tankY - 80, w: 104, h: tankTall + 90, tip: a.aboutExertion, clear: a.panelEdges(), between: underHealth})
}

// oilLevel is how high up the glass this much comes.
func oilLevel(n int) float64 { return tankY + tankTall - perOil*float64(n) }

// oil is what's left. What a card would use is in stripes, and so is what dodging would use if you ended your turn.
func (a *combatScene) oil(p pen, o oilNow) {
	tilt := a.dawdle(1.4, 900)
	p.oilTo(o.left, 0, tilt, oil)
	switch dodge := min(o.left, a.view.Dodges.Cost); {
	case o.then < o.left:
		p.striped(o.left, o.then, tilt, pick(o.over, oilOver, oilGoing), pick(o.over, losing, oilLight))
	case dodge > 0 && a.considering() == nil:
		p.striped(o.left, o.left-dodge, tilt, oilGoing, blue)
	}
	if y := oilLevel(o.then) + 7; o.then > 0 {
		p.box(tankX+9, y, 8, tankY+tankTall-y-5, faint(oilLight, .5))
	}
}

// oilTo fills the glass from one level up to another. The top of it isn't quite still.
func (p pen) oilTo(n, from int, tilt float64, c color.RGBA) {
	if n > from {
		y, end := oilLevel(n), oilLevel(from)
		p.shape(c, tankX-under, y+tilt, tankX+tankWide+under, y-tilt, tankX+tankWide+under, end, tankX-under, end)
	}
}

func (p pen) striped(n, from int, tilt float64, c, stripe color.RGBA) {
	p.oilTo(n, from, tilt, c)
	y, end := oilLevel(n), oilLevel(from)
	q, tall := p.within(tankX-under, y, tankWide+2*under, end-y), end-y
	for x := tankX - under - tall; x < tankX+tankWide+under; x += 14 {
		q.shape(stripe, x+tall, y, x+tall+5.5, y, x+5.5, end, x, end)
	}
}

// within only draws inside a box.
func (p pen) within(x, y, w, h float64) pen {
	left, top := p.m.Apply(x, y)
	right, bottom := p.m.Apply(x+w, y+h)
	box := image.Rect(int(math.Round(left)), int(math.Round(top)), int(math.Round(right)), int(math.Round(bottom)))
	p.on = p.on.SubImage(box).(*ebiten.Image)
	return p
}

// lockedOil is an iron band over the part of the glass you can't use.
func (p pen) lockedOil(n int) {
	if n == 0 {
		return
	}
	const x, w = tankX - 9, tankWide + 18
	tall := perOil * float64(n)
	p.box(x, tankY-2, w, tall+4, ink)
	p.box(x+2, tankY, w-4, tall, lockIron)
	p.box(x+2, tankY, w-4, 4, lockEdge)
	for _, at := range []float64{x + 9, x + w - 9} {
		p.dot(at, tankY+tall/2+1, 3.5, ink)
	}
	p.symbol(sim.SignLocking, tankX+tankWide/2, tankY+tall/2+1, min(26, tall-4), bone)
}

// flame gets smaller as the oil goes down.
func (a *combatScene) flame(p pen, o oilNow) {
	if o.then == 0 {
		p.to(flameX, flameY).turned(a.dawdle(3, 900)).picture(a.kit.picture("lamp/smoke"), -30, -78, 60, 84)
		return
	}
	size := .62 + .5*float64(o.then)/sim.BarSize
	p.glow(flameX, flameY-24, 150*size*a.flicker(), 130*size*a.flicker(), lamp, .5)
	p.to(flameX, flameY).turned(a.dawdle(2.5, 310)).stretched(size, size*a.flicker()).picture(a.kit.picture("lamp/flame"), -36, -94, 72, 96)
}

// whatsLeft is the same in numbers, beside the lamp.
func (a *combatScene) whatsLeft(p pen) {
	o, end := a.oilNow(), a.panelEnd()-inPanel
	if o.over {
		p.fitted(bold, 27, besideX, panelY+34, end-besideX, losing, left, "You overexert")
	} else {
		p.fitted(bold, 28, besideX, panelY+34, a.canStill(p, end)-besideX, bone, left, a.view.Adventurer.Name)
	}
	a.bigNumber(p, o)
	if o.over {
		a.overexerting(p, o, (besideX+end)/2, panelY+152, end-besideX+20)
	} else {
		p.nextTurn(o.next)
	}
	a.zone(zone{id: "left", x: besideX - 8, y: panelY + 16, w: end - besideX + 8, h: 154, tip: a.aboutExertion, clear: a.panelEdges(), between: underHealth})
}

func (a *combatScene) bigNumber(p pen, o oilNow) {
	const y, low = panelY + 86, panelY + 98
	x, c := besideX, pick(o.over, losing, amber)
	if o.then != o.left {
		x += p.said(bold, 64, x, y, fog, fmt.Sprint(o.left)) + 12
		p.shape(fog, x, y-6, x+13, y+1, x, y+8)
		x += 25
	}
	x += p.said(bold, 64, x, y, c, fmt.Sprint(o.then)) + 12
	p.write(plain, 24, x, low, pick(o.over, losing, bone), left, "left")
	if o.then != o.left {
		return
	}
	end, used := a.panelEnd()-inPanel, fmt.Sprintf("%d used", a.view.Exertion)
	if o.locked == 0 {
		p.write(plain, 21, end, low, fog, right, used)
		return
	}
	p.write(plain, 21, end, low-26, fog, right, used)
	locked := fmt.Sprintf("%d locked", o.locked)
	p.write(plain, 21, end, low, fog, right, locked)
	p.symbol(sim.SignLocking, end-p.kit.width(plain, 21, locked)-14, low, 20, fog)
}

// nextTurn is nothing if the fight would be over.
func (p pen) nextTurn(next *sim.Bar) {
	if next == nil {
		return
	}
	const y = panelY + 148
	x := besideX
	x += p.said(plain, 21, x, y, fog, "Next turn ")
	x += p.said(bold, 21, x, y, bone, fmt.Sprint(next.Left()))
	x += p.said(plain, 21, x, y, fog, " left")
	if next.Locked > 0 {
		p.symbol(sim.SignLocking, x+20, y, 20, fog)
		p.write(plain, 21, x+34, y, fog, left, fmt.Sprint(next.Locked))
	}
}

// canStill is whether you can use an item or dodge this turn, beside your name. It says where it starts.
func (a *combatScene) canStill(p pen, x float64) float64 {
	const y = panelY + 34
	if a.hasItems() {
		c, n := pick(a.view.UsedItem, slate, lamp), times(pick(a.view.UsedItem, 0, 1))
		p.write(bold, 22, x, y, c, right, n)
		x -= p.kit.width(bold, 22, n) + 15
		p.symbol(sim.SignQuickly, x, y, 24, c)
		x -= 24
	}
	footing := a.view.Footing
	if footing.Describe() == "" {
		return x
	}
	c, n := slate, ""
	switch {
	case footing.Attacks > 0:
		c, n = blue, times(footing.Attacks)
	case footing.Damage > 0:
		c, n = blue, fmt.Sprint(footing.Damage)
	}
	p.write(bold, 22, x, y, c, right, n)
	x -= p.kit.width(bold, 22, n) + 15
	p.symbol(sim.SignDodged, x, y, 26, c)
	return x - 24
}

// overexerting is what going too far would do to you, instead of what you'd have next turn.
func (a *combatScene) overexerting(p pen, o oilNow, x, y, room float64) {
	type part struct{ means, says string }
	parts := []part{{sim.SignEnding, "Ends turn"}}
	if !a.considering().Item {
		parts = append([]part{{sim.SignTwice, "Twice"}}, parts...)
	}
	if o.locks > 0 {
		parts = append(parts, part{sim.SignLocking, fmt.Sprint(o.locks)})
	}
	if o.costly {
		parts = append(parts, part{sim.SignReeling, "Next turn too"})
	}
	const size, icon, gap = 18.0, 23.0, 13.0
	wide := -gap
	for _, each := range parts {
		wide += icon + p.kit.width(plain, size, each.says) + gap
	}
	p.shape(oilOver, x-room/2, y-15, x+room/2, y-17, x+room/2+5, y, x+room/2, y+16, x-room/2, y+17, x-room/2-5, y)
	by := min(1, (room-12)/wide)
	p = p.to(x, y).sized(by).to(-wide/2, 0)
	at := 0.0
	for _, each := range parts {
		p.symbol(each.means, at+icon/2-2, 0, 20, cream)
		at += icon + p.said(plain, size, at+icon, 0, cream, each.says) + gap
	}
}

// underHealth is where a tip about your exertion can go without covering anyone's health.
var underHealth = [2]float64{floor + 44, tipEnd}

// panelEdges keep what explains your exertion off your exertion.
func (a *combatScene) panelEdges() [2]float64 { return [2]float64{panelX, a.panelEnd()} }

func haveLeft(next sim.Bar) string {
	if next.Winded {
		return "You lose your next turn"
	}
	if next.Locked > 0 {
		return fmt.Sprintf("Next turn you'd have %d left, with %d locked", next.Left(), next.Locked)
	}
	return fmt.Sprintf("Next turn you'd have %d left", next.Left())
}

func (a *combatScene) aboutExertion() *tip {
	v := a.view
	t := says("Your exertion")
	t.rows = append(t.rows,
		tipRow{signs: sim.Signs{{Means: sim.SignExerting, N: v.Left()}}, text: fmt.Sprintf("You have %d left, and you've used %d. A card that costs %d or more overexerts you", v.Left(), v.Exertion, max(1, v.Left()))},
		tipRow{signs: sim.Signs{{Means: sim.SignBreathing}}, text: haveLeft(v.Next()) + ", if you ended your turn now"})
	t.line(v.Dodges.Cost > 0, fmt.Sprintf("Dodging would use %d, if you ended your turn now", v.Dodges.Cost), sim.Sign{Means: sim.SignDodged})
	t.line(v.Footing.Describe() != "", v.Footing.Describe(), sim.Sign{Means: sim.SignDodged})
	t.line(v.Locks > 0, "Exertion that locks until the fight ends, if you overexert and don't defeat an enemy", sim.Sign{Means: sim.SignOverexerts}, sim.Sign{Means: sim.SignThen}, sim.Sign{Means: sim.SignLocking, N: v.Locks})
	t.line(v.CostsATurn, "No more of your exertion can lock. If you overexert and don't defeat an enemy, you lose your next turn", sim.Sign{Means: sim.SignOverexerts}, sim.Sign{Means: sim.SignThen}, sim.Sign{Means: sim.SignReeling})
	return t
}
