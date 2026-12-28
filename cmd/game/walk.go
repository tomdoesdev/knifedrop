package main

import (
	"fmt"
	"math"

	"knifedrop/player"
	"knifedrop/sim"
)

func modulo(a, b float64) float64 { return math.Mod(a, b) }

// How long you stand somewhere before you go on by yourself.
const lookRound = 500.0

type walkScene struct {
	roomScene
	at          int
	onlyPassing func(player.View) bool
}

// Each step is a new room, even if the two views have the same phase.
func (a *app) walkTo(at int, from scene) *walkScene {
	if here, ok := from.(*walkScene); ok && here.at == at {
		return here
	}
	return &walkScene{roomScene{runUI: &a.runUI}, at, a.onlyPassing}
}

func (a *walkScene) arrivedHere() {
	a.roomScene.arrivedHere()
	a.hear("steps")
}

func (a *walkScene) tick() {
	a.walkIn(walkAt)
	a.goOn()
}

func (a *walkScene) draw(p pen) {
	a.hall(p)
	a.everywhere("stone", a.letGo)
	r := a.view.Row
	if at := r.At - 1; at >= 0 && at < len(r.Places) {
		a.roomAround(p, r.Places[at].Card)
	}
	a.standAt(p, walkAt)
	a.strip(p)
	a.topBar(p)
}

// roomAround is what's in here with you. If it was monsters, you've beaten them.
func (a *walkScene) roomAround(p pen, c *player.RowCard) {
	if c == nil {
		p.symbol(sim.SignResting, 1120, 420, 150, faint(lamp, .55))
		return
	}
	if len(c.Who) > 0 {
		return
	}
	p.glow(1100, 500, 420, 330, candle, .32)
	p.picture(a.kit.picture("board/"+string(c.ID)), 620, 268, 960, 494)
}

// Where you stand when it isn't a fight.
const walkAt, stopAt, visitorAt = 480.0, 690.0, 596.0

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

// The strip uses the compiled encounters. Two selected rows can share
// one fight, and Force can put two different stops on one row.
func (a *walkScene) strip(p pen) {
	r := a.view.Row
	steps := r.Stair.Journey
	dy := min(61., 800/float64(max(1, len(steps))))
	for i, s := range steps {
		y := 930 + a.spare() - float64(i)*dy
		c, on := slate, bone
		switch {
		case s.Place+s.Span-1 == r.At:
			c, on = lamp, ink
		case s.Place <= r.At:
			c, on = stone, fog
		}
		name := player.StepLabel(s)
		p.notched(30, y, 315, dy*.9, 7, c)
		p.symbol(kindSign(s.Kind), 56, y+dy*.45, min(30., dy*.61), on)
		p.fitted(label, min(24., dy*.57), 85, y+dy*.45, 245, on, left, name)
		a.zone(zone{id: fmt.Sprintf("strip%d", s.Place), x: 30, y: y, w: 315, h: dy * .9, tip: saying(name, s.Effect)})
	}
}

// offer is a big button along the bottom. It says how wide it was.
func (a *runUI) offer(p pen, x float64, id string, line sim.Signs, main bool, do func(), t func() *tip) float64 {
	const tall, size = 112.0, 56.0
	y := 890 + a.spare()
	w := a.kit.signsWidth(line, size) + 86
	c, on := pick(a.hot(id), slate, ink), onDark
	if main {
		c, on = pick(a.hot(id), pale, lamp), onlyIn(ink)
	}
	p.arrowed(x, y, w, tall, 24, c)
	p.signs(line, x+w/2, y+tall/2, size, middle, on)
	a.zone(zone{id: id, x: x, y: y, w: w, h: tall, do: do, tip: t})
	return w
}

// goOn advances once per visible stop after its dwell, including after reload.
func (a *walkScene) goOn() {
	if a.busy() || a.fade != nil || a.top() != nil || a.now-a.since < lookRound || !a.onlyPassing(a.view) {
		return
	}
	a.do(sim.Command{Kind: sim.WalkOn})
}

// onlyPassing is whether there's nothing here for you to do but walk on.
func (a *app) onlyPassing(v player.View) bool {
	return (a.script == nil || !a.script.manual) && v.Between && v.Row != nil && v.Row.Phase == sim.Walking && offered(v, sim.WalkOn) != nil
}
