package main

import (
	"fmt"
	"math"

	"knifedrop/player"
	"knifedrop/sim"
)

func modulo(a, b float64) float64 { return math.Mod(a, b) }

// How long you wait at something you pass before you go on by yourself, and how long each step takes.
const lookRound, stride = 600.0, 350.0

// pathScene is your way across a grid. You go straight past anything that isn't a fight or a stop, and
// then get ready for whoever's next.
type pathScene struct {
	roomScene
	onlyPassing func(player.View) bool
	stepped     float64 // when you got to where you are now
}

func (a *pathScene) arrivedHere() {
	a.roomScene.arrivedHere()
	a.step()
}

func (a *pathScene) step() {
	a.stepped = a.now
	a.hear("steps")
}

func (a *pathScene) refresh(old *player.Row) {
	if old == nil || old.At != a.view.Row.At {
		a.step()
	}
}

func (a *pathScene) tick() {
	a.walkIn(walkAt)
	a.goOn()
}

func (a *pathScene) draw(p pen) {
	a.hall(p)
	a.everywhere("stone", a.letGo)
	a.standAt(p, walkAt)
	a.atTop(p, func(p pen) { a.route(p, 250, 162, 1420, 72) })
	if next := nextStep(a.view.Row); next != nil && fights(*next) {
		a.ready(p, *next)
	}
	a.gearButton(p)
	a.topBar(p)
}

// ready is who's next, and what you can do before you fight them.
func (a *pathScene) ready(p pen, next sim.Passage) {
	const x, y, w, h = 1010.0, 350.0, 700.0, 390.0
	r := a.view.Row
	title := player.StepLabel(next)
	detail, _, tip := stepDetail(r.Ahead, next, title)
	p.notched(x-24, y-92, w+48, h+168, 18, faint(ink, .86))
	p.fitted(bold, 42, x+w/2, y-46, w, lamp, middle, "Next: "+title)
	at := zone{id: "next", x: x, y: y, w: w, h: h, tip: tip}
	a.stairFace(p, at, *r.Places[next.Place-1].Card, slate, litOpen)
	a.zone(at)
	p.fitted(label, 28, x+w/2, y+h+38, w, bone, middle, detail)
	s := a.spare()
	a.bigButton(p, "imbue", 640, 990+s, sim.SignImbuing, "Your cards", a.hud.imbue, a.openOwn)
	a.bigButton(p, "go", x+w-160, 990+s, sim.SignStarting, "Fight", true, func() { a.do(sim.Command{Kind: sim.WalkOn}) })
}

// nextStep is what's after the place you've reached, or nothing at the end.
func nextStep(r *player.Row) *sim.Passage {
	return first(r.Stair.Journey, func(s sim.Passage) bool { return s.Place > r.At })
}

func fights(s sim.Passage) bool { return s.Kind == sim.Monsters || s.Kind == sim.KeeperCard }

// Where you stand when it isn't a fight.
const walkAt, visitorAt = 480.0, 596.0

// walkIn is you coming in from the left.
func (a *roomScene) walkIn(x float64) {
	you := a.you()
	since := a.now - a.since
	you.goal = x
	if since < 60 {
		you.x = x - 260
	}
	usual := a.mood()
	if since < 420 {
		you.x = x - 260*(1-since/420)
		usual = "walk"
	}
	you.settle(usual, a.now)
}

// standAt is you, somewhere that isn't a fight.
func (a *runUI) standAt(p pen, x float64) {
	you := a.you()
	p.actor(you, floor, strolling, a.now)
	v := a.view
	p.health(you.x, floor+8, 250, v.Health, v.MaxHealth, 0, green)
	a.coins(p, v.Auras, you.x, 30, 250, 0)
	a.zone(zone{id: "you", x: x - 110, y: floor - strolling, w: 220, h: strolling + coinsEnd - floor, tip: func() *tip { return a.aboutYou() }})
}

// route is a small map of your way across the grid, from left to right. The dot is you.
func (a *runUI) route(p pen, x, y, w, size float64) {
	r := a.view.Row
	if r == nil || r.Stair == nil || len(r.Stair.Journey) == 0 {
		return
	}
	steps := r.Stair.Journey
	gap := min(w/float64(len(steps)), size*3.2)
	x += (w - gap*float64(len(steps))) / 2
	line := y + size*.78
	thick := max(3, size*.07)
	p.box(x, line-thick/2, gap*float64(len(steps)), thick, slate)
	p.box(x, line-thick/2, gap*a.travelled, thick, lamp)
	for i, s := range steps {
		at := x + gap*float64(i+1)
		past := s.Place <= r.At
		a.placeOnRoute(p.faded(pick(past, .4, 1)), s, at, y, size)
		p.dot(at, line, size*.1, pick(past, lamp, fog))
		a.zone(zone{id: fmt.Sprintf("route%d", s.Place), x: at - gap/2, y: y - size*.6, w: gap, h: size * 1.6, tip: saying(player.StepLabel(s), s.Effect)})
	}
	you := x + gap*a.travelled
	p.glow(you, line, size*.7, size*.7, lamp, .7)
	p.dot(you, line, size*.19, ink)
	p.dot(you, line, size*.15, pale)
}

// placeOnRoute is the symbol for one place, or both of them if two cards make one fight.
func (a *runUI) placeOnRoute(p pen, s sim.Passage, x, y, size float64) {
	card := *a.view.Row.Places[s.Place-1].Card
	c := pick(card.Elite, lamp, pick(fights(s), rose, bone))
	sign := rowSign(card)
	if s.Span == 2 {
		p.symbol(sign, x-size*.3, y, size*.75, c)
		p.symbol(sign, x+size*.3, y, size*.75, c)
		return
	}
	p.symbol(sign, x, y, size, c)
}

// travel moves the dot to wherever you've reached. A new route starts from the beginning.
func (a *runUI) travel() {
	at := 0.0
	if r := a.view.Row; r != nil && r.Stair != nil {
		for _, s := range r.Stair.Journey {
			at += pick(s.Place <= r.At, 1.0, 0)
		}
	}
	if at < a.travelled || a.prefs.Still {
		a.travelled = at
	}
	a.travelled = min(at, a.travelled+a.dt/stride)
}

// goOn advances once per visible stop after its dwell, including after reload.
func (a *pathScene) goOn() {
	if a.busy() || a.fade != nil || a.top() != nil || a.now-a.stepped < lookRound || !a.onlyPassing(a.view) {
		return
	}
	a.do(sim.Command{Kind: sim.WalkOn})
}

// onlyPassing is whether there's nothing here for you to do but walk on. You always stop to get ready for a fight.
func (a *app) onlyPassing(v player.View) bool {
	if a.script != nil && a.script.manual || !v.Between || v.Row == nil || v.Row.Phase != sim.Walking || staying(v) {
		return false
	}
	next := nextStep(v.Row)
	return (next == nil || !fights(*next)) && offered(v, sim.WalkOn) != nil
}
