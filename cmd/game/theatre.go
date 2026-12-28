package main

import (
	"cmp"
	"math"
	"math/rand/v2"
	"slices"

	"knifedrop/look"
	"knifedrop/player"
	"knifedrop/sim"
)

// theatre is everyone on the stage, and everything that's moving.
type theatre struct {
	shows map[sim.EventKind]func(*app, sim.Event)

	people  map[sim.Subject]*actor
	signsAt map[sim.Subject]float64 // how high each plan's hanging

	beats  []beat
	clock  float64 // how far through them it is
	ends   float64
	cursor float64 // where the next one goes

	rest    []sim.Event // what happens after whatever's being worked out
	swing   swing
	camera  camera
	remains []remains // of whoever's been torn apart in this fight

	floats  []float
	fliers  []flier
	bolts   []bolt
	sprites []*sprite
	shake   float64
	flash   float64
	snapped map[sim.Subject]float64 // when someone's plan was broken

	aimed    sim.Rank // where the last thing you did was aimed
	trouble  string
	troubled float64
}

// beat is one moment of what's being played back.
type beat struct {
	at float64
	do func()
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

// bolt is something that's been shot at you.
type bolt struct{ from, to, since float64 }

const boltTakes = 130.0

func (p pen) bolt(b bolt, now float64) {
	t := (now - b.since) / boltTakes
	if t < 0 || t > 1 {
		return
	}
	x, y := b.from+(b.to-b.from)*t, floor-122.0
	p.shape(faint(bone, .4), x, y-3, x+190, y, x, y+3)
	p.shape(ink, x-26, y, x+4, y-13, x+4, y-5, x+74, y-5, x+74, y+5, x+4, y+5, x+4, y+13)
	p.shape(bone, x-18, y, x, y-8, x, y-2, x+70, y-2, x+70, y+2, x, y+2, x, y+8)
}

// Where things are in a fight.
const (
	floor   = 696.0
	youAt   = 300.0
	youTall = 235.0
	foeTall = 205.0
	drawX   = 1770.0
	discX   = 1872.0
	pilesY  = 926.0
)

func rankX(at sim.Rank) float64 { return 700 + 215*float64(at) }

func (a *app) you() *actor { return a.people[sim.You] }

// whoYouAre is whoever you woke up as. A scenario doesn't always say, so then it's the first.
func (a *app) whoYouAre() string {
	if id := a.view.Adventurer.ID; id != "" {
		return string(id)
	}
	return string(sim.Adventurers()[0].ID)
}

// setTheStage makes everyone who should be here be here, and nobody else.
func (a *app) setTheStage() {
	if a.people == nil || a.where() != "fight" {
		a.people, a.signsAt, a.snapped = map[sim.Subject]*actor{}, map[sim.Subject]float64{}, map[sim.Subject]float64{}
	}
	if a.people[sim.You] == nil {
		a.people[sim.You] = a.newActor(a.whoYouAre(), youAt, 0)
	}
	a.you().goal = youAt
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
func (a *app) mood() string {
	v := a.view
	if v.BarSize > 0 && v.Exertion*10 >= v.BarSize*8 || v.Winded {
		return "tired"
	}
	return "idle"
}

func (a *app) newActor(id string, x float64, n int) *actor {
	return &actor{puppet: a.kit.puppet(id), usual: "idle", since: a.now - float64(n*370), x: x, goal: x, came: a.now}
}

// stand puts an enemy in their place, and gives them the pose that suits their plan.
func (a *app) stand(e player.Enemy) {
	who := a.people[e.Num]
	if who == nil {
		who = a.newActor(string(e.ID), rankX(e.At)+120, int(e.Num))
		a.people[e.Num] = who
	}
	who.goal = rankX(e.At)
	switch {
	case slices.ContainsFunc(e.Signs, func(line sim.Signs) bool { return hasSign(line, sim.SignReeling) }):
		who.settle("reeling", a.now)
	case e.Lands > 1:
		who.settle("ready", a.now)
	default:
		who.settle("idle", a.now)
	}
}

func hasSign(line sim.Signs, means string) bool {
	return slices.ContainsFunc(line, func(s sim.Sign) bool { return s.Means == means })
}

// Playing things back.

// then adds something to do at this point, and wait moves the point along.
func (t *theatre) then(do func()) { t.beats = append(t.beats, beat{t.cursor, do}) }
func (t *theatre) wait(ms float64) {
	t.cursor += ms
	t.ends = max(t.ends, t.cursor)
}

// later is for something that happens after a while, without holding anything up.
func (t *theatre) later(ms float64, do func()) {
	t.beats = append(t.beats, beat{t.cursor + ms, do})
	t.ends = max(t.ends, t.cursor+ms)
}

// direct turns what happened into what you'll see. The rules have already finished.
func (a *app) direct(events []sim.Event) {
	a.beats, a.clock, a.ends, a.cursor = nil, 0, 0, 0
	a.swing = swing{}
	for i, e := range events {
		a.rest = events[i+1:]
		a.again(e, a.rest)
		a.show(e)
	}
	a.rest = nil
	slices.SortStableFunc(a.beats, func(x, y beat) int { return cmp.Compare(x.at, y.at) })
}

// show is what you'll see and hear of one thing.
func (a *app) show(e sim.Event) {
	if noise := a.noises[e.Kind]; noise != nil {
		a.then(func() { noise(a, e) })
	}
	if show := a.shows[e.Kind]; show != nil {
		show(a, e)
	}
}

// rolling does whatever's due.
func (a *app) rolling() {
	if a.next == nil || a.fade != nil && a.fade.change != nil {
		return
	}
	a.due()
	if a.clock >= a.ends {
		a.arrive()
	}
}

// due does whatever it's time for.
func (a *app) due() {
	a.clock += a.dt
	for len(a.beats) > 0 && a.beats[0].at <= a.clock {
		do := a.beats[0].do
		a.beats = a.beats[1:]
		do()
	}
}

// playOut does everything that's left at once.
func (a *app) playOut() {
	for len(a.beats) > 0 {
		do := a.beats[0].do
		a.beats = a.beats[1:]
		do()
	}
}

// hurry skips to the end of whatever's playing.
func (a *app) hurry() {
	a.playOut()
	for a.next != nil { // walking on by yourself gives it more to play
		a.arrive()
		a.playOut()
	}
	a.camera = camera{}
	if a.fade != nil && a.fade.change != nil {
		change := a.fade.change
		a.fade = nil
		change()
	}
}

// move is everything that moves by itself.
func (a *app) move() {
	for _, who := range a.people {
		who.move(a.now, a.dt, a.prefs.Still)
	}
	a.floats = slices.DeleteFunc(a.floats, func(f float) bool { return a.now-f.since > floatTakes })
	a.bolts = slices.DeleteFunc(a.bolts, func(b bolt) bool { return a.now-b.since > boltTakes })
	a.fliers = slices.DeleteFunc(a.fliers, func(f flier) bool { return a.now-f.since > f.takes })
	a.shake *= math.Pow(.5, a.dt/70)
	a.flash *= math.Pow(.5, a.dt/90)
	for _, e := range a.view.Enemies {
		a.hang(e)
	}
	a.moveScreen()
}

// moveScreen is whatever moves on only one screen. It's here, and not where the screen's drawn,
// so that it takes as long however often that is.
func (a *app) moveScreen() {
	if a.scene != "run" {
		a.moveCell()
		a.moveEscape()
		return
	}
	switch where := a.where(); {
	case where == "fight":
		a.camera.move(a.you(), a.dt)
		a.follow()
		for i := range a.sprites {
			a.place(i)
		}
	case where == string(sim.Placing):
		a.moveStair()
	case where == "stop":
		a.walkIn(pick(a.view.Row.Visit != nil, visitorAt, stopAt))
	case a.walking():
		a.walkIn(walkAt)
	}
}

// hang lets a plan down to the line it's on.
func (a *app) hang(e player.Enemy) {
	goal := rungY(e.Lands)
	if at, ok := a.signsAt[e.Num]; ok {
		a.signsAt[e.Num] = at + (goal-at)*min(1, a.dt/110)
		return
	}
	a.signsAt[e.Num] = goal - 200
}

func (a *app) jolt() (x, y float64) {
	if a.shake < .4 || !a.prefs.Shake || a.prefs.Still {
		return 0, 0
	}
	return (rand.Float64() - .5) * a.shake * 2, (rand.Float64() - .5) * a.shake
}

const floatTakes = 1150.0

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
	p = a.camera.through(p)
	for _, b := range a.bolts {
		p.bolt(b, a.now)
	}
	for _, f := range a.floats {
		t := (a.now - f.since) / floatTakes
		pop := 1 + .5*max(0, 1-(a.now-f.since)/130)
		q := p.faded((1-t)*3).to(f.x, f.y-74*look.Ease(t)).sized(pop)
		w := a.kit.signsWidth(f.line, f.size) + f.size*.7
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
	if a.where() == "fight" {
		return
	}
	for _, e := range events {
		a.show(e)
	}
	a.hurry()
}
