package main

import (
	"image/color"
	"math"
	"slices"

	"knifedrop/look"
	"knifedrop/player"
	"knifedrop/sim"
)

// A picture that hovers can cross from one person to another, such as a spirit you send to haunt an enemy, or one
// that comes home. It does that when it leaves one of them as it gets to the other, so it only crosses if it
// really was sent.

// crossing is a picture on its way to someone. The one that hovers near them waits for it.
type crossing struct {
	from       look.Point
	size, left float64 // how big it was, and how much longer it takes
	tint       color.RGBA
	faces      float64 // 1 if it faced right
}

// crosses brings this picture from everyone who's losing it now. They lose it at once, so there's never two of it.
func (a *app) crosses(to *actor, o *ailment) {
	if o.Crosses == 0 || a.prefs.Still {
		return
	}
	for who, on := range a.people {
		left := a.leaving(who, on, o)
		switch {
		case left == nil:
			continue
		case on == to: // it was already here, so it only changes how it looks
			o.is, o.tint, o.place = max(o.is, left.is), left.tint, left.place
		default:
			o.crossings = append(o.crossings, crossing{from: a.hoversAt(on, a.tallOf(who), *left), size: left.Size, left: o.Crosses, tint: left.tint, faces: -on.away()})
		}
		left.is, left.goal = 0, 0
	}
}

// leaving is something with the same picture that someone's about to lose. What you spend stays on the screen until
// a card's finished, so this looks ahead.
func (a *app) leaving(who sim.Subject, on *actor, o *ailment) *ailment {
	return first(on.ails, func(each ailment) bool {
		return each.Crosses > 0 && each.aura != o.aura && each.Picture == o.Picture && each.is > 0 && auraByID(aurasIn(*a.next, who), each.aura) == nil
	})
}

// waits is whether a picture is about to cross to somebody, or to change into another. It stays where it is until
// then, so that you can see where it comes from.
func (a *app) waits(o ailment) bool {
	if a.next == nil || o.Crosses == 0 || a.prefs.Still {
		return false
	}
	for who, on := range a.people {
		if slices.ContainsFunc(aurasIn(*a.next, who), func(has player.Aura) bool { return a.awaits(on, has, o) }) {
			return true
		}
	}
	return false
}

// awaits is whether someone's about to get more of something that this picture could cross to.
func (a *app) awaits(on *actor, has player.Aura, o ailment) bool {
	effect, ok := a.kit.look.Wears(string(has.ID))
	if !ok || has.ID == o.aura || effect.Crosses == 0 || effect.Picture != o.Picture {
		return false
	}
	now := first(on.ails, func(each ailment) bool { return each.aura == has.ID })
	return now == nil || now.stacks < has.Stacks
}

// arrive moves them all on. Once one's there, the one that hovers takes over from it.
func (o *ailment) arrive(dt float64) {
	many := len(o.crossings)
	o.crossings = slices.DeleteFunc(o.crossings, func(c crossing) bool { return c.left <= dt })
	if o.is == 0 && len(o.crossings) < many { // it's the first here, so it has nothing to join
		o.is, o.tint = 1, o.hue()
	}
	for i := range o.crossings {
		o.crossings[i].left -= dt
	}
}

// crossings are drawn in front of everyone, because they go past whoever's in between.
func (a *combatScene) crossings(p pen) {
	a.crossingTo(p, a.you(), youTall)
	for _, e := range a.view.Enemies {
		a.crossingTo(p, a.people[e.Num], foeHeight(e))
	}
}

func (a *playfield) crossingTo(p pen, to *actor, tall float64) {
	if to == nil {
		return
	}
	for _, each := range to.ails {
		for _, c := range each.crossings {
			a.crossing(p, to, tall, each, c)
		}
	}
}

// crossing draws one, with a trail behind it.
func (a *playfield) crossing(p pen, to *actor, tall float64, each ailment, c crossing) {
	const trail, apart, seen = 9, .03, .92 // how many there are behind it, and how far through it is between each
	img := p.kit.picture("effects/" + each.Picture)
	if img == nil {
		return
	}
	size, end, t := img.Bounds().Size(), a.hoversAt(to, tall, each), 1-c.left/each.Crosses
	for i := trail; i >= 0; i-- {
		at := t - float64(i)*apart
		if at < 0 {
			continue
		}
		place, part := c.along(end, at)
		behind := float64(i) / (trail + 1)
		wide := (c.size + (each.Size-c.size)*part) * (1 - behind*.45)
		high := wide * float64(size.Y) / float64(size.X)
		// It looks where it's going, and turns to face them as it gets there.
		faces := pick(at < .85, c.faces, -to.away())
		thin := 1 - .6*max(0, 1-math.Abs(at-.85)/.12)
		p.to(place[0], place[1]).stretched(faces*thin, 1).faded(pick(i == 0, seen, seen*.22*(1-behind))).
			tinted(img, -wide/2, -high/2, wide, high, blend(c.tint, each.hue(), look.Ease((at-.45)/.2)))
	}
}

// along is where it is when it's this far through, and how much of the way that is. It leaps up, and comes down on them.
func (c *crossing) along(end look.Point, t float64) (look.Point, float64) {
	part := look.Ease(t)
	leaps := 30 + math.Abs(end[0]-c.from[0])*.04
	return look.Point{
		c.from[0] + (end[0]-c.from[0])*part,
		c.from[1] + (end[1]-c.from[1])*part - leaps*math.Sin(part*math.Pi),
	}, part
}
