package main

import (
	"maps"
	"math"
	"slices"

	"knifedrop/engine"
)

// An animation is a movement on the screen that ends by itself. Who is the
// engine's ID for that copy, because its place on the screen can change. When
// it started tells it from the next one of the same kind.
type animation struct {
	kind  string
	who   engine.ID // 0 is you, or nobody in particular
	start float64
}

// Movement says what's moving and what has just ended, in every game. It's only
// about the picture. The engine never hears of it, so it can't change a run.
type movement struct {
	running []animation // after the last tick
	ended   []animation // during the last tick, in order
	settled bool        // nothing is moving, and that picture has been drawn
}

// Watch compares this tick with the last one. Whatever is gone has ended, also
// if something skipped it or cut it short.
func (l *movement) watch(now []animation) {
	l.ended = l.ended[:0]
	for _, m := range l.running {
		if !slices.Contains(now, m) {
			l.ended = append(l.ended, m)
		}
	}
	l.running = now
	l.settled = l.settled && len(now)+len(l.ended) == 0
}

// Unfinished lists everything that will end, always in the same order. What
// never ends isn't here, such as breathing, firelight, music and a card that
// you hold up. A picture that's still loading isn't either, because drawing
// waits for it.
func (a *app) unfinished() []animation {
	out := a.stepping(nil)
	if a.view.Combat != nil {
		out = a.fighting(out)
	}
	if a.motion != nil {
		out = append(out, animation{departures[a.motion.kind], a.motion.previous.ID, a.motion.start})
	}
	return a.changing(out)
}

func (a *app) stepping(out []animation) []animation {
	if a.until == 0 {
		return out
	}
	kind := pick(a.current.Kind == "", "swing", "step "+a.current.Kind)
	return append(out, animation{kind, pick(a.current.Target != 0, a.current.Target, a.current.Source), a.since})
}

func (a *app) fighting(out []animation) []animation {
	for _, id := range slices.Sorted(maps.Keys(a.people)) {
		out = append(out, a.people[id].unfinished(id, a.now)...)
	}
	if a.fan.moving {
		out = append(out, animation{kind: "hand"})
	}
	return out
}

// Changing is what covers or replaces the whole screen.
func (a *app) changing(out []animation) []animation {
	if a.panel == "below" && a.peek.turning(a.now) {
		out = append(out, animation{pick(a.peek.returning, "card back", "card up"), a.view.Stacks[a.peek.stack].ID, a.peek.start})
	}
	if a.view.Decision == engine.Victory && a.now-a.since < walkTime {
		out = append(out, animation{"walk out", 0, a.since})
	}
	if a.now-a.changed < fadeTime {
		out = append(out, animation{"fade", 0, a.changed})
	}
	return out
}

func (a *actor) unfinished(id engine.ID, now float64) (out []animation) {
	clip := a.puppet.Moves.Clips[a.clip]
	for _, m := range []struct {
		on    bool
		kind  string
		start float64
	}{
		{clip != nil && now-a.since < clip.Takes(), "clip " + a.clip, a.since},
		{a.lunge != 0 || a.jump != 0, "lunge", a.left},
		{a.x != a.trip.to, "walk", a.trip.left},
		{a.hit > 0 && now-a.hit < flashTime, "flash", a.hit},
		{a.died > 0 && now-a.died < fallTime, "fall", a.died},
		{now-a.came < comeTime, "appear", a.came},
	} {
		if m.on {
			out = append(out, animation{m.kind, id, m.start})
		}
	}
	return out
}

// Drawn says that the picture is now on the screen.
func (a *app) drawn() { a.settled = len(a.unfinished()) == 0 }

// Near is too small a distance to see. Easing never gets all the way there, so
// this is where it ends.
func (v cardPose) near(to cardPose) bool {
	return max(math.Abs(v.x-to.x), math.Abs(v.y-to.y), math.Abs(v.span-to.span), math.Abs(v.inset-to.inset),
		10*math.Abs(v.tilt-to.tilt), 200*math.Abs(v.scale-to.scale), 200*math.Abs(v.open-to.open)) < .2
}

// Finish is the end of each tick. It moves and puts away whatever doesn't need
// the player, so that nothing waits for a click to end.
func (a *app) finish() {
	a.putAway()
	if a.view.Combat != nil {
		a.easeHand()
	}
	a.watch(a.unfinished())
}

// PutAway clears the old hit areas too, before the board takes input again.
func (a *app) putAway() {
	left := a.motion != nil && a.now >= a.motion.start+a.motion.duration
	back := a.panel == "below" && a.peek.returning && !a.peek.turning(a.now)
	if left || back {
		a.clear()
	}
}
