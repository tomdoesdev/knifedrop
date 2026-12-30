package main

import (
	"math"
	"math/rand/v2"
)

// voices is what you hear from everyone as they go down. They're made in families, so a big rat
// sounds like a rat that's bigger. None of them sound as if there's only one thing in there.
func voices() []effect {
	who := func(name string, loud float64, where place, make func(r *rand.Rand) wave) effect {
		return effect{"people/" + name, loud, 1, where, make}
	}
	return []effect{
		who("rat", -19, dungeon, squeals(.62, 2)),
		who("giant_rat", -17, dungeon, squeals(.36, 2)),
		who("plague_rat", -18, dungeon, func(r *rand.Rand) wave {
			return stack(layer{0, 1, squeals(.48, 3)(r)}, layer{.1, .7, tentacle(r, .4)}, layer{.05, .5, flies(r, .7)})
		}),
		who("brood_rat", -17, dungeon, func(r *rand.Rand) wave {
			return stack(layer{0, 1, squeals(.38, 4)(r)}, layer{.08, .6, squeals(.8, 7)(r)}, layer{.2, .6, skitter(r, .7)})
		}),

		who("skeleton", -17, dungeon, bones(.62, 13)),
		who("skeleton_warrior", -17, dungeon, func(r *rand.Rand) wave {
			return stack(layer{0, 1, bones(.54, 15)(r)}, layer{.12, .6, clang(r, 210, .1)})
		}),
		who("skeleton_brute", -14, dungeon, func(r *rand.Rand) wave {
			return stack(layer{0, 1, bones(.36, 19)(r)}, layer{0, .7, snap(r, 3)}, layer{.32, .9, thump(r, 3)})
		}),
		who("skeleton_mage", -17, vault, func(r *rand.Rand) wave {
			return stack(layer{0, 1, bones(.72, 12)(r)}, layer{0, .8, whisper(r, 1.1)}, layer{.1, .5, horror(r, .9, 300, 120)})
		}),
		who("archer", -18, dungeon, func(r *rand.Rand) wave {
			return stack(layer{0, 1, bones(.7, 12)(r)}, layer{0, .5, plucked(r, 58, .5, .5, .5).shaped(dies(.0005, .1))})
		}),
		who("drummer", -16, vault, func(r *rand.Rand) wave {
			return stack(layer{0, 1, doom(r, 0, 0, .9)}, layer{.1, .8, bones(.6, 11)(r)}, layer{.4, .7, doom(r, 0, 0, .6)})
		}),

		who("ghoul", -15, dungeon, moans(82, 38, 1.2, .8, aah)),
		who("crawler", -17, dungeon, func(r *rand.Rand) wave {
			return stack(layer{0, 1, skitter(r, .7)}, layer{.05, .9, tentacle(r, .6)}, layer{.1, .5, squeals(.3, 2)(r)})
		}),
		who("gravedigger", -15, dungeon, func(r *rand.Rand) wave {
			return stack(layer{0, 1, moans(70, 34, 1.3, .8, ooh)(r)}, layer{.5, .6, dragged(r, .5, 340)})
		}),
		who("drowned", -16, vault, func(r *rand.Rand) wave {
			return stack(layer{0, 1, moans(160, 64, 1.2, .5, ooh)(r)}, layer{.1, .9, bubbles(r)})
		}),

		who("hound", -14, dungeon, snarls(.62)),
		who("whelp", -17, dungeon, snarls(1.05)),
		who("stalker", -15, vault, func(r *rand.Rand) wave {
			return stack(layer{0, 1, snarls(.5)(r)}, layer{.1, .6, whisper(r, 1)}, layer{.2, .5, horror(r, 1, 380, 90)})
		}),

		who("ogre", -12, dungeon, func(r *rand.Rand) wave {
			return stack(layer{0, 1, growl(r, 1.3, 58, 27, 1)}, layer{.95, 1.1, gore(r, 3.4)}, layer{.95, .8, doom(r, 0, 0, .9)})
		}),
		who("goblin", -17, dungeon, moans(196, 92, .6, .8, eeh)),
		who("goblin_slinger", -17, dungeon, moans(235, 120, .55, .8, eeh)),
		who("champion", -14, dungeon, func(r *rand.Rand) wave {
			return stack(layer{0, 1, moans(84, 46, 1, .8, ooh)(r)}, layer{.6, .8, clang(r, 115, .2)})
		}),
		who("poacher", -17, dungeon, moans(106, 54, .8, .7, aah)),
		who("butcher", -12, dungeon, func(r *rand.Rand) wave {
			return stack(layer{0, 1, growl(r, 1.2, 68, 32, 1)}, layer{.2, .7, squelch(r).slowed(1.8)}, layer{.85, 1.1, gore(r, 3)}, layer{.9, .5, clang(r, 190, .12)})
		}),
		who("stormcaller", -16, vault, func(r *rand.Rand) wave {
			return stack(layer{0, 1, bones(.8, 12)(r)}, layer{.05, .7, zap(r)}, layer{.1, .5, horror(r, 1, 340, 100)})
		}),
		who("cutthroat", -17, dungeon, func(r *rand.Rand) wave {
			return stack(layer{0, 1, moans(118, 60, .7, .8, aah)(r)}, layer{.05, .8, wet(r)})
		}),
		who("cinder", -16, dungeon, func(r *rand.Rand) wave {
			return stack(layer{0, 1, catches(r)}, layer{0, .6, whisper(r, .7)}, layer{.05, .7, horror(r, .7, 500, 210)})
		}),

		// The Keepers. Each has something of its own under the roar, so you know which one it was.
		who("bone_king", -10, vault, func(r *rand.Rand) wave {
			return ending(stack(
				layer{0, 1, growl(r, 2.1, 52, 22, 1).inhuman(37)}, layer{.2, .5, under(1.7, 80, 31)}, layer{.3, 1, bones(.32, 32)(r)},
				layer{.4, .7, snap(r, 4)}, layer{1.1, .9, bones(.24, 18)(r)}, layer{1.2, .9, slam(r)},
			))
		}),
		who("abbess", -11, abyss, func(r *rand.Rand) wave {
			said := func(name string) wave { return chant(r, pitch(name), 1.5, .9) }
			return ending(stack(
				layer{0, 1, moans(330, 74, 2, .5, aah)(r)}, layer{0, .8, moans(350, 70, 2.1, .5, ooh)(r)}, layer{.3, .5, said("d3")}, layer{.3, .5, said("eb3")},
				layer{.3, .5, said("ab2")}, layer{.6, .8, bubbles(r)}, layer{.9, .7, tentacle(r, 1)},
			).sickly(.005, 1.7))
		}),
		who("furnace", -10, vault, func(r *rand.Rand) wave {
			pieces := scatter(r, 12, 1.1, func(int) wave { return metal(r, .7, 110+280*r.Float64(), 18, .14) })
			return ending(stack(
				layer{0, 1, slam(r)}, layer{0, .8, metal(r, 2.4, 48, 44, .8)}, layer{.05, .8, catches(r)}, layer{.1, .9, growl(r, 1.9, 42, 20, 1).inhuman(29)},
				layer{.2, .7, groan(r, 1, 60, 18, 120)}, layer{.7, .7, pieces},
			))
		}),
	}
}

// ending is a Keeper going, all at once, and for good.
func ending(w wave) wave { return w.crushed(1.9).shaped(held(.0005, 2.8, .5)) }

// squeals are rats, or they were.
func squeals(high float64, many int) func(r *rand.Rand) wave {
	return func(r *rand.Rand) wave {
		var w wave
		for n := range many {
			hz := high * (2300 + r.Float64()*700)
			long := .1 + .05*r.Float64()
			one := pure(long, func(t float64) float64 { return hz * (1 + .5*math.Sin(math.Pi*t/long) - .25*t/long) })
			one = one.plus(0, buzz(long, steady(hz*.5), 0).band(steady(hz*1.4), 3), .35).inhuman(hz * .13)
			w = w.plus(float64(n)*.115, one.shaped(hump(long*.3, long)), 1-.15*float64(n))
		}
		return stack(layer{0, 1, w.slowed(1.25).sickly(.0015, 9)}, layer{.02, .5, throat(r, .13*float64(many), high*620, high*330, .9, eeh)}, layer{.1, .25, ragged(r, .4)})
	}
}

// bones fall over, and whatever was holding them together gets out.
func bones(high float64, many int) func(r *rand.Rand) wave {
	return func(r *rand.Rand) wave {
		w := scatter(r, many, .5, func(int) wave {
			return struck(.16, high*(420+r.Float64()*1100), wood).slowed(1.3).plus(0, snap(r, 1.1/high).evened(.2), .5*r.Float64())
		})
		return stack(layer{0, 1, w}, layer{0, .5, snap(r, 1.5/high)}, layer{.1, .3, throat(r, .7, 130*high, 60*high, 1, ooh)}, layer{.1, .3, breath(r, .7)})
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

// moans have a second voice, an uneven distance below the first.
func moans(from, to, seconds, rough float64, vowel []formant) func(r *rand.Rand) wave {
	return func(r *rand.Rand) wave {
		w := throat(r, seconds, from, to, rough, vowel).plus(.03, throat(r, seconds, from*.71, to*.53, .8, aah), .6)
		return stack(layer{0, 1, w.inhuman(from * .37).low(steady(900 + from*3)).crushed(1.6)}, layer{seconds * .6, .35, horror(r, seconds, from*1.6, to)})
	}
}

func growl(r *rand.Rand, seconds, from, to, rough float64) wave {
	low := []formant{{210, 3, 1}, {520, 4, .8}, {1150, 5, .4}, {2200, 5, .15}}
	w := throat(r, seconds, from, to, rough, low).plus(0, throat(r, seconds, from*1.51, to*1.47, rough, low), .5)
	return w.evened(1).driven(2).low(steady(1900))
}

func snarls(high float64) func(r *rand.Rand) wave {
	return func(r *rand.Rand) wave {
		w := growl(r, .5, 150*high, 98*high, .9)
		return w.plus(.4, throat(r, .45, 480*high, 210*high, .3, aah).inhuman(90*high), .8)
	}
}
