package main

import (
	"fmt"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"

	"knifedrop/sim"
)

// topBar is what's true all the time: how deep you are, how much the Keeper's noticed, and
// what you've got.
func (a *app) topBar(p pen) { a.atTop(p, a.bar) }

func (a *app) bar(p pen) {
	v := a.view
	for i := range 6 {
		p.box(0, float64(i)*13, wide, 13, faint(ink, .8-float64(i)*.14))
	}
	if r := v.Row; r != nil {
		p.symbol(sim.SignGoingDown, 48, 32, 32, bone)
		p.write(bold, 27, 74, 31, bone, left, fmt.Sprint(r.Level))
		p.write(bold, 27, 100, 31, faint(bone, .4), left, fmt.Sprintf("/%d", r.Levels))
		a.zone(zone{id: "map", x: 24, y: 6, w: 130, h: 54, do: a.opens("map"), tip: saying(r.Name, fmt.Sprintf("Level %d of %d, round %d", r.Level, r.Levels, r.Round), "Look at the map")})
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

// eye is the Keeper's. It opens as threat goes up, and something changes at each mark.
func (a *app) eye(p pen) {
	const x, y, across, bar = 960.0, 30.0, 50.0, 204.0
	n := float64(a.view.Threat)
	p.box(x-bar/2-3, y+24, bar+6, 8, ink)
	p.box(x-bar/2, y+26, bar*min(1, n/sim.FullThreat), 4, violet)
	for t := sim.ThreatLevel; t < sim.FullThreat; t += sim.ThreatLevel {
		p.diamond(x-bar/2+bar*float64(t)/sim.FullThreat, y+28, 7, pick(t <= a.view.Threat, violet, fog))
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
		t.line(true, r.Next, sim.Sign{Means: sim.SignThreat, N: r.NextAt})
	}
	return t
}

// lens is the shape of an eye.
func (p pen) lens(x, y, across, open float64, c color.RGBA) {
	const steps = 14
	points := make([]float64, 0, 4*steps)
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
		p.symbol("scroll", 1690, 31, 34, faint(bone, pick(a.hot("log"), 1, .75)))
		a.zone(zone{id: "log", x: 1660, y: 6, w: 60, h: 54, do: a.openLog, tip: saying("Combat log", "See what has happened in this fight", "Or press L")})
	} else {
		a.memories(p)
	}
	n := countCards(v.Deck)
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

// A panel owns both its drawing and its shortcuts. Even a panel without
// shortcuts masks the inputs of the screen underneath it.
var panels = map[string]struct {
	show func(*app, pen)
	keys func(*app)
}{
	"deck":    {(*app).deck, nil},
	"own":     {(*app).own, confirmChoice},
	"choose":  {(*app).choosing, confirmChoice},
	"swap":    {(*app).swapping, confirmChoice},
	"map":     {(*app).lookAtMap, nil},
	"menu":    {(*app).settings, nil},
	"symbols": {(*app).symbols, nil},
	"log":     {(*app).log, (*app).logKeys},
	"loadout": {(*app).loadout, nil},
	"grant":   {(*app).grant, func(a *app) { a.onEnter("activate") }},
	"test":    {(*app).tests, (*app).testKeys},
}

func confirmChoice(a *app) { a.onEnter("confirm", "imbue") }

// The search box takes every key, including the letters that open panels.
func (a *app) keys() {
	switch {
	case a.scene != "run":
		if !a.onEnter("go") && a.scene == "who" {
			a.cellKeys()
		}
	case a.over != "test" && a.shortcut([]shortcut{
		{ebiten.KeyD, a.opens("deck")}, {ebiten.KeyI, a.opens("own")}, {ebiten.KeyM, a.opens("map")},
	}):
	case a.over != "":
		if keys := panels[a.over].keys; keys != nil {
			keys(a)
		}
	default:
		a.runScreen().keys(a)
	}
}

// Enter activates the matching on-screen action, if present.
func (a *app) onEnter(ids ...string) bool {
	if !a.pressed(ebiten.KeyEnter) {
		return false
	}
	for _, id := range ids {
		a.press1(id)
	}
	return true
}

// press1 is the same as clicking something that's on the screen.
func (a *app) press1(id string) {
	if z := a.ptr.named(id); z != nil && z.do != nil {
		a.click(z)
	}
}

const panelFade = 130

// overlay is whatever's open on top.
func (a *app) overlay(p pen) {
	if show := panels[a.over].show; show != nil {
		a.cover()
		show(a, p.faded((a.now-a.opened)/panelFade))
	}
}
