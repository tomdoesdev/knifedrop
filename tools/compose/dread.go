package main

import (
	"math"
	"math/rand/v2"
	"slices"
)

// Everything in here is for making you feel that something's wrong. Some of them are instruments,
// and some are what the effects are made from.

// iron rings for much longer than plate, and its notes fight each other.
var iron = []partial{{1, 1, .9}, {1.34, .6, .8}, {1.83, .8, .6}, {2.41, .7, .5}, {3.17, .5, .35}, {4.6, .4, .2}, {6.9, .25, .1}}

// mouths are the shapes that a whisper goes through.
var mouths = [][]formant{aah, ooh, eeh, {{560, 5, 1}, {1700, 8, .6}, {2500, 9, .3}}}

// evened makes the loudest moment of something this strong, so that layers can be mixed by number.
// The lowest notes count for a little, or else something with nothing but those would be enormous.
func (w wave) evened(to float64) wave {
	low := slicesMax(strengths(w, .05)) * .35
	return w.times(to / max(1e-6, low, slicesMax(w.moments(.05))))
}

// Layers for effects.

// under is something you feel more than hear. It's pushed hard, so that small speakers have some of
// it to play.
func under(seconds, from, to float64) wave {
	return pure(seconds, slides(from, to, seconds/3)).shaped(hump(seconds*.2, seconds)).driven(2.4)
}

// squelch is wet, and it's better not to know what it is.
func squelch(r *rand.Rand) wave {
	w := scatter(r, 8, .18, func(int) wave {
		hz := 240 + r.Float64()*700
		return hiss(r, .07).band(func(t float64) float64 { return hz * (1 + 9*t) }, 5).shaped(hump(.02, .07))
	})
	return w.plus(0, hiss(r, .22).band(slides(900, 220, .05), 1.4).shaped(dies(.003, .05)), .7).evened(.3)
}

// whisper is somebody close by, saying nothing you could repeat.
func whisper(r *rand.Rand, seconds float64) wave {
	var w wave
	for at := 0.0; at < seconds; {
		long := .07 + r.Float64()*.16
		w = w.plus(at, syllable(r, long), .4+.6*r.Float64())
		at += long * (.6 + .9*r.Float64())
	}
	return w.shaped(hump(seconds*.45, seconds+.3)).evened(.3)
}

func syllable(r *rand.Rand, long float64) wave {
	w := hiss(r, long).through(.02, mouths[r.IntN(len(mouths))])
	if r.IntN(3) == 0 {
		w = w.plus(0, hiss(r, .06).band(steady(5200), 2).shaped(hump(.03, .06)), .5)
	}
	return w.shaped(hump(long*.3, long))
}

// tinnitus is what's left when everything else has been knocked out of your head.
func tinnitus(seconds float64) wave {
	return pure(seconds, steady(3150)).plus(0, pure(seconds, steady(3163)), .8).shaped(dies(.05, seconds*.3))
}

// inhuman gives a voice a second one that isn't quite in the same throat.
func (w wave) inhuman(hz float64) wave {
	other := slices.Clone(w)
	for i := range other {
		other[i] *= math.Sin(2 * math.Pi * hz * float64(i) / rate)
	}
	return w.plus(0, other, .9)
}

// Instruments.

// pounding is your own heart, once for each note.
func pounding(r *rand.Rand, _, _, hard float64) wave { return heart(r).times(hard) }

// whispers is a whisper for as long as the note is.
func whispers(r *rand.Rand, _, long, hard float64) wave { return whisper(r, long).times(hard) }

// wail is one bowed string, alone. It has to feel for each note.
func wail(r *rand.Rand, hz, long, hard float64) wave {
	seconds := long + .4
	speed, start := 4.9+r.Float64()*.7, r.Float64()*6
	bend := func(t float64) float64 {
		return hz * (1 - .035*math.Exp(-t/.05)) * (1 + .008*min(1, t/.8)*math.Sin(2*math.Pi*speed*t+start))
	}
	w := buzz(seconds, bend, r.Float64()).plus(0, buzz(seconds, func(t float64) float64 { return bend(t) * 1.0014 }, r.Float64()), .5)
	w = w.plus(0, hiss(r, seconds).band(steady(hz*5), .7), .16)
	w.low(func(t float64) float64 { return 700 + hz*1.4 + 1700*hard*min(1, t/.3) })
	return w.through(.5, []formant{{270, 3, .5}, {520, 3, .5}, {1100, 2.5, .4}, {2300, 3, .15}}).shaped(held(.12, long, .14)).times(hard)
}

// organ has been standing in the damp for a very long time.
func organ(r *rand.Rand, hz, long, hard float64) wave {
	seconds := long + .7
	w := hiss(r, seconds).band(steady(hz*3), 1).times(.05)
	for _, p := range []partial{{ratio: .5, loud: .5}, {ratio: 1, loud: 1}, {ratio: 2, loud: .55}, {ratio: 3, loud: .3}, {ratio: 4, loud: .28}, {ratio: 6, loud: .1}} {
		off := 1 + (r.Float64()-.5)*.003
		w = w.plus(0, pure(seconds, steady(hz*p.ratio*off)), p.loud)
	}
	return w.driven(.5).shaped(held(.14, long, .2)).times(hard)
}

// maw is brass that's too low, and has something else breathing through it.
func maw(r *rand.Rand, hz, long, hard float64) wave {
	seconds := long + .9
	w := together(r, 6, hz, seconds, .007, .003).plus(0, together(r, 3, hz/2, seconds, .004, 0), .4)
	w = w.plus(0, together(r, 2, hz*1.0595, seconds, .004, 0), .22) // a semitone up, where it doesn't belong
	open := held(.1, long*.55, .4)
	w.low(func(t float64) float64 { return hz*1.8 + 2500*hard*hard*open(t) })
	return w.driven(2.2).shaped(held(.03, long*.8, .3)).times(hard)
}

// chant is a lot of men a long way down, who all believe in something. Their mouths open and close.
func chant(r *rand.Rand, hz, long, hard float64) wave {
	seconds := long + 1.2
	speed, start := .19+r.Float64()*.12, r.Float64()*6
	w := together(r, 6, hz, seconds, .007, .005).plus(0, together(r, 3, hz/2, seconds, .006, 0), .3)
	w = w.plus(0, hiss(r, seconds), .08)
	open := slices.Clone(w).band(func(t float64) float64 { return 560 + 290*math.Sin(2*math.Pi*speed*t+start) }, 5)
	nose := slices.Clone(w).band(steady(2350), 8)
	return w.band(steady(240), 2).plus(0, open, .9).plus(0, nose, .14).shaped(held(.5, long, .4)).times(hard)
}

// crawl is a room full of strings that start on one note, and creep away from it.
func crawl(r *rand.Rand, hz, long, hard float64) wave {
	const many = 9
	seconds := long + .8
	w := make(wave, samples(seconds))
	for n := range many {
		apart := (float64(n) - many/2) * .8 / 12
		shake := 5 + r.Float64()*3
		w = w.plus(0, buzz(seconds, func(t float64) float64 {
			return hz * math.Pow(2, apart*min(1, t/long)) * (1 + .007*math.Sin(2*math.Pi*shake*t))
		}, r.Float64()), .33)
	}
	w.low(func(t float64) float64 { return 420 + 2700*hard*min(1, t/long) })
	return w.through(.6, body).shaped(held(long*.85, long, .22)).times(hard)
}

// shiver is a bow going back and forth too fast, close to the bridge.
func shiver(r *rand.Rand, hz, long, hard float64) wave {
	seconds := long + .4
	speed := 11 + r.Float64()*2
	w := together(r, 4, hz, seconds, .006, 0).plus(0, hiss(r, seconds).band(steady(hz*3), 1), .3)
	w = w.high(steady(hz * 1.1)).low(steady(4200))
	return w.shaped(func(t float64) float64 { return 1 - .75*math.Abs(math.Sin(math.Pi*speed*t)) }).shaped(held(.25, long, .15)).times(hard)
}

// scraped is a bow on the edge of a big sheet of metal. Each part of it comes and goes by itself.
func scraped(r *rand.Rand, hz, long, hard float64) wave {
	seconds := long + 1.5
	w := make(wave, samples(seconds))
	for _, ratio := range []float64{1, 1.41, 2.09, 2.83, 3.77, 5.12} {
		speed, start := .15+r.Float64()*.5, r.Float64()*6
		one := pure(seconds, func(t float64) float64 { return hz * ratio * (1 + .012*math.Sin(2*math.Pi*speed*.7*t+start)) })
		w = w.plus(0, one.shaped(func(t float64) float64 { return math.Pow(.5+.5*math.Sin(2*math.Pi*speed*t+start), 2) }), 1/math.Sqrt(ratio))
	}
	w = w.plus(0, hiss(r, seconds).band(steady(hz*2.83), 9), .4)
	return w.shaped(held(long*.4, long, .5)).times(hard)
}

// endless is always falling, and never gets any lower. Every octave of it slides down together, and
// as one goes quiet at the bottom, another comes in at the top. It falls one octave in each note, so
// the next one starts exactly where this one got to.
func endless(_ *rand.Rand, hz, long, hard float64) wave {
	const octaves = 6
	seconds := long + 3
	w := make(wave, samples(seconds))
	for n := range octaves {
		high := func(t float64) float64 { return math.Mod(float64(n)-t/long+octaves, octaves) }
		one := pure(seconds, func(t float64) float64 { return hz * math.Pow(2, high(t)) })
		w = w.plus(0, one.shaped(func(t float64) float64 { return math.Exp(-math.Pow((high(t)-2.6)/1.15, 2)) }), 1)
	}
	return w.shaped(held(2.4, long, .9)).times(hard)
}

// asleep is something enormous, breathing in and then out. Let it sleep.
func asleep(r *rand.Rand, _, long, hard float64) wave {
	in, out := hump(long*.26, long*.4), hump(long*.12, long*.5)
	air := hiss(r, long).band(func(t float64) float64 { return 210 + 260*in(t) - 60*out(max(0, t-long*.48)) }, 1.1)
	return air.shaped(func(t float64) float64 {
		snore := 1 - .45*(1+math.Sin(2*math.Pi*17*t))/2
		return .7*in(t) + pick(t < long*.48, 0, out(t-long*.48)*snore)
	}).times(hard)
}

// warped is a music box that's been underwater. No two notes are out by the same amount.
func warped(r *rand.Rand, hz, long, hard float64) wave {
	off := 1 + (r.Float64()-.6)*.022
	w := glass(r, hz*off, long, hard)
	return w.plus(0, struck(.04, 1700, wood), .12*hard) // the comb
}

// Drums, which ignore the note.

// doom is a drum that needs two people to lift it.
func doom(r *rand.Rand, _, _, hard float64) wave {
	w := pure(1.8, slides(100+34*hard, 39, .065)).shaped(dies(.001, .38))
	w = w.plus(0, pure(.8, slides(176, 80, .05)).shaped(dies(.001, .15)), .6)
	w = w.plus(0, hiss(r, .16).band(steady(680), .7).shaped(dies(.0008, .02)), 1.2*hard)
	w = w.plus(0, hiss(r, .9).low(steady(210)).shaped(dies(.005, .2)), 1)
	return w.driven(1.7 + hard).times(hard)
}

// anvil is a hammer on something that used to be part of a door.
func anvil(r *rand.Rand, _, _, hard float64) wave {
	w := struck(1.3, 164+r.Float64()*6, iron).shaped(dies(.0004, .22))
	w = w.plus(0, hiss(r, .06).high(steady(1800)).shaped(dies(.0003, .008)), 1.2*hard)
	return w.driven(1.4).times(hard)
}

// shackles are links knocking together. You've still got yours on.
func shackles(r *rand.Rand, _, _, hard float64) wave {
	w := struck(.12, 1500+r.Float64()*900, plate).shaped(dies(.0004, .014))
	return w.plus(.011+r.Float64()*.01, struck(.12, 2100+r.Float64()*900, plate).shaped(dies(.0004, .02)), .7).times(hard)
}

// knock is on the other side of the wall.
func knock(r *rand.Rand, _, _, hard float64) wave {
	return struck(.25, 128+r.Float64()*14, wood).plus(0, thump(r, 1.2), .5).low(steady(900)).times(hard)
}
