package main

import (
	"fmt"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"

	"knifedrop/player"
	"knifedrop/sim"
)

// topBar is what's true all the time: how deep you are, how much the Keeper's noticed, and
// what you've got.
func (a *app) topBar(p pen) {
	v := a.view
	for i := range 6 {
		p.box(0, float64(i)*13, wide, 13, faint(ink, .8-float64(i)*.14))
	}
	if r := v.Row; r != nil {
		p.symbol(sim.SignGoingDown, 48, 32, 32, bone)
		p.write(bold, 27, 74, 31, bone, left, fmt.Sprint(r.Level))
		p.write(bold, 27, 100, 31, faint(bone, .4), left, fmt.Sprintf("/%d", r.Levels))
		a.zone(zone{id: "map", x: 24, y: 6, w: 130, h: 54, do: a.opens("map"), tip: saying(r.Name, fmt.Sprintf("Level %d of %d, round %d", r.Level, r.Levels, r.Round), "Look at the map")})
		a.dares(p, r)
	}
	a.eye(p)
	a.lessons(p)
	p.symbol("menu", 1873, 32, 30, faint(bone, pick(a.hot("menu"), 1, .75)))
	a.zone(zone{id: "menu", x: 1845, y: 6, w: 60, h: 54, do: a.opens("menu"), tip: saying("Settings")})
}

func (a *app) opens(what string) func() {
	return func() {
		a.letGo()
		a.over = pick(a.over == what, "", what)
		a.opened = a.now
	}
}

// dares is anything the ground you're fighting on dares you to do.
func (a *app) dares(p pen, r *player.Row) {
	if a.where() != "fight" {
		return
	}
	for i, c := range r.Challenges {
		x := 176 + float64(i)*92
		p.arrowed(x, 14, 82, 38, 9, ink)
		p.symbol("hill", x+25, 33, 24, bone)
		p.symbol(pick(c.Kept, sim.SignClearing, sim.SignNo), x+56, 33, 24, pick(c.Kept, green, violet))
		a.zone(zone{id: fmt.Sprintf("dare%d", i), x: x, y: 10, w: 82, h: 46, tip: saying(c.Name, c.Text, pick(c.Kept, "You're meeting this challenge so far", "You've failed this challenge"))})
	}
}

// eye is the Keeper's. It opens as threat goes up, and something changes at each mark.
func (a *app) eye(p pen) {
	const x, y, across, bar = 960.0, 30.0, 50.0, 204.0
	n := float64(a.view.Threat)
	p.box(x-bar/2-3, y+24, bar+6, 8, ink)
	p.box(x-bar/2, y+26, bar*min(1, n/sim.FullThreat), 4, violet)
	for t := sim.ThreatLevel; t < sim.FullThreat; t += sim.ThreatLevel {
		p.diamond(x-bar/2+bar*float64(t)/sim.FullThreat, y+28, 7, pick(t <= a.view.Threat, violet, hex("#7f7cb3")))
	}
	open := (4 + 24*n/sim.FullThreat) * .75
	p.lens(x, y, across+7, open+5, ink)
	p.lens(x, y, across, open, bone)
	iris := min(15, open*.98)
	p.dot(x, y, iris, violet)
	p.shape(ink, x, y-iris, x+5, y, x, y+iris, x-5, y)
	p.write(bold, 27, 1056, 32, violet, left, fmt.Sprint(a.view.Threat))
	a.zone(zone{id: "eye", x: 850, y: 4, w: 280, h: 66, tip: a.aboutThreat})
}

func (a *app) aboutThreat() *tip {
	t := says("Threat", "When this is full, you have to fight the Keeper")
	if r := a.view.Row; r != nil {
		t.rows = append(t.rows, tipRow{sim.Signs{{Means: sim.SignThreat, N: r.NextAt}}, r.Next})
	}
	return t
}

// lens is the shape of an eye.
func (p pen) lens(x, y, across, open float64, c color.RGBA) {
	const steps = 14
	var points []float64
	for i := range steps * 2 {
		t := float64(i) / steps
		at := x - across + 2*across*pick(t <= 1, t, 2-t)
		u := (at - x) / across
		points = append(points, at, y+open*(1-u*u)*pick(t <= 1, -1.0, 1))
	}
	p.shape(c, points...)
}

// lessons is what you've learned, and the deck you've made of it.
func (a *app) lessons(p pen) {
	v := a.view
	if a.where() == "fight" { // you can't spend any of it in the middle of one
		a.logButton(p)
	} else {
		a.memories(p)
	}
	n := 0
	for _, c := range v.Deck {
		n += c.Count
	}
	p.symbol(sim.SignAnyCard, 1764, 31, 30, bone)
	p.write(bold, 27, 1788, 31, bone, left, fmt.Sprint(n))
	a.zone(zone{id: "deck", x: 1740, y: 6, w: 96, h: 54, do: a.opens("deck"), tip: saying("Your deck", "Or press D")})
}

// memories is what you have to spend, and the fragments you could put in your cards.
func (a *app) memories(p pen) {
	v := a.view
	c := bone
	if canImbue(v) {
		c = lamp
		p.glow(1540, 31, 100, 50, lamp, .6+a.dawdle(.25, 260))
	}
	p.symbol(sim.SignFragment, 1496, 31, 32, c)
	p.write(bold, 27, 1520, 31, c, left, fmt.Sprint(len(v.Fragments)))
	p.symbol(sim.SignImbuing, 1562, 31, 30, c)
	p.write(bold, 27, 1586, 31, c, left, fmt.Sprintf("%d/%d", v.Imbued, v.ImbueSlots))
	a.zone(zone{id: "own", x: 1474, y: 6, w: 162, h: 54, do: a.opens("own"), tip: saying("Your classes and fragments",
		pick(canImbue(v), "You can put a memory fragment in one of your cards", fmt.Sprintf("Memory fragments you haven't used: %d. Imbue slots used: %d of %d", len(v.Fragments), v.Imbued, v.ImbueSlots)), "Or press I")})
	p.symbol(sim.SignLearning, 1668, 31, 32, bone)
	p.write(bold, 27, 1694, 31, bone, left, fmt.Sprint(v.Memories))
	a.zone(zone{id: "memories", x: 1642, y: 6, w: 90, h: 54, tip: saying("Memories", "You get some for each fight. Spend them at camps and with merchants")})
}

// keys is what the keyboard does, wherever you are.
func (a *app) keys() {
	if a.scene != "run" {
		if a.pressed(ebiten.KeyEnter) {
			a.press1("go")
		}
		return
	}
	for key, what := range map[ebiten.Key]string{ebiten.KeyD: "deck", ebiten.KeyI: "own", ebiten.KeyM: "map"} {
		if a.pressed(key) {
			a.opens(what)()
			return
		}
	}
	a.screenKeys()
}

func (a *app) screenKeys() {
	switch {
	case a.over == "log":
		a.logKeys()
	case a.over == "grant":
		a.grantKeys()
	case a.over == "own" || a.over == "choose":
		a.choosingKeys()
	case a.over != "":
	case a.where() == string(sim.Placing):
		a.stairKeys()
	case a.where() == "fight":
		a.fightKeys()
	case a.pressed(ebiten.KeyEnter):
		a.press1("go")

	}
}

// press1 is the same as clicking something that's on the screen.
func (a *app) press1(id string) {
	if z := a.ptr.named(id); z != nil && z.do != nil {
		a.click(z)
	}
}

// overlay is whatever's open on top.
func (a *app) overlay(p pen) {
	show := map[string]func(pen){
		"deck": a.deck, "own": a.own, "choose": a.choosing, "map": a.lookAtMap, "menu": a.settings, "symbols": a.symbols, "log": a.log,
		"loadout": a.loadout, "grant": a.grant,
	}[a.over]
	if show == nil {
		return
	}
	a.cover()
	q := p.faded((a.now - a.opened) / 130)
	show(q)
}

// explain says what you're pointing at in words, if you wait a moment.
func (a *app) explain(p pen) {
	const wait = 330
	z := a.ptr.pointedAt() // from this frame, because the last one's could be about something that's gone
	if z == nil || z.tip == nil || a.now-a.ptr.since < wait || a.ptr.dragging || a.ptr.quiet || a.next != nil || a.fade != nil {
		return
	}
	q := p.faded((a.now - a.ptr.since - wait) / 110)
	t := z.tip()
	tall := a.kit.tipHeight(t)
	from, to := z.edges()
	x := to + 18
	if x+tipWide > wide-16 {
		x = from - tipWide - 18
	}
	x = max(16, min(wide-16-tipWide, x))
	y := max(84, min(high-20-tall, z.y+z.h/2-tall/2))
	q.tip(t, x, y, tall)
}

// How a tip's laid out.
const (
	tipWide  = 430.0
	tipSigns = 128.0
	tipSign  = 88.0 // for only one
	tipSize  = 24.0
)

func (r tipRow) room() (indent, room float64) {
	if len(r.signs) == 0 {
		return 0, tipWide - 48
	}
	indent = pick(len(r.signs) == 1, tipSign, tipSigns)
	return indent, tipWide - 48 - indent
}

const lineHigh = 1.24 // the same as a paragraph

func (k *kit) rowHeight(r tipRow) float64 {
	_, room := r.room()
	n := 0.0
	if r.text != "" {
		n = float64(len(k.wrap(plain, tipSize, room, r.text)))
	}
	return max(pick(len(r.signs) > 0, 44.0, 0), n*tipSize*lineHigh) + 12
}

func (k *kit) tipHeight(t *tip) float64 {
	tall := 74.0 + k.descriptionLayout(t.body, tipSize, tipWide-48).height()
	for _, r := range t.rows {
		tall += k.rowHeight(r)
	}
	return tall
}

func (p pen) tip(t *tip, x, y, tall float64) {
	p.notched(x-6, y-6, tipWide+12, tall+12, 14, ink)
	p.notched(x, y, tipWide, tall, 11, bone)
	p.fitted(bold, 31, x+24, y+38, tipWide-48, ink, left, t.title)
	y += 66
	body := p.kit.descriptionLayout(t.body, tipSize, tipWide-48)
	p.description(body, x+24, y, left)
	y += body.height()
	for _, r := range t.rows {
		h := p.kit.rowHeight(r)
		indent, room := r.room()
		if indent > 0 {
			p.fittedSigns(r.signs, x+24, y+22, 34, indent-12, left, onPaper)
		}
		if r.text != "" {
			n := float64(len(p.kit.wrap(plain, tipSize, room, r.text)))
			p.paragraph(plain, tipSize, x+24+indent, y+pick(indent > 0, max(0, 22-n*tipSize*lineHigh/2), 0), room, hex("#2a2140"), left, r.text)
		}
		y += h
	}
}
