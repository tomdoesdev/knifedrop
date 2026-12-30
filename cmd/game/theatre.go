package main

import (
	"math"
	"math/rand/v2"
	"slices"

	"knifedrop/look"
	"knifedrop/player"
	"knifedrop/sim"
)

// theatre is everyone on the stage, and everything that's moving.
type theatre struct {
	people  map[sim.Subject]*actor
	signsAt map[sim.Subject]float64 // how high each plan's hanging

	timeline
	opening []sim.Event // the part of this command that belongs on the incoming combat stage
	camera  camera
	remains []remains // of whoever's been torn apart in this fight
	flares  []flare

	floats  []float
	fliers  []flier
	shake   float64
	flash   float64
	snapped map[sim.Subject]float64 // when someone's plan was broken

	struck   sim.Rank
	struckAt float64
	trouble  string
	troubled float64
}

// float is signs that rise up from where something happened.
type float struct {
	line  sim.Signs
	x, y  float64
	size  float64
	since float64
	on    ground
}

// flier is a card on its way somewhere.
type flier struct {
	face                 face
	x, y, turn, k        float64
	toX, toY, toTurn, tk float64
	since, takes         float64
}

// Where things are in a fight.
const (
	floor      = 696.0
	youAt      = 330.0
	youTall    = 300.0
	foeTall    = 262.0
	ranksApart = 210.0 // from one rank to the next
	drawX      = 1770.0
	discX      = 1870.0
	pilesY     = 850.0

	strolling = 235.0 // how tall you are when it isn't a fight, so you fit in with a camp or a stall
	drawnFor  = 205.0 // how tall an enemy was when the effects were drawn
	bigger    = foeTall / drawnFor
	reach     = 165 * bigger // how far from someone you stop, to hit them
)

func rankX(at sim.Rank) float64 { return 700 + ranksApart*float64(at) }

// lift is how much higher everyone stands than the floor that's painted in a hall, so there's room for your
// things under them. A tall window has room to spare, so there they stand lower, and the turns to come spread
// out over them.
const lift = 24.0

// lowered is how far down the whole stage moves.
func (a *ui) lowered() float64 {
	if !a.fighting() {
		return 0
	}
	return a.spare() - lift
}

// ceiling is the top of the window, from the stage.
func (a *ui) ceiling() float64 { return -a.spare() - a.lowered() }

// rungY is where a plan hangs, by how many turns until it lands.
func (a *ui) rungY(lands int) float64 { return a.rung(min(len(rungs), max(1, lands)) - 1) }

// rung is where one of the lines is. The first is always just over everyone's heads.
func (a *ui) rung(i int) float64 {
	return rungs[i] - 2*a.spare()*float64(i)/float64(len(rungs)-1)
}

func (a *app) you() *actor { return a.people[sim.You] }

// whoYouAre is whoever you woke up as. A scenario doesn't always say, so then it's the first.
func (a *app) whoYouAre() string {
	if id := a.view.Adventurer.ID; id != "" {
		return string(id)
	}
	return string(a.catalog.Adventurers()[0].ID)
}

// setTheStage makes everyone who should be here be here, and nobody else.
func (a *app) setTheStage() {
	if a.people == nil || !a.fighting() {
		a.people, a.signsAt, a.snapped = map[sim.Subject]*actor{}, map[sim.Subject]float64{}, map[sim.Subject]float64{}
	}
	if a.people[sim.You] == nil {
		a.people[sim.You] = a.newYou()
	}
	a.you().goal = youAt
	a.suffer(a.you(), a.view.Auras)
	here := map[sim.Subject]bool{sim.You: true}
	for _, e := range a.view.Enemies {
		here[e.Num] = true
		a.stand(e)
	}
	for who := range a.people {
		if !here[who] {
			delete(a.people, who)
		}
	}
	a.you().settle(a.mood(), a.now)
}

// mood is how you stand when nothing's happening.
func (a *runUI) mood() string {
	v := a.view
	return pick(v.BarSize > 0 && v.Exertion*10 >= v.BarSize*8 || v.Winded, "tired", "idle")
}

func (a *ui) newActor(id string, x float64, n int) *actor {
	return &actor{puppet: a.kit.puppet(id), usual: "idle", since: a.now - float64(n*370), x: x, goal: x, came: a.now}
}

// newYou is Marta if nobody's drawn you yet, because an enemy can't do what you do.
func (a *app) newYou() *actor {
	you := a.newActor(a.whoYouAre(), youAt, 0)
	you.puppet = a.kit.adventurer(a.whoYouAre())
	return you
}

func (k *kit) adventurer(id string) *look.Puppet {
	if p := k.puppet(id); p.Like == "you" {
		return p
	}
	return k.puppet("marta")
}

// stand puts an enemy in their place, and gives them the pose that suits their plan.
func (a *app) stand(e player.Enemy) {
	who := a.people[e.Num]
	if who == nil {
		who = a.newActor(string(e.ID), rankX(e.At)+120, int(e.Num))
		a.people[e.Num] = who
	}
	who.goal = rankX(e.At)
	a.suffer(who, e.Auras)
	switch {
	case slices.ContainsFunc(e.Signs, func(line sim.Signs) bool { return hasSign(line, sim.SignReeling) }):
		who.settle("reeling", a.now)
	case a.guards(a.view, e.Num):
		who.settle("guard", a.now)
	case e.Lands > 1:
		who.settle("ready", a.now)
	default:
		who.settle("idle", a.now)
	}
}

func hasSign(line sim.Signs, means string) bool {
	return slices.ContainsFunc(line, func(s sim.Sign) bool { return s.Means == means })
}

// rolling does whatever's due.
func (a *app) rolling() {
	if a.next == nil || a.fade != nil && a.fade.change != nil {
		return
	}
	if a.advance(a.dt) {
		a.arrive()
	}
}

// hurry skips to the end of whatever's playing.
func (a *app) hurry() {
	// do also calls hurry before an ordinary command, when there's nothing to skip.
	skipping := a.next != nil && a.fighting() || len(a.opening) != 0
	a.finishPlayback()
	if skipping {
		a.leaveSounds("skip")
		a.skipped = len(a.cues)
	}
	a.camera = camera{}
	if fight, ok := a.scene.(*combatScene); ok {
		fight.landDice()
	}
}

// Crossing the fade can start the opening turn. Drain that too before
// accepting another command, even when a script skips during the fade.
func (a *app) finishPlayback() {
	for {
		a.playOut()
		switch {
		case a.next != nil:
			a.arrive()
		case a.fade != nil && a.fade.change != nil:
			change := a.fade.change
			a.fade = nil
			change()
		default:
			return
		}
	}
}

// move is everything that moves by itself.
func (a *app) move() {
	for _, who := range a.people {
		who.move(a.now, a.dt, a.prefs.Still)
	}
	a.floats = slices.DeleteFunc(a.floats, func(f float) bool { return a.now-f.since > floatTakes })
	a.flares = slices.DeleteFunc(a.flares, func(f flare) bool { return f.over(a.now) })
	a.fliers = slices.DeleteFunc(a.fliers, func(f flier) bool { return a.now-f.since > f.takes })
	a.shake *= math.Pow(.5, a.dt/70)
	a.flash *= math.Pow(.5, a.dt/90)
	for _, e := range a.view.Enemies {
		a.hang(e)
	}
	a.scene.tick()
}

func (a *combatScene) tick() {
	a.camera.move(a.you(), a.dt)
	if !a.sameHand() {
		a.follow()
	}
	for i := range a.sprites {
		a.place(i)
	}
	a.moveDice()
}

// hang lets a plan down to the line it's on.
func (a *app) hang(e player.Enemy) {
	goal := a.rungY(e.Lands)
	if at, ok := a.signsAt[e.Num]; ok {
		a.signsAt[e.Num] = at + (goal-at)*min(1, a.dt/110)
		return
	}
	a.signsAt[e.Num] = goal - 200
}

func (a *playfield) jolt() (x, y float64) {
	if a.shake < .4 || !a.prefs.Shake || a.prefs.Still {
		return 0, 0
	}
	return (rand.Float64() - .5) * a.shake * 2, (rand.Float64() - .5) * a.shake
}

const floatTakes = 1150.0

// dimensions gives the same growing bounds to the sign and to effects
// making room for it, including wide damage numbers and stacks.
func (f float) dimensions(k *kit, now float64) (width, pop float64) {
	return k.signsWidth(f.line, f.size) + f.size*.7, 1 + .5*max(0, 1-(now-f.since)/130)
}

func (a *app) rise(x, y, size float64, on ground, line ...sim.Sign) {
	for _, f := range a.floats { // don't cover one that's just started
		if math.Abs(f.x-x) < 60 && a.now-f.since < 260 {
			y -= size * 1.15
		}
	}
	a.floats = append(a.floats, float{line: line, x: x, y: y, size: size, since: a.now, on: on})
}

// rising draws the signs that are floating up, and any cards that are on their way.
func (a *app) rising(p pen) {
	for _, f := range a.fliers {
		a.camera.beside(p).flier(f, a.now)
	}
	p = a.camera.through(p.to(0, a.lowered()))
	for _, f := range a.floats {
		t := (a.now - f.since) / floatTakes
		w, pop := f.dimensions(a.kit, a.now)
		q := p.faded((1-t)*3).to(f.x, f.y-74*look.Ease(t)).sized(pop)
		q.arrowed(-w/2, -f.size*.68, w, f.size*1.36, f.size*.25, faint(ink, .86))
		q.signs(f.line, 0, 0, f.size, middle, f.on)
	}
}

func (p pen) flier(f flier, now float64) {
	t := look.Ease((now - f.since) / f.takes)
	mix := func(from, to float64) float64 { return from + (to-from)*t }
	p.faded((1-(now-f.since)/f.takes)*3).to(mix(f.x, f.toX), mix(f.y, f.toY)).turned(mix(f.turn, f.toTurn)).sized(mix(f.k, f.tk)).to(0, -cardHigh/2).card(f.face)
}

// tell floats up whatever's worth knowing from outside a fight.
func (a *app) tell(events []sim.Event) {
	if a.fighting() {
		return
	}
	a.timeline = a.planEvents(events)
	a.hurry()
}
