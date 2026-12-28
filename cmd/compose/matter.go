package main

import (
	"math"
	"math/rand/v2"
	"slices"
)

// Everything in here is what the effects are made of: iron, stone, bone, fire, and whatever's
// further in.

// Putting layers together.

// layer is one sound inside another. loud is next to the others, however it was made.
type layer struct {
	at, loud float64
	sound    wave
}

func stack(layers ...layer) wave {
	var w wave
	for _, l := range layers {
		w = w.plus(l.at, l.sound.evened(.3), l.loud)
	}
	return w
}

// crushed pushes the whole of a sound together, until it's one heavy thing and not a lot of layers.
func (w wave) crushed(k float64) wave {
	most := 1e-6
	for _, v := range w {
		most = max(most, math.Abs(v))
	}
	return w.times(1 / most).driven(k)
}

// slowed plays it slower, so it's lower and longer, as if it were bigger.
func (w wave) slowed(k float64) wave {
	return made(w.seconds()*k, func(t float64) float64 { return w.between(t / k) })
}

// sickly bends it in and out of tune, as if you couldn't hear straight. deep is in seconds.
func (w wave) sickly(deep, speed float64) wave {
	was := slices.Clone(w)
	return made(w.seconds(), func(t float64) float64 { return was.between(t + deep*math.Sin(2*math.Pi*speed*t)) })
}

// between is what it is at any moment, even in the middle of a sample.
func (w wave) between(t float64) float64 {
	at := t * rate
	i := int(math.Floor(at))
	if i < 0 || i+1 >= len(w) {
		return 0
	}
	part := at - float64(i)
	return w[i]*(1-part) + w[i+1]*part
}

// distant is only the echoes of something, from a long way down.
func (w wave) distant(muffled float64) wave {
	left, right := newRoom(2.2, 3.5, .6).echoes(slices.Clone(w).low(steady(muffled)), 2)
	return left.plus(0, right, 1)
}

// drift wanders between -1 and 1, and never the same way twice.
func drift(r *rand.Rand, speed float64) shape {
	points := make([]float64, 97)
	for i := range points {
		points[i] = r.Float64()*2 - 1
	}
	return func(t float64) float64 {
		at := t * speed
		i, part := int(at), at-math.Floor(at)
		smooth := part * part * (3 - 2*part)
		return points[i%97]*(1-smooth) + points[(i+1)%97]*smooth
	}
}

// Iron.

// metal is iron being hit. It rings with a lot of notes that have nothing to do with each other, and
// they're different every time, because you never hit it in the same place.
func metal(r *rand.Rand, seconds, hz float64, many int, fall float64) wave {
	w := make(wave, samples(seconds))
	for n := range many {
		up := math.Pow(1+float64(n)*.62, 1.18) * (.93 + .14*r.Float64())
		if hz*up > rate*.4 {
			break
		}
		w.ring(hz*up, (.3+r.Float64())/math.Pow(up, .5), fall*(.4+r.Float64())/math.Pow(up, .7), r.Float64()*2*math.Pi)
	}
	w = w.plus(0, hiss(r, .03).band(steady(hz*6), .7).shaped(dies(.0003, .004)), 2)
	return w.shaped(func(t float64) float64 { return min(1, t/.0005) }).eased()
}

// ring adds one note that dies away.
func (w wave) ring(hz, loud, fall, start float64) {
	keep := math.Exp(-1 / (fall * rate))
	across, up := math.Cos(2*math.Pi*hz/rate)*keep, math.Sin(2*math.Pi*hz/rate)*keep
	x, y := loud*math.Cos(start), loud*math.Sin(start)
	for i := range w {
		w[i] += y
		x, y = x*across-y*up, x*up+y*across
	}
}

// link is one link of a chain that was made to hold something bigger than you.
func link(r *rand.Rand, hz float64) wave {
	w := metal(r, .3, hz, 16, .05).plus(0, metal(r, .2, hz*.31, 5, .03), 1.2)
	return w.plus(0, hiss(r, .02).band(steady(hz*2.5), .8).shaped(dies(.0003, .003)), .8)
}

// links is a lot of them, falling over each other in bunches.
func links(r *rand.Rand, many int, hz float64) wave {
	var w wave
	at := 0.0
	for range many {
		w = w.plus(at, link(r, hz*(.7+.8*r.Float64())), .15+.85*math.Pow(r.Float64(), 2))
		at += .003 + .1*math.Pow(r.Float64(), 3)
	}
	return w
}

// dragged is something heavy being pulled over stone.
func dragged(r *rand.Rand, seconds, hz float64) wave {
	grip, skips := drift(r, 26), drift(r, 90)
	w := hiss(r, seconds).band(steady(hz), .9).plus(0, hiss(r, seconds).band(steady(hz*3.7), 1.3), .35)
	w = w.shaped(func(t float64) float64 { return math.Pow(.5+.5*grip(t), 2) * (.55 + .45*skips(t)) })
	return w.shaped(hump(seconds*.4, seconds))
}

// groan is a hinge, or anything else that doesn't want to move. It grips and lets go, over and over,
// and everything it's fixed to shakes. hz is how big that is.
func groan(r *rand.Rand, seconds, from, to, hz float64) wave {
	pull, slips := drift(r, 11), drift(r, 19)
	w := buzz(seconds, func(t float64) float64 {
		return from * math.Pow(to/from, t/seconds) * (1 + .22*pull(t))
	}, 0).plus(0, hiss(r, seconds), .12)
	w = w.shaped(func(t float64) float64 { return .35 + .65*math.Pow(.5+.5*slips(t), 1.5) })
	var shakes []formant
	for n := range 11 {
		up := math.Pow(1+float64(n)*.55, 1.15) * (.95 + .1*r.Float64())
		shakes = append(shakes, formant{hz * up, 16, 1 / math.Pow(up, .45)})
	}
	return w.through(.02, shakes).shaped(hump(seconds*.7, seconds))
}

// clang is iron meeting iron, with a wall behind it.
func clang(r *rand.Rand, hz, fall float64) wave {
	return stack(layer{0, 1, metal(r, fall*5, hz, 34, fall)}, layer{0, .7, thump(r, 1.8)}, layer{.001, .4, metal(r, .3, hz*3.3, 12, .04)}).crushed(1.8)
}

// slam is a very big door.
func slam(r *rand.Rand) wave {
	return stack(layer{0, 1, doom(r, 0, 0, 1)}, layer{0, .8, metal(r, 2.4, 54, 44, .7)}, layer{.004, .7, thump(r, 3)}, layer{.05, .3, links(r, 12, 420)}).crushed(2)
}

// Bone, and what's on it.

// snap is something in a body that only breaks once.
func snap(r *rand.Rand, heavy float64) wave {
	var w wave
	at := 0.0
	for range 7 {
		crack := hiss(r, .05).band(steady((500+1900*r.Float64())/heavy), 6).shaped(dies(.0003, .007*heavy))
		w = w.plus(at, crack, .3+.7*r.Float64())
		at += .002 + .022*r.Float64()
	}
	return w.crushed(3)
}

// gore is a snap, and everything that was round it.
func gore(r *rand.Rand, heavy float64) wave {
	return stack(layer{0, 1, thump(r, heavy)}, layer{0, .8, snap(r, heavy*.7)}, layer{.008, .6, squelch(r).slowed(1.3)}, layer{0, .5, under(.45, 96, 38)}).crushed(1.8)
}

// Fire.

// catches is oil going up all at once, and the dark getting out of the way.
func catches(r *rand.Rand) wave {
	burst := hiss(r, .7).low(slides(2600, 260, .16)).shaped(dies(.03, .16))
	return stack(layer{0, 1, burst}, layer{0, .8, pure(.6, slides(130, 40, .1)).shaped(dies(.02, .14)).driven(2)}, layer{.08, .6, burning(r, 1.1)})
}

// burning is a fire that's hungry. It flutters, and it spits.
func burning(r *rand.Rand, seconds float64) wave {
	gusts, flutters := drift(r, 9), drift(r, 34)
	w := hiss(r, seconds).low(steady(520)).plus(0, hiss(r, seconds).band(steady(1500), .8), .14)
	w = w.shaped(func(t float64) float64 { return (.6 + .4*gusts(t)) * (.7 + .3*flutters(t)) }).evened(.3)
	spits := scatter(r, int(20*seconds), seconds*.85, func(int) wave { return crackle(r, 0, 0, 1) }).evened(.3)
	return w.plus(0, spits, .7).shaped(hump(seconds*.25, seconds))
}

// What's further in.

// skitter is a lot of small legs, getting out of the light.
func skitter(r *rand.Rand, seconds float64) wave {
	var w wave
	for at := 0.0; at < seconds; at += .05 + .11*r.Float64() {
		for n := range 3 + r.IntN(4) {
			leg := struck(.03, 900+1500*r.Float64(), wood).plus(0, hiss(r, .01).high(steady(2000)).shaped(dies(.0003, .0015)), .5)
			w = w.plus(at+float64(n)*(.014+.006*r.Float64()), leg, (1-at/seconds*.85)*(.4+.6*r.Float64()))
		}
	}
	return w
}

// inhaled is air rushing towards something that's about to happen.
func inhaled(r *rand.Rand, seconds, from, to float64) wave {
	w := hiss(r, seconds).band(func(t float64) float64 { return from * math.Pow(to/from, t/seconds) }, 1.2)
	return w.shaped(func(t float64) float64 { return math.Pow(t/seconds, 2.5) }).eased()
}

// horror is a voice that you'd rather not have heard, a long way off.
func horror(r *rand.Rand, seconds, from, to float64) wave {
	w := throat(r, seconds, from, to, .4, aah).plus(.05, throat(r, seconds, from*.53, to*.47, .7, ooh), .8)
	return w.inhuman(from*.31).sickly(.004, 3.1).distant(1300)
}

// flies are on it already.
func flies(r *rand.Rand, seconds float64) wave {
	w := make(wave, samples(seconds))
	for range 4 {
		wanders, nears := drift(r, 7), drift(r, 4)
		high := 150 + 90*r.Float64()
		one := buzz(seconds, func(t float64) float64 { return high * (1 + .16*wanders(t)) }, r.Float64())
		w = w.plus(0, one.shaped(func(t float64) float64 { return math.Pow(.5+.5*nears(t), 2) }), .5)
	}
	return w.band(steady(900), .8).shaped(hump(seconds*.4, seconds))
}

// tentacle is something wet, and strong, letting go of a wall.
func tentacle(r *rand.Rand, seconds float64) wave {
	sucks := scatter(r, 9, seconds*.8, func(int) wave { return drip(r, 150+260*r.Float64(), 0, 1).slowed(1.6) })
	return stack(layer{0, 1, squelch(r).slowed(1.8)}, layer{.03, .7, sucks}, layer{0, .5, dragged(r, seconds, 240)})
}
