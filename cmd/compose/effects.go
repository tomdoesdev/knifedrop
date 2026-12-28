package main

import (
	"math"
	"math/rand/v2"
)

// effect is one short sound. loud is in decibels, at its loudest moment. If there's more than one
// take, they're all a little different, and the game goes round them, so that hitting someone five
// times doesn't sound like a machine.
type effect struct {
	name  string
	loud  float64
	takes int
	make  func(r *rand.Rand) wave
}

// effects is everything that isn't music. The game looks for them by these names, and
// cmd/game/hearing.go says when.
func effects() []effect {
	return append([]effect{
		// Paper, for cards and anything you press.
		{"press", -25, 1, func(r *rand.Rand) wave { return tap(r, 620) }},
		{"lift", -26, 2, func(r *rand.Rand) wave { return paper(r, .11, 2600, 5200) }},
		{"put_down", -25, 1, func(r *rand.Rand) wave { return paper(r, .07, 3000, 1500).plus(.045, tap(r, 380), .8) }},
		{"open", -24, 1, func(r *rand.Rand) wave { return paper(r, .24, 1100, 3800).plus(.16, tap(r, 300), .5) }},
		{"close", -25, 1, func(r *rand.Rand) wave { return paper(r, .2, 3400, 1000).plus(.14, tap(r, 240), .7) }},
		{"no", -23, 1, no},
		{"card", -23, 3, func(r *rand.Rand) wave { return paper(r, .19, 1500, 4600).plus(.01, tap(r, 900), .25) }},
		{"discard", -26, 2, func(r *rand.Rand) wave { return paper(r, .16, 4200, 1300) }},
		{"earned", -21, 1, earned},
		{"bad_card", -22, 1, badCard},

		// You.
		{"punch", -24, 2, func(r *rand.Rand) wave { return whoosh(r, .3, .21, 420, 1500) }},
		{"kick", -22, 2, func(r *rand.Rand) wave { return whoosh(r, .36, .22, 260, 1050) }},
		{"butt", -23, 1, func(r *rand.Rand) wave { return whoosh(r, .3, .22, 220, 800) }},
		{"reach", -25, 2, func(r *rand.Rand) wave { return whoosh(r, .28, .14, 700, 2200) }},
		{"guard", -21, 2, guard},
		{"block", -31, 1, func(r *rand.Rand) wave { return whoosh(r, .26, .09, 260, 900) }},
		{"dodge", -22, 2, func(r *rand.Rand) wave { return whoosh(r, .34, .1, 2600, 600).plus(.12, step(r), .5) }},
		{"rest", -24, 1, func(r *rand.Rand) wave { return breath(r, .75) }},
		{"breath", -28, 1, func(r *rand.Rand) wave { return breath(r, .45) }},

		// Hitting, and being hit.
		{"hit", -16, 3, func(r *rand.Rand) wave { return thump(r, 1) }},
		{"hit_hard", -13, 3, func(r *rand.Rand) wave { return thump(r, 1.7).plus(.004, struck(.2, 210, wood), .5) }},
		{"break", -10, 2, breaking},
		{"killed", -15, 2, killed},
		{"swing", -22, 3, func(r *rand.Rand) wave { return whoosh(r, .38, .22, 300, 1900).plus(.15, struck(.3, 1900, blade), .12) }},
		{"shot", -20, 2, shot},
		{"hurt", -14, 3, hurt},
		{"hurt_hard", -11, 2, func(r *rand.Rand) wave { return hurt(r).plus(0, big(r, 0, 0, 1), .9) }},
		{"blocked", -15, 3, blocked},
		{"miss", -23, 1, func(r *rand.Rand) wave { return whoosh(r, .42, .2, 1900, 420) }},

		// What they're up to.
		{"wind_up", -23, 2, windUp},
		{"cast", -23, 1, cast},
		{"move", -24, 2, func(r *rand.Rand) wave { return step(r).plus(.15, step(r), .8) }},
		{"drumbeat", -15, 1, func(r *rand.Rand) wave {
			return skin(r, 0, 0, 1).plus(.17, skin(r, 0, 0, .6), 1).plus(.3, skin(r, 0, 0, 1), 1)
		}},
		{"taunt", -13, 1, taunt},
		{"joined", -20, 1, joined},
		{"delayed", -21, 1, delayed},
		{"stunned", -22, 1, stunned},

		// Everything that changes how you are.
		{"healed", -21, 1, func(r *rand.Rand) wave { return notes(glass, r, .07, "d5", "f#5", "a5", "d6") }},
		{"boon", -24, 1, func(r *rand.Rand) wave { return notes(glass, r, .06, "a5", "e6") }},
		{"curse", -22, 1, func(r *rand.Rand) wave { return notes(sour, r, .09, "eb4", "d4") }},
		{"overexert", -13, 1, overexert},
		{"locked", -18, 1, locked},
		{"turn", -22, 2, turn},
		{"end", -23, 1, func(r *rand.Rand) wave { return struck(.3, 300, wood).plus(.03, paper(r, .2, 2400, 900), .7) }},

		// A fight, and how it went.
		{"fight", -15, 1, startFight},
		{"won", -18, 1, func(r *rand.Rand) wave {
			return notes(dulcimer, r, .13, "d4", "f4", "a4", "d5").plus(.39, bell(r, pitch("d4"), .4, .5), .4)
		}},
		{"strike", -11, 1, thunder},
		{"placed", -19, 1, func(r *rand.Rand) wave { return tap(r, 210).plus(0, thump(r, .7), .7).plus(.05, tap(r, 340), .5) }},

		// The cell, where you choose who to be.
		{"chain", -24, 3, chain},
		{"lantern", -21, 2, lantern},
		{"unlock", -20, 1, unlock},
		{"gate", -17, 1, gate},
		{"run", -21, 1, running},

		// The board, and finding your way out.
		{"slide", -20, 2, slab},
		{"undo", -23, 1, func(r *rand.Rand) wave { return slab(r).backwards().shaped(hump(.2, .5)) }},
		{"commit", -16, 1, commit},
		{"steps", -25, 3, steps},
		{"path", -21, 1, func(r *rand.Rand) wave { return steps(r).plus(0, notes(dulcimer, r, .12, "d4", "a4"), .5) }},
		{"found", -19, 1, found},
		{"memories", -25, 1, func(r *rand.Rand) wave { return notes(glass, r, .05, "d6", "a6") }},
		{"memory", -19, 1, func(r *rand.Rand) wave {
			return notes(glass, r, .11, "d5", "f5", "a5", "d6", "a6").inside(1, 2.4, .5)
		}},
		{"remembered", -16, 1, remembered},
		{"rested", -20, 1, func(r *rand.Rand) wave { return breath(r, .9).plus(.1, notes(lute, r, .16, "d4", "f#4", "a4"), 1.2) }},
		{"equipped", -20, 1, equipped},
		{"treasure", -19, 1, coins},
		{"threat", -23, 1, threat},
		{"noticed", -14, 1, noticed},
		{"keeper", -10, 1, keeperComes},

		// Cards that don't sound like a punch.
		{"cards/lightning", -15, 1, zap},
		{"cards/rain", -22, 1, rain},
		{"cards/totem", -18, 1, func(r *rand.Rand) wave {
			return skin(r, 0, 0, .9).plus(.14, skin(r, 0, 0, .7), .8).plus(.28, big(r, 0, 0, .9), .9)
		}},
		{"cards/pocket_sand", -21, 1, sand},
		{"cards/kick_dirt", -20, 1, func(r *rand.Rand) wave { return whoosh(r, .3, .16, 240, 900).plus(.12, sand(r), .9) }},

		// Conditions you can tell apart with your eyes shut.
		{"auras/burning", -21, 1, func(r *rand.Rand) wave { return flames(r).shaped(hump(.09, .45)) }},
		{"auras/bleeding", -21, 1, wet},
		{"auras/poison", -22, 1, bubbles},
		{"auras/stunned", -22, 1, stunned},

		// Damage that isn't from being hit, by its type.
		{"types/fire", -19, 1, func(r *rand.Rand) wave { return flames(r).shaped(hump(.05, .5)).plus(0, thump(r, .7), .5) }},
		{"types/poison", -20, 1, func(r *rand.Rand) wave { return bubbles(r).plus(0, thump(r, .6), .3) }},
		{"types/physical", -20, 2, func(r *rand.Rand) wave { return wet(r).plus(0, thump(r, .7), .6) }},
	}, voices()...)
}

// What they're made from.

func tap(r *rand.Rand, hz float64) wave {
	return struck(.14, hz, wood).plus(0, hiss(r, .02).band(steady(hz*3), 1).shaped(dies(.0004, .003)), .5)
}

// paper is something thin being moved. It rustles, so it isn't smooth.
func paper(r *rand.Rand, seconds, from, to float64) wave {
	rough := hiss(r, seconds).low(steady(90))
	w := hiss(r, seconds).band(func(t float64) float64 { return from * math.Pow(to/from, t/seconds) }, 1.1)
	for i := range w {
		w[i] *= .35 + min(1.4, math.Abs(rough[i])*14)
	}
	return w.shaped(hump(seconds*.35, seconds))
}

// whoosh is something going past, fastest at its peak.
func whoosh(r *rand.Rand, seconds, peak, slow, fast float64) wave {
	quick := hump(peak, seconds)
	hz := func(t float64) float64 { return slow * math.Pow(fast/slow, quick(t)) }
	w := hiss(r, seconds).band(hz, 1.7)
	w = w.plus(0, hiss(r, seconds).band(func(t float64) float64 { return hz(t) * 2.3 }, 1.2), .3)
	return w.shaped(func(t float64) float64 { return math.Pow(quick(t), 1.6) })
}

func step(r *rand.Rand) wave {
	w := hiss(r, .1).band(steady(320+r.Float64()*120), 1.2).shaped(dies(.004, .022))
	return w.plus(.012, hiss(r, .09).band(steady(2100), .8).shaped(dies(.01, .02)), .25)
}

func breath(r *rand.Rand, seconds float64) wave {
	w := hiss(r, seconds).through(.12, []formant{{650, 2.5, 1}, {1500, 3, .6}, {2800, 3, .3}})
	return w.shaped(hump(seconds*.3, seconds))
}

// thump is a fist and whatever it lands on.
func thump(r *rand.Rand, heavy float64) wave {
	low := 62 / math.Sqrt(heavy) * (.94 + r.Float64()*.12)
	w := pure(.4, slides(240, low, .028)).shaped(dies(.0008, .045*heavy)).times(.8)
	w = w.plus(0, hiss(r, .1).band(steady(1500+r.Float64()*500), .8).shaped(dies(.0004, .014)), 1.5)
	w = w.plus(.002, hiss(r, .16).band(steady(430), .6).shaped(dies(.002, .03*heavy)), 1.6)
	w = w.plus(.006, paper(r, .09, 3200, 1400), .5) // they're made of paper, after all
	return w.driven(1.5+heavy*.5).inside(.5, .5, .12)
}

// notes plays a few, one after another.
func notes(v voice, r *rand.Rand, apart float64, names ...string) wave {
	var w wave
	for i, name := range names {
		w = w.plus(float64(i)*apart, v(r, pitch(name), apart*1.5, .8), 1)
	}
	return w.inside(.7, 1.1, .2)
}

// sour is a note that you don't want to hear.
func sour(r *rand.Rand, hz, long, hard float64) wave {
	w := together(r, 3, hz, long+.4, .012, .01).plus(0, together(r, 2, hz*1.06, long+.4, .01, .01), .6)
	return w.low(slides(1900, 500, .12)).shaped(held(.01, long, .12)).times(hard)
}

// scatter is lots of small things landing, further apart as they go.
func scatter(r *rand.Rand, many int, over float64, one func(n int) wave) wave {
	var w wave
	for n := range many {
		x := float64(n) / float64(many)
		w = w.plus(over*math.Pow(x, 1.5)+r.Float64()*.02, one(n), (1-x*.8)*(.5+r.Float64()*.5))
	}
	return w
}

// The effects.

func no(r *rand.Rand) wave {
	return tap(r, 190).plus(0, thump(r, .6), .3).plus(.11, tap(r, 160), 1).plus(.11, thump(r, .6), .3)
}

func earned(r *rand.Rand) wave {
	return paper(r, .16, 1800, 5000).plus(.08, notes(glass, r, .05, "a5", "d6", "f6"), .7)
}

func badCard(r *rand.Rand) wave {
	return paper(r, .2, 2600, 700).plus(.05, sour(r, pitch("ab3"), .12, .8), .6).plus(.13, tap(r, 170), .8)
}

func guard(r *rand.Rand) wave {
	w := struck(.35, 340+r.Float64()*30, plate).shaped(dies(.0008, .09))
	return w.plus(0, tap(r, 260), .9).plus(0, hiss(r, .1).band(steady(1100), .8).shaped(dies(.001, .02)), .5).inside(.5, .5, .15)
}

func blocked(r *rand.Rand) wave {
	w := struck(.6, 410+r.Float64()*50, plate)
	w = w.plus(0, thump(r, 1), .9)
	return w.plus(.002, hiss(r, .06).high(steady(2600)).shaped(dies(.0004, .01)), .5).driven(1.4).inside(.6, .7, .18)
}

// breaking is an attack being snapped in half. A crack, a great weight going, and then the pieces
// falling on the stone. It should be the best sound in the game.
func breaking(r *rand.Rand) wave {
	w := hiss(r, .05).high(steady(1700)).shaped(dies(.0003, .008)).times(1.5)
	w = w.plus(0, struck(1.2, 1240, blade), 1)
	w = w.plus(.001, struck(.5, 1730, blade), .7)
	w = w.plus(0, tap(r, 1500), 1.4)
	w = w.plus(.012, tap(r, 700), 1.1)
	w = w.plus(0, pure(.8, slides(170, 44, .06)).shaped(dies(.001, .16)), .95)
	w = w.plus(.004, hiss(r, .3).low(steady(900)).shaped(dies(.002, .05)), 1.3)
	pieces := scatter(r, 13, .75, func(n int) wave {
		return struck(.3, 1900+r.Float64()*3600, blade).shaped(dies(.0005, .05+.004*float64(n)))
	})
	return w.driven(1.3).plus(.13, pieces, .7).inside(.9, 1.5, .24)
}

func killed(r *rand.Rand) wave {
	w := thump(r, 1.4)
	w = w.plus(.05, paper(r, .4, 2200, 350), 1.1)
	return w.plus(.36, thump(r, 2.1), .75).plus(.4, scatter(r, 5, .2, func(int) wave { return tap(r, 260+r.Float64()*200) }), .25)
}

func shot(r *rand.Rand) wave {
	twang := plucked(r, 98, .3, .3, .8).shaped(dies(.0005, .07))
	return twang.plus(.02, whoosh(r, .24, .1, 3800, 1500), 1.1).plus(0, tap(r, 520), .5)
}

func hurt(r *rand.Rand) wave {
	w := thump(r, 1.5)
	w = w.plus(0, pure(.5, slides(120, 46, .07)).shaped(dies(.001, .14)), .8)
	return w.plus(.015, breath(r, .2), .7)
}

// windUp is somebody lifting something heavy, and it creaks.
func windUp(r *rand.Rand) wave {
	w := whoosh(r, .5, .4, 160, 620).times(1.2)
	creak := buzz(.42, func(t float64) float64 { return 34 + 70*t + 6*math.Sin(t*60) }, 0).band(slides(500, 1250, .3), 5)
	return w.plus(.03, creak.shaped(hump(.32, .42)), .7).plus(.12, struck(.5, 1450, blade).shaped(hump(.25, .45)), .13).inside(.7, .8, .2)
}

func cast(r *rand.Rand) wave {
	w := together(r, 5, pitch("d4"), .8, .01, .02).plus(0, together(r, 5, pitch("ab4"), .8, .01, .02), .8)
	w = w.band(slides(500, 2600, .5), 2).shaped(hump(.3, .8))
	return w.plus(.05, whoosh(r, .6, .3, 900, 3400), .4).inside(1, 1.6, .4)
}

// taunt is a yell with a rattle in it, and then a shield being banged.
func taunt(r *rand.Rand) wave {
	yell := throat(r, .62, 250, 168, .55, aah).plus(0, throat(r, .62, 378, 250, .7, aah), .5)
	yell = yell.times(1 / max(.1, slicesMax(yell.moments(.05)))).driven(1.4)
	return yell.plus(.05, bones(.9, 9)(r), .5).plus(.56, struck(.3, 240, wood), .9).plus(.72, struck(.3, 240, wood), 1).inside(1, 1.6, .3)
}

func joined(r *rand.Rand) wave {
	w := together(r, 4, 73, .8, .01, .01).low(slides(150, 900, .4)).shaped(hump(.35, .8))
	return w.plus(.3, step(r), 1.5).plus(.42, step(r), 1.8).inside(1, 1.4, .3)
}

// delayed is a knife being wound back up on its chain.
func delayed(r *rand.Rand) wave {
	var w wave
	for n := range 6 {
		w = w.plus(float64(n)*.047, struck(.09, 780*math.Pow(1.09, float64(n)), plate).shaped(dies(.0005, .018)), .8)
	}
	return w.plus(0, whoosh(r, .34, .22, 500, 1900), .5).inside(.6, .7, .2)
}

func stunned(r *rand.Rand) wave {
	w := pure(.7, func(t float64) float64 { return 520 - 160*t + 38*math.Sin(2*math.Pi*9*t) }).shaped(dies(.005, .22))
	return w.plus(0, struck(.6, 640, chime), .5).plus(0, tap(r, 420), .7).inside(.8, 1, .25)
}

// overexert is something going that shouldn't have.
func overexert(r *rand.Rand) wave {
	w := thump(r, 2).plus(0, struck(.2, 900, wood), 1)
	w = w.plus(.01, sour(r, pitch("d3"), .25, .9), .7)
	return w.plus(.04, breath(r, .5), .8).inside(.7, .9, .2)
}

// locked is one bolt after another.
func locked(r *rand.Rand) wave {
	var w wave
	for n := range 3 {
		bolt := struck(.3, 230-18*float64(n), plate).shaped(dies(.0005, .05)).plus(0, thump(r, .8), .6)
		w = w.plus(float64(n)*.105, bolt, .8+.1*float64(n))
	}
	return w.inside(.7, .9, .2)
}

// turn is every knife dropping a line, and then your new cards.
func turn(r *rand.Rand) wave {
	w := tap(r, 480).plus(0, struck(.25, 1650, blade).shaped(dies(.0005, .03)), .3).plus(.028, tap(r, 360), .7)
	for n := range 3 {
		w = w.plus(.12+.06*float64(n), paper(r, .09, 2300, 4600), .7)
	}
	return w
}

func startFight(r *rand.Rand) wave {
	w := big(r, 0, 0, 1).plus(.17, big(r, 0, 0, .8), .8)
	draw := hiss(r, .5).band(slides(2300, 5200, .3), 4).shaped(hump(.36, .5))
	w = w.plus(0, draw, .55).plus(.33, struck(1, 1420, blade), .5)
	return w.plus(.34, big(r, 0, 0, 1), 1.1).inside(1, 1.8, .25)
}

func thunder(r *rand.Rand) wave {
	w := zap(r).times(.8)
	rough := hiss(r, 1.8).low(steady(9))
	roll := hiss(r, 1.8).low(slides(1600, 140, .25))
	for i := range roll {
		roll[i] *= .4 + min(2, math.Abs(rough[i])*70)
	}
	w = w.plus(.03, roll.shaped(dies(.01, .5)), 2.4)
	return w.plus(.02, pure(.9, slides(110, 34, .1)).shaped(dies(.002, .28)), 1.2).driven(1.6).inside(1, 1.8, .2)
}

func zap(r *rand.Rand) wave {
	w := hiss(r, .35).high(steady(1500))
	gate := 0.0
	for i := range w {
		if i%180 == 0 {
			gate = math.Pow(r.Float64(), 2)
		}
		w[i] *= gate
	}
	hum := buzz(.35, func(t float64) float64 { return 110 + 900*math.Abs(math.Sin(t*90))*math.Exp(-t*9) }, 0)
	return w.shaped(dies(.0005, .09)).plus(0, hum.high(steady(300)).shaped(dies(.0005, .07)), .45).inside(.8, .9, .15)
}

// slab is stone sliding over stone, and then stopping.
func slab(r *rand.Rand) wave {
	rough := hiss(r, .3).low(steady(45))
	w := hiss(r, .3).band(slides(420, 760, .15), 1.1)
	for i := range w {
		w[i] *= .4 + min(1.6, math.Abs(rough[i])*24)
	}
	return w.shaped(hump(.14, .3)).plus(.2, thump(r, 1.1), .55).plus(.2, tap(r, 230), .7).inside(.8, .9, .2)
}

// commit is a chain running out, and a gate.
func commit(r *rand.Rand) wave {
	w := scatter(r, 9, .3, func(int) wave { return struck(.08, 900+r.Float64()*500, plate).shaped(dies(.0005, .016)) }).backwards()
	return w.plus(.36, big(r, 0, 0, 1), 1).plus(.36, struck(.9, 150, plate), .8).inside(1, 1.8, .3)
}

// chain is somebody moving with a chain on their ankle. The links knock together, never evenly, and
// then the slack drags over the stone.
func chain(r *rand.Rand) wave {
	var w wave
	at := 0.0
	for n := range 16 {
		link := struck(.18, 1250+r.Float64()*1700, plate).shaped(dies(.0004, .012+r.Float64()*.022))
		w = w.plus(at, link, (.35+r.Float64()*.65)*(1-float64(n)*.035))
		at += .014 + r.Float64()*.05
	}
	return w.plus(.12, paper(r, .42, 1700, 800), .5).inside(.7, .9, .2)
}

// lantern is a flint, and then the oil catching.
func lantern(r *rand.Rand) wave {
	flint := hiss(r, .07).band(slides(3200, 5600, .03), 1.4).shaped(hump(.025, .07))
	w := flint.plus(.01, struck(.2, 2300, plate).shaped(dies(.0004, .02)), .3)
	w = w.plus(.09, whoosh(r, .4, .09, 190, 950), 1.3)
	return w.plus(.12, flames(r).shaped(hump(.1, .6)), .8).inside(.6, .8, .15)
}

// unlock is a key going in, scraping round, and an old bolt giving way.
func unlock(r *rand.Rand) wave {
	click := func(hz float64) wave { return struck(.12, hz, plate).shaped(dies(.0004, .018)) }
	w := click(2100).plus(.07, click(1700), .8).plus(.2, paper(r, .16, 1500, 2600), .5)
	bolt := struck(.4, 260, plate).shaped(dies(.0005, .07)).plus(0, thump(r, .9), .7)
	return w.plus(.38, click(1300), 1).plus(.44, bolt, 1.3).inside(.8, 1.1, .25)
}

// gate is iron swinging on hinges that nobody's oiled.
func gate(r *rand.Rand) wave {
	hz := func(t float64) float64 { return 62 + 95*t + 9*math.Sin(t*41) }
	creak := buzz(.6, hz, 0).band(slides(650, 1700, .35), 6).shaped(hump(.3, .6))
	w := creak.plus(0, whoosh(r, .55, .35, 140, 480), .6)
	return w.plus(.5, struck(1.1, 132, plate), .7).plus(.5, thump(r, 1.3), .6).inside(1, 1.7, .3)
}

// running is feet on stone, getting further away.
func running(r *rand.Rand) wave {
	var w wave
	for n := range 7 {
		w = w.plus(float64(n)*.135, step(r).plus(0, thump(r, .5), .25), 1-float64(n)*.11)
	}
	return w.inside(1, 1.2, .25)
}

func steps(r *rand.Rand) wave {
	return step(r).plus(.19, step(r), .8).plus(.38, step(r), .9).inside(1, 1, .22)
}

func found(r *rand.Rand) wave {
	creak := buzz(.35, func(t float64) float64 { return 48 + 60*t + 8*math.Sin(t*47) }, 0).band(slides(700, 1500, .2), 5).shaped(hump(.2, .35))
	return tap(r, 280).plus(.03, creak, .6).plus(.3, notes(dulcimer, r, .08, "a4", "d5", "a5"), .9)
}

func remembered(r *rand.Rand) wave {
	w := bell(r, pitch("d4"), .6, .7).plus(.02, notes(dulcimer, r, .1, "d4", "f4", "a4", "d5", "f5"), 1)
	return w.plus(0, choir(ooh)(r, pitch("d4"), .9, .8), .5).plus(0, choir(ooh)(r, pitch("a4"), .9, .8), .5).inside(1, 2.4, .35).shaped(held(.0005, 1.6, .5))
}

func equipped(r *rand.Rand) wave {
	buckle := struck(.2, 1150, plate).shaped(dies(.0005, .03))
	return paper(r, .16, 700, 1500).plus(.1, buckle, .7).plus(.19, tap(r, 420), 1).plus(.19, struck(.3, 820, plate).shaped(dies(.0005, .05)), .5)
}

func coins(r *rand.Rand) wave {
	return scatter(r, 11, .5, func(int) wave { return struck(.35, 2500+r.Float64()*2200, chime).shaped(dies(.0005, .07)) }).inside(.6, .7, .2)
}

// threat is the eye opening a little more.
func threat(r *rand.Rand) wave {
	w := pure(.5, slides(74, 58, .1)).shaped(hump(.06, .45)).plus(.17, pure(.5, slides(74, 58, .1)).shaped(hump(.06, .4)), .75)
	return w.plus(0, together(r, 3, 147, .5, .02, 0).low(steady(700)).shaped(hump(.1, .5)), .35).driven(2)
}

func noticed(r *rand.Rand) wave {
	w := horn(r, pitch("d2"), 1.1, .9).plus(0, horn(r, pitch("eb3"), 1.1, .8), .5).plus(.02, horn(r, pitch("a2"), 1, .8), .6)
	return big(r, 0, 0, .9).plus(.05, w, .8).inside(1, 2.6, .35)
}

// keeperComes is a bell that nobody should be ringing, and something behind it.
func keeperComes(r *rand.Rand) wave {
	w := bell(r, pitch("d3"), 1, 1).plus(0, big(r, 0, 0, 1), 1.2)
	roar := growl(r, 1.5, 62, 34, .9)
	for _, name := range []string{"d3", "eb3", "a3"} {
		w = w.plus(.35, choir(aah)(r, pitch(name), 1.2, .9), .5)
	}
	return w.plus(.3, roar, 1.1).plus(1.5, bell(r, pitch("d3"), 1, .9), .8).plus(1.5, big(r, 0, 0, 1), 1).inside(1, 3, .3).shaped(held(.0005, 2.6, .6))
}

func rain(r *rand.Rand) wave {
	w := hiss(r, 1.3).high(steady(2400)).shaped(hump(.4, 1.3)).times(.35)
	return w.plus(0, scatter(r, 45, 1, func(int) wave { return drip(r, 900+r.Float64()*1800, 0, .8) }), .35).inside(.8, 1, .25)
}

func flames(r *rand.Rand) wave {
	rough := hiss(r, .9).low(steady(28))
	w := hiss(r, .9).low(slides(900, 2600, .2))
	for i := range w {
		w[i] *= .5 + min(1.5, math.Abs(rough[i])*30)
	}
	w = w.shaped(hump(.25, .9))
	return w.plus(.05, scatter(r, 16, .7, func(int) wave { return crackle(r, 0, 0, 1) }), 1.1)
}

func sand(r *rand.Rand) wave {
	grains := scatter(r, 60, .28, func(int) wave { return hiss(r, .012).band(steady(3500+r.Float64()*3500), 2).shaped(dies(.0004, .002)) })
	return whoosh(r, .3, .1, 1500, 4800).plus(.05, grains, 1.1)
}

func wet(r *rand.Rand) wave {
	w := hiss(r, .16).band(slides(1700, 500, .05), 1.6).shaped(dies(.002, .035))
	return w.plus(.1, drip(r, 420, 0, .8), .6).plus(.2, drip(r, 520, 0, .8), .45)
}

func bubbles(r *rand.Rand) wave {
	return scatter(r, 9, .4, func(int) wave { return drip(r, 230+r.Float64()*420, 0, .9) }).plus(0, sour(r, pitch("b3"), .2, .5), .25)
}
