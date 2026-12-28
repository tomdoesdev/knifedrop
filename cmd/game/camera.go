package main

import (
	"image/color"
	"math"
	"slices"

	"knifedrop/look"
	"knifedrop/sim"
)

// camera is how you're looking at a fight. It only comes in close for a finisher.
type camera struct {
	on     *actor  // who's being finished, or nobody
	zoom   float64 // how close it's trying to get, while there's someone
	near   float64 // how much closer than usual it is now
	x, y   float64 // the middle of what it's looking at
	slow   float64 // how much longer time's slow for, in milliseconds that aren't
	slowTo float64
	dims   float64 // how dark the room gets while it's close
}

// aHand is how high the camera looks, which is about where a fist lands.
const aHand = floor - 140

// finisher films a swing that's about to kill someone, and says which clip to use for it.
func (p *planner) finisher(card sim.CardID, dead []sim.Subject, clip string) string {
	a := p.app
	f, ok := a.kit.look.Finisher(string(card), clip)
	if !ok {
		return clip
	}
	star, s := a.shot(f, dead)
	if s.Swing != "" {
		clip = s.Swing
	}
	lands := a.you().lands(clip)
	for _, who := range dead {
		if who != star {
			p.throws(who, lands, f.Each)
		}
	}
	p.throws(star, lands, s)
	p.film(a.people[star], lands, s)
	return clip
}

// shot is who to film, and how. An uber finisher is only for someone who's worth it, and
// whoever's last gets a closer one than the rest.
func (a *app) shot(f look.Finisher, dead []sim.Subject) (sim.Subject, look.Shot) {
	if i := slices.IndexFunc(dead, a.worthy); i >= 0 {
		return dead[i], f.Uber
	}
	return dead[0], pick(a.next != nil && len(a.next.Enemies) == 0 && len(a.next.Waiting) == 0, f.Last, f.Each)
}

// throws knocks back someone you've finished, once you hit them.
func (p *planner) throws(who sim.Subject, lands float64, s look.Shot) {
	a := p.app
	on := a.people[who]
	if on == nil {
		return
	}
	p.later(lands, func() { on.thrown(s, a.now) })
	if s.Tears > 0 {
		p.torn = append(p.torn, who)
		p.later(lands, func() { a.floats = nil }) // the numbers from earlier blows are in the way
		p.later(lands+s.Tears, func() { a.tear(who) })
	}
}

// film follows you in, slows down as it lands, and goes back. That's while they're still falling
// over, or once most of them has come down if they're torn apart.
func (p *planner) film(on *actor, lands float64, s look.Shot) {
	a := p.app
	watch, stay := 330.0, 300.0 // after it lands
	if s.Tears > 0 {
		watch, stay = s.Tears+850, s.Tears+700
		p.later(lands+s.Tears, func() { a.camera.slow, a.camera.slowTo = s.Lingers, s.Speed })
	}
	p.later(lands, func() { a.you().back = a.now + stay })
	if a.prefs.Still || on == nil {
		return
	}
	p.then(func() {
		a.camera.on, a.camera.zoom, a.camera.dims = on, s.Zoom, s.Dims
		a.camera.x, a.camera.y = a.you().x, aHand
	})
	p.later(max(0, lands-s.Early), func() { a.camera.slow, a.camera.slowTo = s.SlowFor, s.Speed })
	p.later(lands+watch, func() { a.camera.on = nil })
}

// dimmed is the room getting darker, behind everyone in it.
func (c *camera) dimmed() color.RGBA { return faint(ink, c.dims*min(1, c.near*2.5)) }

// passes is how much time goes by on the stage, when some has in front of it.
func (c *camera) passes(dt float64) float64 {
	if c.slow <= 0 {
		return dt
	}
	c.slow -= dt
	return dt * c.slowTo
}

// move keeps you and whoever you're hitting in the middle.
func (c *camera) move(you *actor, dt float64) {
	if c.on == nil {
		c.near -= c.near * min(1, dt/90)
		if c.near < .002 {
			c.near = 0
		}
		return
	}
	c.near += (c.zoom - 1 - c.near) * min(1, dt/70)
	c.x += ((you.x+you.lunge+c.on.x+c.on.flight.along)/2 - c.x) * min(1, dt/60)
	c.y += (aHand - c.on.flight.up/3 - c.y) * min(1, dt/60)
}

// through is a pen for whatever's on the stage. It never shows what's past the edge.
func (c *camera) through(p pen) pen {
	if c.near == 0 {
		return p
	}
	k := 1 + c.near
	inside := func(at, size float64) float64 { return math.Min(size-size/2/k, math.Max(size/2/k, at)) }
	return p.to(wide/2, high/2).sized(k).to(-inside(c.x, wide), -inside(c.y, high))
}

// beside is a pen for what's in front of the stage, such as your hand. It gets out of the way
// of the closest shots.
func (c *camera) beside(p pen) pen {
	const from, gone = .25, .5
	return p.faded(1 - (c.near-from)/(gone-from))
}
