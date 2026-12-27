package main

import (
	"math"
	"math/rand/v2"
)

// voices is what you hear from everyone as they go down. They're made in families, so a big rat
// sounds like a rat that's bigger.
func voices() []effect {
	who := func(name string, loud float64, make func(r *rand.Rand) wave) effect {
		return effect{"people/" + name, loud, 1, make}
	}
	return []effect{
		who("rat", -22, squeaks(1, 2)),
		who("giant_rat", -20, squeaks(.62, 2)),
		who("plague_rat", -21, squeaks(.85, 3)),
		who("brood_rat", -21, squeaks(.72, 4)),

		who("skeleton", -19, bones(1, 11)),
		who("skeleton_warrior", -19, bones(.9, 13)),
		who("skeleton_brute", -17, bones(.62, 15)),
		who("skeleton_mage", -20, bones(1.25, 10)),
		who("archer", -20, bones(1.12, 10)),
		who("drummer", -18, func(r *rand.Rand) wave {
			return skin(r, 0, 0, 1).plus(.1, bones(1, 9)(r), 1).plus(.3, skin(r, 0, 0, .7), .8)
		}),

		who("ghoul", -18, moans(118, 72, .8, aah)),
		who("crawler", -21, func(r *rand.Rand) wave {
			return scatter(r, 9, .3, func(int) wave { return tap(r, 700+r.Float64()*700) })
		}),
		who("gravedigger", -18, moans(98, 58, .9, ooh)),
		who("drowned", -19, func(r *rand.Rand) wave { return moans(260, 150, .7, ooh)(r).plus(.2, bubbles(r), .7) }),

		who("hound", -16, snarls(1)),
		who("whelp", -19, snarls(1.7)),
		who("stalker", -17, snarls(.8)),

		who("ogre", -14, func(r *rand.Rand) wave { return growl(r, 1, 88, 48, 1).plus(.75, thump(r, 2.5), 1) }),
		who("goblin", -19, moans(330, 190, .35, eeh)),
		who("goblin_slinger", -19, moans(380, 230, .32, eeh)),
		who("champion", -17, moans(120, 78, .55, ooh)),
		who("poacher", -19, moans(150, 92, .45, aah)),
		who("butcher", -14, func(r *rand.Rand) wave { return growl(r, .9, 104, 56, 1).plus(.68, thump(r, 2.2), 1) }),
		who("stormcaller", -20, bones(1.4, 10)),
		who("cutthroat", -19, moans(170, 105, .4, aah)),
		who("cinder", -19, func(r *rand.Rand) wave { return flames(r).shaped(dies(.01, .2)).plus(0, struck(.3, 1700, chime), .3) }),

		who("bone_king", -12, func(r *rand.Rand) wave {
			return growl(r, 1.6, 78, 36, .9).plus(.3, bones(.6, 26)(r), .9).inside(1, 2.6, .3)
		}),
		who("abbess", -13, func(r *rand.Rand) wave {
			return moans(420, 130, 1.5, aah)(r).plus(0, moans(445, 122, 1.6, ooh)(r), .8).plus(.6, bubbles(r), .5).inside(1, 3, .4)
		}),
		who("furnace", -12, func(r *rand.Rand) wave {
			w := struck(1.6, 92, plate).plus(0, struck(1.4, 137, plate), .8).plus(.05, flames(r), 1)
			return w.plus(.1, growl(r, 1.4, 60, 30, 1), .7).plus(.6, scatter(r, 9, .8, func(int) wave { return struck(.5, 300+r.Float64()*700, plate) }), .5).inside(1, 2.4, .3)
		}),
	}
}

func squeaks(high float64, many int) func(r *rand.Rand) wave {
	return func(r *rand.Rand) wave {
		var w wave
		for n := range many {
			hz := high * (2300 + r.Float64()*700)
			long := .1 + .05*r.Float64()
			one := pure(long, func(t float64) float64 { return hz * (1 + .5*math.Sin(math.Pi*t/long) - .25*t/long) })
			one = one.plus(0, buzz(long, steady(hz*.5), 0).band(steady(hz*1.4), 3), .35)
			w = w.plus(float64(n)*.115, one.shaped(hump(long*.3, long)), 1-.15*float64(n))
		}
		return w.inside(.5, .5, .15)
	}
}

func bones(high float64, many int) func(r *rand.Rand) wave {
	return func(r *rand.Rand) wave {
		w := scatter(r, many, .42, func(int) wave {
			return struck(.12, high*(520+r.Float64()*1300), wood).plus(0, hiss(r, .01).shaped(dies(.0003, .002)), .3)
		})
		return w.inside(.7, .8, .2)
	}
}

// throat is a voice, falling from one note to another. rough is how much of a growl is in it.
func throat(r *rand.Rand, seconds, from, to, rough float64, vowel []formant) wave {
	shaky := hiss(r, seconds).low(steady(14))
	n := 0
	w := buzz(seconds, func(t float64) float64 {
		n = min(n+1, len(shaky)-1)
		return from*math.Pow(to/from, t/seconds) + from*shaky[n]*1.1
	}, 0)
	w = w.plus(0, hiss(r, seconds), .22+.2*rough)
	flutter := 24 + r.Float64()*8
	w = w.shaped(func(t float64) float64 { return 1 - rough*.5*(1+math.Sin(2*math.Pi*flutter*t)) })
	return w.through(.08, vowel).shaped(hump(seconds*.22, seconds))
}

func moans(from, to, seconds float64, vowel []formant) func(r *rand.Rand) wave {
	return func(r *rand.Rand) wave { return throat(r, seconds, from, to, .25, vowel).inside(.8, 1, .25) }
}

func growl(r *rand.Rand, seconds, from, to, rough float64) wave {
	low := []formant{{260, 3, 1}, {620, 4, .8}, {1350, 5, .4}, {2500, 5, .15}}
	w := throat(r, seconds, from, to, rough, low).plus(0, throat(r, seconds, from*1.51, to*1.47, rough, low), .5)
	return w.times(1/max(.1, slicesMax(w.moments(.05)))).driven(1.6).inside(.9, 1.2, .2)
}

func snarls(high float64) func(r *rand.Rand) wave {
	return func(r *rand.Rand) wave {
		return growl(r, .42, 150*high, 105*high, .8).plus(.34, throat(r, .3, 520*high, 300*high, .1, aah), .8)
	}
}
