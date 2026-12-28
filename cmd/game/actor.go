package main

import (
	"math"

	"knifedrop/look"
)

// puppet draws someone in a pose, standing at x with their feet on the floor.
func (p pen) puppet(who *look.Puppet, turns look.Turns, x, floor, tall float64) {
	if p.alpha <= 0 {
		return
	}
	s := tall / look.Tall
	q := p.to(x, floor).sized(s).to(-look.Feet[0], -look.Feet[1])
	at := p.kit.bones
	who.StandInto(at, turns)
	names := p.kit.partNames(who)
	for i, part := range who.Parts {
		img := p.kit.picture(names[i])
		if img == nil {
			continue
		}
		size := img.Bounds().Size()
		q.moved(at[part.Bone]).picture(img, part.X, part.Y, float64(size.X)/who.Scale, float64(size.Y)/who.Scale)
	}
}

// actor is someone on the stage, and how they're moving.
type actor struct {
	puppet *look.Puppet
	usual  string // the clip they go back to when they've finished

	clip  string // what they're doing now, or nothing if it's the usual
	since float64
	from  look.Turns // how they were when it started
	pose  look.Turns

	x, goal float64 // where they are, and where they're going
	lunge   float64 // how far from there they've jumped, to hit someone
	jump    float64 // and how far they're trying to
	back    float64 // when they go back
	died    float64 // when, or 0
	hit     float64 // when they were last hurt
	came    float64
	flight  flight
	torn    bool // a finisher's about to tear them apart
	gone    bool // and now there's nobody to draw

	ails []ailment
}

func (a *actor) play(clip string, now float64) {
	if a.puppet.Moves.Clips[clip] == nil {
		return
	}
	a.clip, a.since, a.from = clip, now, a.pose
}

// leap jumps at someone, and then back.
func (a *actor) leap(to, now, stay float64) { a.jump, a.back = to-a.x, now+stay }

// settle changes what someone does while nothing's happening to them.
func (a *actor) settle(usual string, now float64) {
	if a.usual != usual {
		a.usual, a.since, a.from = usual, now, a.pose
	}
}

// move works out how they look now. still is for people who'd rather nothing moved.
func (a *actor) move(now, dt float64, still bool) {
	a.x += (a.goal - a.x) * min(1, dt/90)
	a.flight.move(now)
	a.ail(dt)
	if now > a.back {
		a.jump = 0
	}
	a.lunge += (a.jump - a.lunge) * min(1, dt/pick(a.jump == 0, 80.0, 45))
	clips := a.puppet.Moves.Clips
	if clip := clips[a.clip]; clip != nil && now-a.since < clip.Takes() {
		a.pose = a.puppet.At(clip, a.from, now-a.since)
		return
	}
	if a.clip == "die" {
		return // and stay there
	}
	if a.clip != "" {
		a.clip, a.since, a.from = "", now, a.pose
	}
	a.rest(clips[a.usual], now, still)
}

func (a *actor) rest(clip look.Clip, now float64, still bool) {
	if len(clip) == 0 {
		return
	}
	if still {
		a.pose = a.puppet.Pose(clip[len(clip)-1].Pose)
		return
	}
	all := clip.Takes()
	at := math.Mod(now-a.since, all)
	from := a.from
	if now-a.since >= all {
		from = a.puppet.Pose(clip[len(clip)-1].Pose)
	}
	a.pose = a.puppet.At(clip, from, at)
}

// lands is how long until a clip hits.
func (a *actor) lands(clip string) float64 { return a.puppet.Moves.Clips[clip].Lands() }

// lying is how far over someone is when they're flat on the floor.
const lying = 82.0

// draw is them, wherever they are, falling over if they're beaten.
func (p pen) actor(a *actor, floor, tall, now float64) {
	q := p.faded((now-a.came)/260).standing(a, floor, tall, now)
	if a.died > 0 {
		q = q.faded(1 - (now-a.died-300)/320)
	}
	q.puppet(a.puppet, a.pose, 0, 0, tall)
	if since := now - a.hit; a.hit > 0 && since < 170 {
		q.glow(0, -tall*.55, tall*.5, tall*.62, cream, .75*(1-since/170))
	}
}

// standing is a pen for someone, from their feet, even if they're not on them any more.
func (p pen) standing(a *actor, floor, tall, now float64) pen {
	p = p.to(a.x+a.lunge, floor)
	switch {
	case a.flight.since > 0:
		return p.tumbling(a, tall)
	case a.died > 0:
		return p.turned(look.Ease((now-a.died)/420) * lying * a.away())
	}
	return p
}

// away is which way they fall.
func (a *actor) away() float64 {
	return pick(a.puppet.Faces == "right", -1.0, 1)
}
