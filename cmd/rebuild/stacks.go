package main

import (
	"fmt"
	"image/color"
	"strings"

	"knifedrop/engine"
	"knifedrop/look"
)

// The top and any Lantern reveal share the same centre on the table.
func stackX(i int) float64 { return 960 + 554*float64(i-1) }

func (a *screens) table(p pen) {
	a.backdrop(p, "stacks/table", 0)
	for i, r := range a.view.Stacks {
		x := stackX(i)
		if !a.lifting(i) {
			p.box(x-202, 102, 107, 2, ridge)
			p.box(x+95, 102, 107, 2, ridge)
			p.write(bold, 36, x, 103, bone, middle, fmt.Sprintf("Stack %d", i+1))
		}
		a.pile(p, x, i, r)
	}
	if a.motion != nil {
		a.moveCard(p)
	}
	a.hud(p)
	a.belt(p)
}

// The Hook pulls the incoming card from behind the previous top. Draw
// that top in place until the moving card covers it.
func (a *screens) pile(p pen, x float64, i int, r engine.Room) {
	if a.moving(i) && a.motion.kind == pullForward {
		r = a.motion.previous
	}
	if r.ID == 0 {
		p.write(label, 31, x, 500, fog, middle, "Empty")
		return
	}
	a.area("enter", r.ID, x-250, 146, 500, 666)
	q := p.to(x-250, 146)
	q.backs(r.Count)
	a.room(q, r, false)
	if !a.moving(i) {
		a.roomControls(p, x, i, r)
	}
}

func (a *screens) hud(p pen) {
	v := a.view
	a.area("deck", 0, 1711, 0, 118, 62)
	p.box(0, 0, wide, 61, faint(ink, .72))
	p.symbol("card", 52, 31, 32, bone)
	p.write(bold, 29, 86, 31, bone, left, fmt.Sprintf("%s   ·   %d / %d", v.Chapter, v.Phase, v.Phases))
	if v.MaxThreat > 0 {
		p.fitted(label, 25, 525, 31, 372, candle, middle, fmt.Sprintf("Threat %d/%d   ·   %s", v.Threat, v.MaxThreat, engine.Count(v.Coins, "coin")))
	}
	p.fitted(label, 27, 960, 31, 436, candle, middle, a.objective())
	if a.available("upgrade") {
		a.link(p, "deck", 0, 1334, 31, 277, fmt.Sprintf("Upgrade   ·   %d", v.Upgrades))
	}
	p.symbol("heart", 1540, 32, 35, rose)
	p.write(bold, 30, 1570, 31, cream, left, fmt.Sprintf("%d/%d", v.HP, v.MaxHP))
	p.symbol("card", 1760, 32, 27, bone)
	p.write(label, 30, 1784, 31, bone, left, fmt.Sprint(len(v.Deck)))
}

func (a *screens) objective() string {
	v := a.view
	if v.Combat != nil {
		return fmt.Sprintf("%s   ·   Turn %d", v.Active.Name, v.Combat.Turn)
	}
	if v.Decision != engine.Table {
		return v.Active.Name
	}
	for i, r := range v.Stacks {
		if !a.moving(i) && (r.Kind == "portal" || r.Kind == "boss") {
			return fmt.Sprintf("%s   ·   Stack %d", r.Name, i+1)
		}
	}
	return pick(v.Phase < v.Phases, "Find the portal", "Find the boss")
}

type roomStyle struct {
	edge, ribbon           color.RGBA
	background, icon, verb string
}

var styles = map[string]roomStyle{
	"shop":    {coinGood, shopRibbon, "treasure", "vault", "Browse"},
	"smith":   {candle, shopRibbon, "treasure", "items", "Visit forge"},
	"bargain": {rose, eventRibbon, "event", "threat", "See terms"},
	"fight":   {rose, fightRibbon, "fight", "damage", "Fight"},
	"boss":    {stackPurple, eliteRibbon, "elite", "elite", "Face boss"},
	"chest":   {aqua, prizeRibbon, "treasure", "vault", "Open"},
	"portal":  {stackPurple, eliteRibbon, "elite", "then", "Enter portal"},
	"camp":    {candle, shopRibbon, "event", "camp", "Visit camp"},
	"event":   {coinGood, eventRibbon, "event", "unknown", "Inspect"},
}

// A peek shows the same public face without offering a room action.
func (a *screens) room(p pen, c engine.Room, preview bool) {
	tone := styles[c.Kind]
	z := a.under()
	hot := a.panel == "" && z.kind == "enter" && z.id == c.ID
	edge := pick(hot, cream, tone.edge)
	p.notched(-5, -5, 510, 676, 25, ink)
	p.notched(0, 0, 500, 666, 20, edge)
	p.notched(4, 4, 492, 658, 17, stackInk)
	a.roomArt(p.to(10, 10).portrait(480, 360), c, tone)
	p.notched(23, 24, 174, 51, 8, faint(ink, .92))
	p.symbol(tone.icon, 52, 50, 32, tone.edge)
	p.fitted(label, 23, 80, 50, 103, tone.edge, left, strings.ToUpper(c.Kind))
	p.box(10, 370, 480, 78, tone.ribbon)
	p.box(10, 370, 480, 2, tone.edge)
	p.box(10, 447, 480, 2, tone.edge)
	p.fitted(bold, 41, 250, 408, 416, cream, middle, c.Name)
	p.diamond(36, 410, 7, tone.edge)
	p.diamond(464, 410, 7, tone.edge)
	p.fittedParagraph(27, 250, 466, 442, 65, cream, c.Text)
	p.fitted(label, 26, 250, 547, 434, candle, middle, roomDetail(c))
	if preview {
		p.notched(21, 582, 458, 64, 13, trayFloor)
		p.picture(a.kit.picture("stacks/gear/lantern"), 45, 581, 64, 64)
		p.fitted(label, 29, 280, 612, 355, candle, middle, "Click to put back")
		return
	}
	p.stackAction(tone.verb, tone.ribbon, cream, tone.icon, hot)
}

func (a *screens) roomArt(p pen, c engine.Room, t roomStyle) {
	p.picture(a.kit.picture("stacks/back/"+t.background), 0, 0, 480, 360)
	for i, id := range c.Team {
		who := a.kit.puppet(id)
		x := 240 + (float64(i)-float64(len(c.Team)-1)/2)*418/float64(len(c.Team))
		h := min(360*look.Tall/max(who.Head(), 250.), 445.)
		p.puppet(who, a.breathing(id, i), x, 392, h)
	}
	if len(c.Team) > 0 {
		return
	}
	if c.Kind == "portal" {
		p.picture(a.kit.picture("doors/"+a.view.Hall), 44, 8, 392, 514)
		return
	}
	if c.Kind == "camp" {
		a.fire(p, 240, 213, .77)
		return
	}
	if c.Kind == "bargain" || c.Kind == "event" {
		p.picture(a.kit.picture("stops/echo"), 39, 42, 402, 302)
		return
	}
	a.stockArt(p, c, t)
}
func (a *screens) stockArt(p pen, c engine.Room, t roomStyle) {
	if c.Kind == "smith" {
		p.symbol(t.icon, 240, 190, 192, candle)
		return
	}
	key := pick(c.Kind == "shop", "merchant", c.Kind)
	if img := a.kit.picture("stacks/" + key); img != nil {
		p.picture(img, 0, 0, 480, 360)
		return
	}
	p.symbol(t.icon, 240, 200, 180, cream)
}

// Tilt only the backs. The upright face stays aligned with its hit zones.
func (p pen) backs(n int) {
	for i := min(n-1, 3); i > 0; i-- {
		j := float64(i)
		q := p.to(250, 333+12*j).turned(pick(i%2 == 0, -3., 2.)).to(-250, -333)
		q.notched(-5, -5, 510, 676, 28, ink)
		q.notched(0, 0, 500, 666, 24, ridge)
		q.notched(3, 3, 494, 660, 21, trayFloor)
		q.notched(10, 10, 480, 646, 17, boneBlack)
		q.notched(13, 13, 474, 640, 14, cardFace)
		for k := -2; k <= 2; k++ {
			q.diamond(250+float64(k)*42, 638, 9, boneBlack)
		}
	}
}

func (p pen) stackAction(name string, bg, fg color.RGBA, sign string, lit bool) {
	line := min(348., p.kit.width(bold, 34, name))
	if lit {
		p.notched(18, 579, 464, 70, 15, cream)
	}
	p.notched(21, 582, 458, 64, 13, bg)
	p.symbol(sign, 250-line/2-20, 614, 33, fg)
	p.fitted(bold, 34, 250+24, 612, line, fg, middle, name)
}
