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
		if !part.Visible(turns) {
			continue
		}
		img := p.kit.picture(names[i])
		if img == nil {
			continue
		}
		size := img.Bounds().Size()
		q.moved(at[part.Bone]).picture(img, part.X, part.Y, float64(size.X)/who.Scale, float64(size.Y)/who.Scale)
	}
}

// How long these take, whatever step they belong to.
const comeTime, flashTime, fallTime, paceTime = 260., 170., 620., 420.

// actor is someone on the stage, and how they're moving.
type actor struct {
	puppet *look.Puppet

	clip  string // empty while idle
	since float64
	from  look.Turns // how they were when it started
	pose  look.Turns

	x     float64 // where they stand between attacks
	trip  trip    // how they got there, or are getting there
	lunge float64 // how far from there they've jumped, to hit someone
	jump  float64 // and how far they're trying to
	back  float64 // when they go back
	left  float64 // when they jumped
	calm  bool    // stand still between moves
	died  float64 // when, or 0
	hit   float64 // when they were last hurt
	came  float64
}

// A trip is a walk from one place in the line to another.
type trip struct{ from, to, left float64 }

// Walk sends them to another place, unless they're there or on their way.
func (a *actor) walk(to, now float64) {
	if a.trip.to == to {
		return
	}
	a.trip = trip{a.x, to, now}
	a.play("walk", now)
}

func (a *actor) play(clip string, now float64) {
	if a.puppet.Moves.Clips[clip] == nil {
		return
	}
	a.clip, a.since, a.from = clip, now, a.pose
}

// leap jumps at someone, and then back.
func (a *actor) leap(to, now, stay float64) {
	a.jump, a.back, a.left = to-a.x, now+stay, now
}

// move advances the current clip, the walk and the lunge relative to where they
// stand.
func (a *actor) move(now, dt float64) {
	a.x = a.trip.from + (a.trip.to-a.trip.from)*look.Ease((now-a.trip.left)/paceTime)
	if now > a.back {
		a.jump = 0
	}
	a.lunge += (a.jump - a.lunge) * min(1, dt/pick(a.jump == 0, 80.0, 45))
	if a.jump == 0 && math.Abs(a.lunge) < .1 {
		a.lunge = 0 // easing never gets all the way there
	}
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
	a.rest(clips["idle"], now)
}

// Loop idle from the last action's pose to avoid a jump on the first frame.
func (a *actor) rest(clip look.Clip, now float64) {
	if len(clip) == 0 {
		return
	}
	if a.calm {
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
	q := p.faded((now-a.came)/comeTime).to(a.x+a.lunge, floor)
	if a.died > 0 {
		q = q.turned(look.Ease((now-a.died)/420) * lying * a.away())
		q = q.faded(1 - (now-a.died-300)/320)
	}
	q.puppet(a.puppet, a.pose, 0, 0, tall)
	if since := now - a.hit; a.hit > 0 && since < flashTime {
		q.glow(0, -tall*.55, tall*.5, tall*.62, cream, .75*(1-since/flashTime))
	}
}

// away is which way they fall.
func (a *actor) away() float64 {
	return pick(a.puppet.Faces == "right", -1.0, 1)
}
