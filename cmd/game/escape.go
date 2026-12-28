package main

import (
	"math"
	"slices"

	"knifedrop/look"
)

// Getting out of the cell. Somebody in a hood comes down the passage, unlocks the gate, and you run
// for it. How long each part takes is in assets/look/moves/escape.lua.

// Where the stranger goes, in the passage behind the gate.
const (
	strangerFrom = 1190.0 // out of sight, behind the wall
	strangerAt   = 978.0  // they can reach the lock from here
	strangerBy   = 1032.0 // out of your way
	strangerTall = 410.0

	passageFloor = 722.0
	passageTall  = 440.0 // how tall you are in there. It's further away
	gateDeep     = 140.0 // how far you run while you get smaller
	outOfSight   = 330.0 // how far past the gate
)

// escape is how far through that it is. There's no stranger unless it's happening.
type escape struct {
	stranger *actor
	stroll   stroll
	you      *prisoner
	way      float64 // 1 if the gate's to your right, or -1

	since  float64
	opened float64 // when the gate opened and your chain fell off, or 0
	ran    float64 // when you started to run, or 0
	cuff   look.Point
}

// stroll is walking somewhere at the same speed all the way.
type stroll struct{ from, to, since, takes float64 }

func (s stroll) at(now float64) float64 {
	return s.from + (s.to-s.from)*min(1, max(0, (now-s.since)/s.takes))
}

func (a *ui) escaping() bool {
	s, ok := a.scene.(*cellScene)
	return ok && s.escape.stranger != nil
}

func (a *app) skipEscape() { a.scene.(*cellScene).leaveCell() }

// breakOut starts it. Nothing here changes the rules, so for anyone who'd rather nothing moved, it
// goes straight to what's next.
func (a *cellScene) breakOut() {
	a.soonDoors()
	i := slices.IndexFunc(a.prisoners, func(w *prisoner) bool { return w.id == a.choice.Adventurer })
	if i < 0 || a.prefs.Still {
		a.leaveCell()
		return
	}
	you := a.prisoners[i]
	a.escape = escape{stranger: a.newActor("stranger", strangerFrom, 0), you: you, way: pick(you.x < gateX, 1.0, -1), since: a.now}
	var p sequence
	takes := a.kit.look.Escape()

	p.step(takes.Arrives, func() { a.strolls(strangerFrom, strangerAt, takes.Arrives); a.hear("steps") })
	p.step(takes.Unlocks, func() { a.escape.stranger.settle("idle", a.now); a.does("cast", "unlock") })
	p.step(takes.Opens, a.letOut)
	p.step(takes.Waits, func() { a.strolls(strangerAt, strangerBy, takes.Waits); a.does("strike", "") })
	p.step((math.Abs(gateX-you.x)+outOfSight)/takes.Speed, a.makeARun)
	p.wait(takes.Lingers)
	a.timeline = p.finish()
}

func (a *cellScene) strolls(from, to, takes float64) {
	a.escape.stroll = stroll{from, to, a.now, takes}
	if from == strangerFrom {
		a.escape.stranger.settle("walk", a.now)
	}
}

// does is the stranger doing something, and what it sounds like.
func (a *cellScene) does(clip, sound string) {
	a.escape.stranger.play(clip, a.now)
	if sound != "" {
		a.hear(sound)
	}
}

// letOut opens the gate, and your chain falls off by itself. Nobody says how.
func (a *cellScene) letOut() {
	e := &a.escape
	e.cuff = e.you.ankle()
	e.opened = a.now
	a.hear("gate")
	a.hear("chain")
}

func (a *cellScene) makeARun() {
	a.escape.ran = a.now
	a.escape.you.settle("run", a.now)
	a.hear("run")
}

// moveEscape is the next moment of it.
func (a *cellScene) moveEscape() {
	if !a.escaping() {
		return
	}
	done := a.advance(a.dt)
	e := &a.escape
	e.stranger.move(a.now, a.dt, false)
	e.stranger.x = e.stroll.at(a.now)
	if done {
		a.leaveCell()
	}
}

// leaveCell goes on to choosing a dungeon, however much of it you've seen.
func (a *cellScene) leaveCell() {
	if a.fade == nil || a.fade.change == nil {
		a.doors()
	}
}

// runner is where someone's got to, how big they look from there, and whether they're through the gate.
func (a *cellScene) runner(who *prisoner) (x, floor, tall float64, through bool) {
	e := a.escape
	if e.you != who || e.ran == 0 {
		return who.x, cellFloor, cellTall, false
	}
	far, gate := (a.now-e.ran)*a.kit.look.Escape().Speed, math.Abs(gateX-who.x)
	deep := look.Ease((far - gate + gateDeep) / gateDeep)
	return who.x + e.way*far, cellFloor + (passageFloor-cellFloor)*deep, cellTall + (passageTall-cellTall)*deep, far >= gate
}

// body draws someone in the cell, or in the passage if that's where they've got to.
func (a *cellScene) body(p pen, who *prisoner, passage bool) {
	x, floor, tall, through := a.runner(who)
	if through != passage {
		return
	}
	turned := pick(a.escape.you == who && a.escape.opened > 0, a.escape.way, 1)
	p.to(x, floor).stretched(turned, 1).puppet(who.puppet, who.pose, 0, 0, tall)
}

// passage is what's on the other side of the gate.
func (a *cellScene) passage(p pen) {
	p.picture(a.kit.picture("halls/passage"), 0, 0, wide, high)
	p.glow(gateX, 470, 300*a.flicker(), 300*a.flicker(), candle, .14)
	if !a.escaping() {
		return
	}
	p.puppet(a.escape.stranger.puppet, a.escape.stranger.pose, a.escape.stranger.x, passageFloor, strangerTall)
	a.body(p, a.escape.you, true)
}

// gate swings towards you, on hinges at the right.
func (a *cellScene) gate(p pen) {
	const hinge, ajar = 1068.0, .16
	open := 0.0
	if a.escape.opened > 0 {
		open = look.Ease((a.now - a.escape.opened) / a.kit.look.Escape().Opens)
	}
	across := 1 - (1-ajar)*open
	p.to(hinge, 230).stretched(across, 1).picture(a.kit.picture("cell/gate"), 800-hinge, 0, 270, 516)
	p.box(hinge-263*across-6*open, 237, 12*open, 505, ink) // you see how thick it is as it comes round
}

// chainEnd is where the end of someone's chain is. Once it's off, it drops to the floor.
func (a *cellScene) chainEnd(who *prisoner) look.Point {
	const falls = 230
	e := a.escape
	if e.you != who || e.opened == 0 {
		return who.ankle()
	}
	t := min(1, (a.now-e.opened)/falls)
	return look.Point{e.cuff[0] - 26*t, e.cuff[1] + (cellFloor+4-e.cuff[1])*t*t}
}
