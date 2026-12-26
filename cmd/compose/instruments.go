package main

import (
	"math"
	"math/rand/v2"
)

// voice plays one note. long is how many seconds it's held for, and hard is how hard it's played,
// from 0 to 1.
type voice func(r *rand.Rand, hz, long, hard float64) wave

// string is a plucked string: a burst of noise that goes round and round, losing its high notes as
// it goes. It's what a real one does.
func plucked(r *rand.Rand, hz, seconds, rings, bright float64) wave {
	period := rate / hz
	n := int(period - .5)
	apart := period - .5 - float64(n)
	tune := (1 - apart) / (1 + apart) // the part of a sample that's left over, so it's in tune
	loop := hiss(r, float64(n+1)/rate)[:n]
	loop.low(steady(600 + bright*9000))
	keeps := math.Pow(10, -3*period/(rings*rate))
	w := make(wave, samples(seconds))
	var last, was, before float64
	for i := range w {
		v := loop[i%n]
		w[i] = v
		soft := (v + last) / 2 * keeps
		last = v
		before = tune*soft + was - tune*before
		was = soft
		loop[i%n] = before
	}
	return w.high(steady(hz * .6))
}

// lute has its strings in pairs, that are never quite in tune with each other.
func lute(r *rand.Rand, hz, long, hard float64) wave {
	rings := min(3.2, 420/hz+.7)
	seconds := min(long+.5, rings)
	w := plucked(r, hz*.9992, seconds, rings, .2+hard*.45)
	w = w.plus(.004, plucked(r, hz*1.0011, seconds, rings, .15+hard*.4), .7)
	w = w.plus(0, hiss(r, .012).band(steady(2400), 1.5).shaped(dies(.001, .004)), .25*hard) // the finger
	return w.through(.75, body).shaped(held(.0008, long+.12, .16)).times(hard)
}

// dulcimer is a string hit with a small hammer, and nobody stops it ringing.
func dulcimer(r *rand.Rand, hz, long, hard float64) wave {
	seconds := min(long+2.2, 4)
	w := plucked(r, hz, seconds, 3.4, .55+hard*.4)
	w = w.plus(.002, plucked(r, hz*1.0016, seconds, 3, .8), .8)
	w = w.plus(0, struck(.08, 900, wood), .35)
	return w.shaped(held(.0005, long+1, .6)).times(hard)
}

// pizz is a bowed string, plucked with a finger. It's gone almost as soon as you hear it.
func pizz(r *rand.Rand, hz, _, hard float64) wave {
	w := plucked(r, hz, .7, .9, .1+hard*.25)
	return w.through(.7, body).shaped(held(.001, .16, .1)).times(hard)
}

// pipe is a wooden flute. You can hear the breath in it, and it takes a moment to settle.
func pipe(r *rand.Rand, hz, long, hard float64) wave {
	seconds := long + .4
	start := r.Float64() * 6
	bend := func(t float64) float64 {
		return hz * (1 - .012*math.Exp(-t/.05) + .005*min(1, t/.9)*math.Sin(2*math.Pi*4.7*t+start))
	}
	times := func(n float64) shape { return func(t float64) float64 { return bend(t) * n } }
	w := pure(seconds, bend).plus(0, pure(seconds, times(2)), .16+.14*hard).plus(0, pure(seconds, times(3)), .1*hard)
	w = w.plus(0, hiss(r, seconds).band(steady(hz*2), 3), .1)
	w = w.plus(0, hiss(r, .09).band(steady(hz*3), 1.2).shaped(dies(.012, .025)), .3*hard) // the start of the breath
	return w.shaped(held(.07, long*.94, .1)).times(hard)
}

// bass is a big gut string.
func bass(r *rand.Rand, hz, long, hard float64) wave {
	seconds := min(long+.4, 2.6)
	w := plucked(r, hz, seconds, 2.2, .06+hard*.12)
	w = w.plus(0, pure(seconds, steady(hz)).shaped(dies(.008, .5)), .45)
	return w.shaped(held(.001, long, .12)).times(hard)
}

// together is several people playing the same note, none of them quite the same.
func together(r *rand.Rand, many int, hz, seconds, apart, wobble float64) wave {
	w := make(wave, samples(seconds))
	for range many {
		off := 1 + (r.Float64()*2-1)*apart
		speed, start := 4.6+r.Float64()*1.2, r.Float64()*6
		w = w.plus(0, buzz(seconds, func(t float64) float64 {
			return hz * off * (1 + wobble*min(1, t/.5)*math.Sin(2*math.Pi*speed*t+start))
		}, r.Float64()), 1/math.Sqrt(float64(many)))
	}
	return w
}

// viol is a bowed string that sings.
func viol(r *rand.Rand, hz, long, hard float64) wave {
	seconds := long + .35
	w := together(r, 3, hz, seconds, .0022, .0045)
	w = w.plus(0, hiss(r, seconds).band(steady(hz*4), .8), .07)
	w.low(func(t float64) float64 { return 900 + hz*1.5 + 2200*hard*min(1, t/.12) })
	return w.through(.6, []formant{{290, 3, .4}, {560, 3, .4}, {1200, 2.5, .4}, {2600, 3, .2}}).shaped(held(.09, long, .11)).times(hard)
}

// chop is a bow that bites, and stops.
func chop(r *rand.Rand, hz, long, hard float64) wave {
	long = min(long*.62, .2)
	seconds := long + .22
	w := together(r, 4, hz, seconds, .003, 0)
	w = w.plus(0, hiss(r, .05).band(steady(1800), .8).shaped(dies(.002, .014)), .5)
	w.low(slides(700+3200*hard, 420+hz, .07))
	return w.through(.7, body).shaped(held(.009, long, .055)).times(hard)
}

// choir is people a long way off, with their mouths open.
func choir(vowel []formant) voice {
	return func(r *rand.Rand, hz, long, hard float64) wave {
		seconds := long + .9
		w := together(r, 6, hz, seconds, .006, .007)
		w = w.plus(0, hiss(r, seconds), .1)
		return w.low(steady(4200)).through(.06, vowel).shaped(held(.28, long, .3)).times(hard)
	}
}

// horn is low brass. It gets brighter the harder it's blown.
func horn(r *rand.Rand, hz, long, hard float64) wave {
	seconds := long + .25
	w := together(r, 3, hz, seconds, .002, .001)
	open := held(.05+.03*(1-hard), long*.9, .09)
	w.low(func(t float64) float64 { return hz*1.6 + 2600*hard*hard*open(t) })
	return w.driven(1.4).shaped(held(.03, long*.92, .07)).times(hard)
}

// drone is something very big, humming to itself.
func drone(r *rand.Rand, hz, long, hard float64) wave {
	seconds := long + 3
	w := together(r, 5, hz, seconds, .004, .001)
	speed, start := .07+r.Float64()*.06, r.Float64()*6
	w.low(func(t float64) float64 { return 210 + 130*math.Sin(2*math.Pi*speed*t+start) })
	return w.shaped(held(2.4, long, .9)).times(hard)
}

func bell(_ *rand.Rand, hz, long, hard float64) wave {
	return struck(min(long+4, 6), hz, church).times(hard)
}

// glass is a very small bell, like a music box.
func glass(_ *rand.Rand, hz, long, hard float64) wave {
	return struck(min(long+1.6, 3), hz, chime).times(hard)
}

// wind goes round the stairs.
func wind(r *rand.Rand, hz, long, hard float64) wave {
	speed, start := .11+r.Float64()*.1, r.Float64()*6
	w := hiss(r, long+3).band(func(t float64) float64 { return hz * (1 + .45*math.Sin(2*math.Pi*speed*t+start)) }, 2.2)
	return w.shaped(held(2.5, long, 1)).times(hard)
}

// Drums. How high they are is part of the drum, so they ignore the note.

func big(r *rand.Rand, _, _, hard float64) wave {
	w := pure(1.1, slides(118+30*hard, 52, .05)).shaped(dies(.001, .26))
	w = w.plus(0, pure(.5, slides(190, 96, .04)).shaped(dies(.001, .1)), .5)
	w = w.plus(0, hiss(r, .12).band(steady(900), .7).shaped(dies(.0008, .016)), .9*hard)
	w = w.plus(0, hiss(r, .5).low(steady(240)).shaped(dies(.004, .12)), .9)
	return w.driven(1.2 + hard).times(hard)
}

func skin(r *rand.Rand, _, _, hard float64) wave {
	w := pure(.4, slides(235, 168, .03)).shaped(dies(.0008, .085))
	w = w.plus(0, pure(.2, steady(168*1.593)).shaped(dies(.0008, .04)), .45)
	w = w.plus(0, hiss(r, .09).band(steady(2100), .8).shaped(dies(.0005, .013)), .9*hard)
	return w.times(hard)
}

func rim(r *rand.Rand, _, _, hard float64) wave {
	w := struck(.12, pitch("a5"), wood)
	return w.plus(0, hiss(r, .04).high(steady(2500)).shaped(dies(.0004, .006)), .4).times(hard)
}

func shaker(r *rand.Rand, _, _, hard float64) wave {
	return hiss(r, .1).band(steady(6200), 1.1).shaped(hump(.022, .085)).times(hard)
}

// drip is one drop of water, a long way down.
func drip(_ *rand.Rand, hz, _, hard float64) wave {
	return pure(.16, func(t float64) float64 { return hz * (1 + 2.4*t) }).shaped(dies(.002, .035)).times(hard)
}

// crackle is one spark from a fire.
func crackle(r *rand.Rand, _, _, hard float64) wave {
	hz := 900 + r.Float64()*3800
	return hiss(r, .03).band(steady(hz), 2.5).shaped(dies(.0004, .003+r.Float64()*.006)).times(hard * hard)
}

func embers(r *rand.Rand, _, long, hard float64) wave {
	return hiss(r, long+2).band(steady(260), .6).shaped(held(1.5, long, .8)).times(hard)
}
