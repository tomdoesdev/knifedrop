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
	where place
	make  func(r *rand.Rand) wave
}

// effects is everything that isn't music. The game looks for them by these names, and
// cmd/game/hearing.go says when.
func effects() []effect {
	return append([]effect{
		// The cell, where you choose who to be. It's the first thing anyone hears, so take your time.
		{"chain", -17, 3, dungeon, chain},
		{"lantern", -17, 3, dungeon, lantern},
		{"unlock", -16, 1, dungeon, unlock},
		{"gate", -11, 1, vault, gate},
		{"run", -18, 1, vault, running},

		// Skin, bone and old wood, for cards and anything you press.
		{"press", -24, 1, near, press},
		{"lift", -26, 2, near, func(r *rand.Rand) wave { return hide(r, .15, 900, 2100) }},
		{"put_down", -24, 1, near, func(r *rand.Rand) wave { return stack(layer{0, .6, hide(r, .1, 1400, 500)}, layer{.055, 1, press(r)}) }},
		{"open", -19, 1, dungeon, openBook},
		{"close", -19, 1, dungeon, closeBook},
		{"no", -18, 1, dungeon, no},
		{"card", -22, 3, near, func(r *rand.Rand) wave {
			return stack(layer{0, 1, hide(r, .25, 600, 1900)}, layer{.02, .5, press(r)}, layer{.03, .22, whisper(r, .16)})
		}},
		{"discard", -25, 2, near, func(r *rand.Rand) wave { return hide(r, .22, 1700, 380) }},
		{"earned", -19, 1, dungeon, earned},
		{"bad_card", -18, 1, dungeon, badCard},

		// You.
		{"punch", -22, 2, near, func(r *rand.Rand) wave { return heave(r, .3, .21, 170, 760) }},
		{"kick", -20, 2, near, func(r *rand.Rand) wave { return heave(r, .38, .23, 100, 560) }},
		{"butt", -21, 1, near, func(r *rand.Rand) wave { return heave(r, .32, .22, 95, 430) }},
		{"reach", -24, 2, near, func(r *rand.Rand) wave { return heave(r, .3, .15, 280, 1050) }},
		{"guard", -18, 2, dungeon, guard},
		{"block", -27, 1, near, func(r *rand.Rand) wave { return heave(r, .28, .1, 140, 480) }},
		{"dodge", -21, 2, near, dodge},
		{"rest", -21, 1, near, func(r *rand.Rand) wave { return ragged(r, 1.1) }},
		{"breath", -27, 1, near, func(r *rand.Rand) wave { return ragged(r, .6) }},

		// Hitting, and being hit. These start at once, and most of them are over quickly.
		{"hit", -19, 3, near, func(r *rand.Rand) wave { return gore(r, 1.5) }},
		{"hit_hard", -13, 3, dungeon, func(r *rand.Rand) wave {
			return stack(layer{0, 1, gore(r, 2.6)}, layer{0, .7, doom(r, 0, 0, .9)}, layer{.03, .4, snap(r, 2.4)}).crushed(1.8)
		}},
		{"break", -9, 2, vault, breaking},
		{"killed", -13, 2, dungeon, killed},
		{"swing", -20, 3, near, swing},
		{"shot", -18, 2, near, shot},
		{"hurt", -16, 3, near, hurt},
		{"hurt_hard", -11, 2, dungeon, hurtHard},
		{"blocked", -14, 3, dungeon, blocked},
		{"miss", -21, 1, near, func(r *rand.Rand) wave { return whoosh(r, .5, .2, 800, 130) }},

		// What they're up to.
		{"wind_up", -20, 2, dungeon, windUp},
		{"cast", -17, 1, vault, cast},
		{"move", -22, 2, dungeon, drag},
		{"drumbeat", -16, 1, vault, func(r *rand.Rand) wave {
			return doom(r, 0, 0, 1).plus(.2, doom(r, 0, 0, .6), .8).plus(.36, doom(r, 0, 0, 1), 1).plus(.36, metal(r, 1.5, 70, 30, .35).evened(.2), .6)
		}},
		{"taunt", -13, 1, vault, taunt},
		{"joined", -16, 1, vault, joined},
		{"delayed", -18, 1, dungeon, delayed},
		{"stunned", -19, 1, dungeon, stunned},

		// Everything that changes how you are. The good ones are hollow, but they're never sour.
		{"healed", -20, 1, vault, healed},
		{"boon", -22, 1, vault, func(r *rand.Rand) wave {
			return stack(layer{0, 1, notes(glass, r, .1, "d4", "a4")}, layer{0, .5, inhaled(r, .3, 300, 1100)}, layer{.05, .5, choir(ooh)(r, pitch("d3"), .4, .8)})
		}},
		{"curse", -17, 1, vault, curse},
		{"overexert", -12, 1, dungeon, overexert},
		{"locked", -15, 1, dungeon, locked},
		{"turn", -20, 2, dungeon, turn},
		{"end", -20, 1, dungeon, end},

		// A fight, and how it went.
		{"fight", -12, 1, vault, startFight},
		{"won", -16, 1, abyss, won},
		{"strike", -10, 1, vault, thunder},
		{"placed", -16, 1, dungeon, placed},

		// The board, and finding your way out.
		{"slide", -18, 2, dungeon, slab},
		{"undo", -20, 1, dungeon, func(r *rand.Rand) wave { return slab(r)[:samples(.42)].backwards() }},
		{"commit", -13, 1, vault, commit},
		{"steps", -21, 3, vault, steps},
		{"path", -18, 1, vault, func(r *rand.Rand) wave {
			return stack(layer{0, 1, steps(r)}, layer{.05, .5, horror(r, .8, 190, 120)}, layer{.1, .3, notes(warped, r, .2, "d4", "ab4")})
		}},
		{"found", -16, 1, dungeon, found},
		{"memories", -23, 1, vault, func(r *rand.Rand) wave {
			return stack(layer{0, 1, notes(warped, r, .08, "d5", "ab4").sickly(.003, 5)}, layer{0, .5, whisper(r, .5)})
		}},
		{"memory", -17, 1, abyss, memory},
		{"remembered", -17, 1, abyss, remembered},
		{"rested", -18, 1, dungeon, rested},
		{"equipped", -17, 1, dungeon, equipped},
		{"treasure", -17, 1, dungeon, coins},
		{"threat", -17, 1, abyss, threat},
		{"noticed", -11, 1, abyss, noticed},
		{"keeper", -11, 1, vault, keeperComes},

		// Cards that don't sound like a punch.
		{"cards/lightning", -13, 1, vault, zap},
		{"cards/rain", -18, 1, vault, rain},
		{"cards/totem", -16, 1, vault, totem},
		{"cards/pocket_sand", -20, 1, near, sand},
		{"cards/kick_dirt", -18, 1, near, func(r *rand.Rand) wave {
			return stack(layer{0, 1, heave(r, .32, .17, 100, 480)}, layer{.12, .9, sand(r)})
		}},

		// Conditions you can tell apart with your eyes shut: fire, something dripping, flies, and a bell.
		{"auras/burning", -18, 1, dungeon, func(r *rand.Rand) wave {
			return stack(layer{0, 1, catches(r)}, layer{.1, .35, horror(r, .6, 420, 260)})
		}},
		{"auras/bleeding", -18, 1, dungeon, wet},
		{"auras/poison", -18, 1, dungeon, bubbles},
		{"auras/stunned", -19, 1, dungeon, stunned},

		// Damage that isn't from being hit, by its type.
		{"types/fire", -17, 1, dungeon, func(r *rand.Rand) wave { return stack(layer{0, 1, catches(r)}, layer{0, .7, thump(r, 1.8)}) }},
		{"types/poison", -17, 1, dungeon, func(r *rand.Rand) wave {
			return stack(layer{0, 1, tentacle(r, .5)}, layer{0, .6, thump(r, 1.4)}, layer{.05, .4, flies(r, .5)})
		}},
		{"types/physical", -17, 2, dungeon, func(r *rand.Rand) wave {
			return stack(layer{0, 1, wet(r)}, layer{0, .8, thump(r, 1.5)}, layer{0, .4, snap(r, 1.3)})
		}},
	}, voices()...)
}

// The cell.

// chain is somebody getting up off the floor, with a chain on their ankle that's too heavy for them.
// It goes tight, and then the slack falls back down. They were better off asleep.
func chain(r *rand.Rand) wave {
	return stack(
		layer{0, .8, clang(r, 175+30*r.Float64(), .09)},
		layer{.02, 1, links(r, 26, 430)},
		layer{.1, .7, dragged(r, .7, 230)},
		layer{.16, .35, groan(r, .4, 34, 62, 260)},
		layer{.5, .9, clang(r, 120+20*r.Float64(), .16)},
		layer{.54, .55, links(r, 11, 330)},
		layer{.15, .22, ragged(r, .8)},
	).crushed(1.5)
}

// lantern is oil going up over somebody's head. Whatever was sitting in the dark next to them doesn't
// like it, and gets out of the way.
func lantern(r *rand.Rand) wave {
	flint := stack(layer{0, 1, hiss(r, .05).band(slides(3000, 1500, .03), 1.6).shaped(dies(.002, .014))}, layer{0, .7, link(r, 640)})
	return stack(
		layer{0, .5, flint},
		layer{.05, 1, catches(r)},
		layer{.12, .3, groan(r, .55, 26, 44, 390)}, // it's swinging on its hook
		layer{.22, .45, skitter(r, .75)},
		layer{.2, .3, whisper(r, .6).backwards()},
		layer{.3, .22, horror(r, .5, 260, 150)},
	).crushed(1.4)
}

// unlock is a key scraping round in a lock that's nearly rusted shut, and then the bolt.
func unlock(r *rand.Rand) wave {
	bolt := stack(layer{0, 1, clang(r, 82, .2)}, layer{0, .6, doom(r, 0, 0, .7)}, layer{.03, .4, links(r, 6, 380)})
	return stack(
		layer{0, .5, clang(r, 330, .04)}, layer{.05, .5, dragged(r, .22, 900)},
		layer{.16, .4, clang(r, 250, .04)}, layer{.25, .45, clang(r, 215, .05)},
		layer{.2, .5, groan(r, .32, 40, 95, 300)}, layer{.47, 1, bolt},
	).crushed(1.5)
}

// gate is a ton of iron, on hinges that scream, and then it's open. Something's awake out there. It
// lands when the gate does, which is up to assets/look/moves/escape.lua.
func gate(r *rand.Rand) wave {
	return stack(
		layer{0, .5, clang(r, 105, .14)},
		layer{.02, .9, groan(r, .5, 26, 74, 150)},
		layer{.05, .65, groan(r, .46, 58, 190, 430)},
		layer{.1, .3, throat(r, .42, 380, 720, .4, eeh).inhuman(67)},
		layer{0, .5, dragged(r, .5, 170)},
		layer{.5, 1.3, slam(r)},
		layer{.75, .3, horror(r, 1.3, 150, 62)},
		layer{.9, .2, whisper(r, .9)},
	).crushed(1.6)
}

// running is feet on wet stone, getting further away, and a chain that isn't yours any more.
func running(r *rand.Rand) wave {
	var feet wave
	for n := range 8 {
		feet = feet.plus(float64(n)*.14, step(r).evened(.3).plus(0, thump(r, 1).evened(.3), .5), 1-float64(n)*.1)
	}
	return stack(layer{0, 1, feet}, layer{0, .35, ragged(r, .9)}, layer{.02, .3, links(r, 8, 420)})
}

// What they're made from.

func tap(r *rand.Rand, hz float64) wave {
	return struck(.14, hz, wood).plus(0, hiss(r, .02).band(steady(hz*3), 1).shaped(dies(.0004, .003)), .5)
}

// paper is something thin and dry being moved. It rustles, so it isn't smooth.
func paper(r *rand.Rand, seconds, from, to float64) wave {
	rough := hiss(r, seconds).low(steady(70))
	w := hiss(r, seconds).band(func(t float64) float64 { return from * math.Pow(to/from, t/seconds) }, 1.1)
	for i := range w {
		w[i] *= .3 + min(1.6, math.Abs(rough[i])*17)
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

// step is a boot on wet stone.
func step(r *rand.Rand) wave {
	w := hiss(r, .12).band(steady(200+r.Float64()*80), 1.2).shaped(dies(.004, .028))
	return w.plus(.014, hiss(r, .1).band(slides(1500, 700, .03), 1).shaped(dies(.01, .022)), .3)
}

func breath(r *rand.Rand, seconds float64) wave {
	w := hiss(r, seconds).through(.08, []formant{{520, 2.5, 1}, {1250, 3, .6}, {2400, 3, .25}})
	return w.shaped(hump(seconds*.3, seconds))
}

// gasp is a breath from someone who's running out of them. It catches on the way.
func gasp(r *rand.Rand, seconds float64) wave {
	in := breath(r, seconds*.45).backwards()
	rattle := breath(r, seconds*.6).shaped(func(t float64) float64 { return .55 + .45*math.Sin(2*math.Pi*23*t) })
	return in.times(.7).plus(seconds*.42, rattle, 1).inside(.8, .8, .12)
}

// thump is a fist and whatever it lands on.
func thump(r *rand.Rand, heavy float64) wave {
	low := 62 / math.Sqrt(heavy) * (.94 + r.Float64()*.12)
	w := pure(.5, slides(220, low, .028)).shaped(dies(.0008, .05*heavy)).times(.9)
	w = w.plus(0, hiss(r, .1).band(steady(1100+r.Float64()*300), .8).shaped(dies(.0004, .012)), 1.4)
	w = w.plus(.002, hiss(r, .2).band(steady(320), .6).shaped(dies(.002, .03*heavy)), 1.8)
	return w.driven(1.8+heavy*.5).inside(.5, .5, .12)
}

// notes plays a few, one after another.
func notes(v voice, r *rand.Rand, apart float64, names ...string) wave {
	var w wave
	for i, name := range names {
		w = w.plus(float64(i)*apart, v(r, pitch(name), apart*1.5, .8), 1)
	}
	return w.inside(1.2, 1.8, .25)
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

func heart(r *rand.Rand) wave {
	one := func() wave {
		w := pure(.3, slides(92, 50, .04)).shaped(dies(.006, .055))
		return w.plus(0, hiss(r, .1).low(steady(260)).shaped(dies(.006, .02)), 1.4).driven(2.6)
	}
	return one().plus(.17, one(), .7)
}

// sour is a note that you don't want to hear, with one just above it that's worse.
func sour(r *rand.Rand, hz, long, hard float64) wave {
	w := together(r, 3, hz, long+.6, .012, .01).plus(0, together(r, 3, hz*1.0595, long+.6, .01, .012), .7)
	w = w.plus(0, together(r, 2, hz*1.414, long+.6, .01, .01), .4)
	return w.low(slides(1500, 380, .15)).shaped(held(.01, long, .2)).times(hard)
}

// press is a knuckle on a coffin.
func press(r *rand.Rand) wave {
	return stack(layer{0, 1, struck(.2, 118, wood).slowed(1.5)}, layer{0, .6, tap(r, 260)}, layer{.003, .3, snap(r, 1.6)})
}

// hide is what the cards are made from. It used to be somebody's.
func hide(r *rand.Rand, seconds, from, to float64) wave {
	return stack(layer{0, 1, paper(r, seconds, from, to)}, layer{0, .4, groan(r, seconds, 44, 70, 520)})
}

// ragged is a breath from someone who's running out of them, and it hurts.
func ragged(r *rand.Rand, seconds float64) wave {
	return stack(layer{0, 1, gasp(r, seconds)}, layer{seconds * .4, .4, throat(r, seconds*.55, 92, 70, .9, ooh)})
}

// heave is somebody throwing their whole weight at something, and the air getting out of the way.
func heave(r *rand.Rand, seconds, peak, slow, fast float64) wave {
	return stack(
		layer{0, 1, whoosh(r, seconds, peak, slow, fast)},
		layer{0, .4, paper(r, seconds*.8, 380, 900)},
		layer{0, .3, throat(r, seconds*.8, 120, 86, .7, ooh)},
	)
}

// Cards, and the rest of what you touch.

func openBook(r *rand.Rand) wave {
	return stack(layer{0, .7, groan(r, .34, 24, 60, 210)}, layer{.05, 1, hide(r, .34, 420, 1300)}, layer{.12, .4, whisper(r, .5)}, layer{.28, .4, thump(r, 1.6)})
}

func closeBook(r *rand.Rand) wave {
	return stack(layer{0, .5, hide(r, .18, 1300, 380)}, layer{.12, 1, thump(r, 2.6)}, layer{.12, .7, press(r)}, layer{.12, .4, metal(r, .7, 140, 16, .1)})
}

// no is a door that isn't going to open.
func no(r *rand.Rand) wave {
	return stack(layer{0, .9, clang(r, 96, .06)}, layer{.13, 1, clang(r, 84, .1)}, layer{.02, .35, sour(r, pitch("d2"), .2, .6)})
}

func earned(r *rand.Rand) wave {
	return stack(layer{0, 1, hide(r, .22, 700, 2100)}, layer{.08, .7, notes(warped, r, .09, "d4", "f4", "a4")}, layer{.02, .3, inhaled(r, .2, 200, 900)})
}

func badCard(r *rand.Rand) wave {
	return stack(layer{0, .7, hide(r, .25, 1200, 300)}, layer{.04, .8, sour(r, pitch("ab2"), .3, .9).sickly(.004, 4)}, layer{.1, .7, whisper(r, .7)}, layer{.12, .6, tentacle(r, .5)}, layer{.12, .5, thump(r, 2)})
}

// Fighting.

func dodge(r *rand.Rand) wave {
	return stack(layer{0, 1, whoosh(r, .36, .1, 1200, 230)}, layer{.12, .6, step(r)}, layer{.13, .4, dragged(r, .2, 420)}, layer{.14, .35, gasp(r, .4)})
}

// guard is a shield that's been hit before.
func guard(r *rand.Rand) wave {
	return stack(layer{0, 1, clang(r, 135+20*r.Float64(), .1)}, layer{.02, .4, links(r, 5, 420)}, layer{0, .4, groan(r, .25, 40, 70, 300)})
}

// blocked is iron. It has to be nothing like being hurt, so there's nothing wet in it.
func blocked(r *rand.Rand) wave {
	return stack(
		layer{0, 1, clang(r, 150+40*r.Float64(), .22)},
		layer{0, .7, metal(r, .9, 520+90*r.Float64(), 22, .12)},
		layer{0, .6, doom(r, 0, 0, .6)},
		layer{.03, .3, links(r, 5, 700)},
	).crushed(1.7)
}

// breaking is an attack being snapped in half. A crack, a great weight going, and then the pieces
// falling on the stone. Something a long way off cries out. It should be the best sound in the game.
func breaking(r *rand.Rand) wave {
	crack := hiss(r, .06).high(steady(1300)).shaped(dies(.0002, .009))
	pieces := scatter(r, 17, 1, func(int) wave { return metal(r, .5, 420+1100*r.Float64(), 14, .08) })
	return stack(
		layer{0, 1.5, crack}, layer{0, 1.1, snap(r, 1.4)},
		layer{0, 1, clang(r, 230, .3)}, layer{.002, .8, metal(r, 1.4, 610, 30, .25)},
		layer{.004, 1, doom(r, 0, 0, 1)}, layer{.01, .6, under(1.2, 150, 32)},
		layer{.12, .5, pieces}, layer{.1, .35, horror(r, 1.2, 640, 190)},
	).crushed(2)
}

// killed is what's left of someone hitting the floor, and what was in them getting out.
func killed(r *rand.Rand) wave {
	body := stack(layer{0, 1, thump(r, 3)}, layer{.01, .7, squelch(r).slowed(1.7)}, layer{.03, .4, scatter(r, 6, .25, func(int) wave { return tap(r, 120+140*r.Float64()) })})
	return stack(
		layer{0, 1, gore(r, 2.2)}, layer{.06, .4, paper(r, .4, 900, 180)}, layer{.34, .9, body},
		layer{.3, .3, throat(r, 1.1, 210, 58, .8, ooh).inhuman(43)}, layer{.55, .3, horror(r, .9, 330, 95)}, layer{.5, .25, whisper(r, .9)},
	).crushed(1.5)
}

func swing(r *rand.Rand) wave {
	return stack(layer{0, 1, whoosh(r, .42, .24, 110, 820)}, layer{.1, .3, groan(r, .28, 90, 60, 700)}, layer{.17, .25, metal(r, .4, 640, 14, .07)})
}

func shot(r *rand.Rand) wave {
	twang := plucked(r, 49, .5, .5, .5).shaped(dies(.0005, .1))
	return stack(layer{0, 1, twang}, layer{0, .6, snap(r, 1.8)}, layer{0, .4, groan(r, .1, 120, 70, 380)}, layer{.02, .9, whoosh(r, .26, .1, 1900, 600)})
}

// hurt is you. Afterwards, there's your heart.
func hurt(r *rand.Rand) wave {
	return stack(layer{0, 1, gore(r, 2.3)}, layer{.03, .4, throat(r, .3, 170, 105, .8, aah)}, layer{.3, .5, heart(r)}).crushed(1.5)
}

func hurtHard(r *rand.Rand) wave {
	return stack(
		layer{0, 1, gore(r, 3)}, layer{0, .9, doom(r, 0, 0, 1)}, layer{.01, .6, snap(r, 2.6)}, layer{.04, .45, throat(r, .6, 190, 88, .9, aah)},
		layer{.08, .1, tinnitus(2)}, layer{.55, .5, heart(r)}, layer{1.05, .35, heart(r)}, layer{.5, .2, whisper(r, 1)},
	).crushed(1.6)
}

// What they're up to.

// windUp is somebody lifting something that's too heavy for a person.
func windUp(r *rand.Rand) wave {
	return stack(layer{0, .7, inhaled(r, .5, 110, 620)}, layer{.02, .8, groan(r, .5, 22, 70, 190)}, layer{.06, .6, growl(r, .5, 58, 84, 1)}, layer{.1, .3, dragged(r, .4, 420)})
}

// cast is a word that shouldn't be said, by more than one mouth, and something answers.
func cast(r *rand.Rand) wave {
	word := func(name string) wave { return chant(r, pitch(name), .6, .9) }
	voices := stack(layer{0, 1, word("d3")}, layer{0, .8, word("ab2")}, layer{.02, .6, word("eb3")}).sickly(.005, 2.3)
	return stack(layer{0, 1, voices}, layer{0, .6, whisper(r, .8)}, layer{0, .5, inhaled(r, .6, 160, 1500)}, layer{.55, .6, doom(r, 0, 0, .8)}, layer{.5, .35, horror(r, .9, 120, 56)})
}

// drag is a step, and then the foot that doesn't work as well.
func drag(r *rand.Rand) wave {
	return stack(layer{0, 1, step(r)}, layer{0, .5, thump(r, 1.4)}, layer{.12, .6, dragged(r, .26, 260)}, layer{.3, .8, step(r)}, layer{.1, .25, links(r, 4, 520)})
}

// taunt is a yell from two throats at once, and then a shield being banged.
func taunt(r *rand.Rand) wave {
	yell := throat(r, .8, 150, 82, .8, aah).plus(0, throat(r, .8, 224, 118, .85, aah), .7).inhuman(41)
	return stack(layer{0, 1, yell.crushed(1.8)}, layer{0, .4, growl(r, .8, 66, 40, 1)}, layer{.64, .9, clang(r, 105, .2)}, layer{.84, 1, clang(r, 92, .28)}).crushed(1.4)
}

// joined is something pulling itself in, and it isn't on its feet yet.
func joined(r *rand.Rand) wave {
	return stack(
		layer{0, .7, crawl(r, pitch("d2"), .8, .8)}, layer{0, 1, tentacle(r, .8)}, layer{.05, .5, dragged(r, .7, 200)},
		layer{.35, .5, growl(r, .7, 48, 66, 1)}, layer{.7, .8, thump(r, 2.4)}, layer{.9, .9, thump(r, 2.8)},
	)
}

// delayed is a knife being wound back up on its chain.
func delayed(r *rand.Rand) wave {
	var ratchet wave
	for n := range 6 {
		ratchet = ratchet.plus(float64(n)*.06, clang(r, 210*math.Pow(1.07, float64(n)), .025), .7+.05*float64(n))
	}
	return stack(layer{0, 1, ratchet}, layer{0, .5, groan(r, .42, 40, 96, 320)}, layer{.02, .4, links(r, 10, 560)})
}

// stunned is a bell, and your head's inside it.
func stunned(r *rand.Rand) wave {
	toll := struck(1.6, 155, church).plus(0, struck(1.6, 164, church), .8).sickly(.004, 5.5)
	return stack(layer{0, 1, toll}, layer{0, .7, thump(r, 2)}, layer{.05, .16, tinnitus(1.6)}, layer{.1, .3, whisper(r, .8).backwards()})
}

// How you are.

// healed is warm, for a moment. Nobody sings like that for nothing.
func healed(r *rand.Rand) wave {
	sung := func(name string) wave { return choir(ooh)(r, pitch(name), .8, .8) }
	return stack(layer{0, 1, notes(glass, r, .14, "d4", "a4", "d5")}, layer{0, .8, sung("d3")}, layer{.05, .7, sung("a3")}, layer{0, .5, inhaled(r, .4, 240, 900)}, layer{.4, .35, breath(r, .8)})
}

func curse(r *rand.Rand) wave {
	low := sour(r, pitch("eb2"), .3, .9).plus(.16, sour(r, pitch("d2"), .5, .9), .9).sickly(.006, 3)
	return stack(layer{0, 1, low}, layer{0, .7, whisper(r, 1)}, layer{.05, .5, tentacle(r, .7)}, layer{.1, .5, horror(r, .9, 230, 100)}, layer{0, .4, under(.9, 74, 34)})
}

// overexert is something in you going that shouldn't have.
func overexert(r *rand.Rand) wave {
	return stack(
		layer{0, 1, snap(r, 2.2)}, layer{0, .9, thump(r, 2.8)}, layer{0, .7, groan(r, .22, 130, 40, 240)}, layer{.02, .5, squelch(r).slowed(1.5)},
		layer{.05, .6, throat(r, .5, 185, 96, .9, aah)}, layer{.45, .5, heart(r)}, layer{.5, .3, ragged(r, .7)},
	).crushed(1.6)
}

// locked is one bolt after another, and each of them is bigger.
func locked(r *rand.Rand) wave {
	var bolts wave
	for n := range 3 {
		bolts = bolts.plus(float64(n)*.14, clang(r, 128-22*float64(n), .1+.05*float64(n)), .8+.15*float64(n))
	}
	return stack(layer{0, 1, bolts}, layer{0, .4, links(r, 12, 420)}, layer{.28, .6, doom(r, 0, 0, .8)})
}

// turn is every knife dropping a line, and then your new cards. You hear it a lot, so it's short.
func turn(r *rand.Rand) wave {
	w := stack(layer{0, 1, clang(r, 160, .05)}, layer{0, .5, links(r, 5, 620)}, layer{.03, .5, thump(r, 1.6)})
	for n := range 3 {
		w = w.plus(.14+.07*float64(n), hide(r, .11, 800, 1900).evened(.3), .4)
	}
	return w
}

// end is a candle being pinched out.
func end(r *rand.Rand) wave {
	return stack(layer{0, 1, press(r)}, layer{0, .7, thump(r, 1.8)}, layer{.04, .6, whoosh(r, .35, .06, 700, 130)}, layer{.1, .3, whisper(r, .5)})
}

// A fight.

func startFight(r *rand.Rand) wave {
	drums := doom(r, 0, 0, 1).plus(.24, doom(r, 0, 0, .8), .8).plus(.5, doom(r, 0, 0, 1), 1.2)
	call := func(name string) wave { return maw(r, pitch(name), .9, .95) }
	return stack(
		layer{0, 1, drums}, layer{.04, .5, groan(r, .46, 60, 170, 620)}, layer{.5, .8, clang(r, 88, .4)},
		layer{.5, .8, call("d2")}, layer{.5, .5, call("ab2")}, layer{.55, .5, growl(r, 1.1, 60, 32, 1)},
	).crushed(1.6)
}

// won is only that it's quiet again. You can hear how big it is down here.
func won(r *rand.Rand) wave {
	sung := func(name string) wave { return choir(ooh)(r, pitch(name), 1.3, .8) }
	return stack(
		layer{0, 1, bell(r, pitch("d3"), .8, .8).shaped(held(.0005, 1.8, .5))}, layer{0, .5, doom(r, 0, 0, .7)},
		layer{.12, .7, notes(dulcimer, r, .22, "d3", "a3", "d4", "f4").shaped(held(.0005, 1.8, .5))}, layer{.1, .5, sung("d3")}, layer{.1, .5, sung("a3")}, layer{.3, .25, breath(r, 1.2)},
	)
}

func thunder(r *rand.Rand) wave {
	rolls := drift(r, 8)
	roll := hiss(r, 2.6).low(slides(1100, 90, .3)).shaped(func(t float64) float64 { return math.Pow(.5+.5*rolls(t), 1.5) * math.Exp(-t/.8) })
	return stack(layer{0, 1, zap(r)}, layer{.02, 1, roll}, layer{.01, .9, doom(r, 0, 0, 1)}, layer{0, .7, snap(r, 2)}, layer{.3, .35, horror(r, 1.4, 170, 60)}).crushed(2)
}

func zap(r *rand.Rand) wave {
	arcs := drift(r, 240)
	w := hiss(r, .5).high(steady(800)).shaped(func(t float64) float64 { return math.Pow(.5+.5*arcs(t), 3) * math.Exp(-t/.12) })
	hum := buzz(.5, func(t float64) float64 { return 55 + 600*math.Abs(math.Sin(t*90))*math.Exp(-t*9) }, 0).shaped(dies(.0005, .13))
	return stack(layer{0, 1, w}, layer{0, .8, hum}, layer{0, .9, snap(r, 1.2)}, layer{0, .6, under(.5, 110, 40)})
}

func placed(r *rand.Rand) wave {
	return stack(layer{0, 1, thump(r, 2.8)}, layer{0, .6, clang(r, 110, .12)}, layer{.04, .5, dragged(r, .3, 230)}, layer{.05, .3, links(r, 7, 420)})
}

// The board.

// slab is the lid of something being pushed across.
func slab(r *rand.Rand) wave {
	return stack(layer{0, 1, dragged(r, .42, 170)}, layer{0, .4, groan(r, .36, 24, 48, 130)}, layer{.3, 1, thump(r, 2.8)}, layer{.3, .5, press(r)})
}

// commit is a chain running out, and a great door. There's no going back now.
func commit(r *rand.Rand) wave {
	return stack(layer{0, .7, links(r, 30, 380).backwards().shaped(hump(.5, .9))}, layer{0, .5, inhaled(r, .42, 90, 500)}, layer{.42, 1.2, slam(r)}, layer{.46, .5, chant(r, pitch("d2"), .9, .9)}, layer{.7, .3, horror(r, 1.2, 140, 60)}).crushed(1.5)
}

// steps are yours. The last one might not be.
func steps(r *rand.Rand) wave {
	foot := func() wave {
		return stack(layer{0, 1, step(r)}, layer{0, .5, thump(r, 1.3)}, layer{.02, .3, drip(r, 260+200*r.Float64(), 0, 1)})
	}
	return foot().plus(.24, foot(), .8).plus(.48, foot(), .9).plus(.8, foot().low(steady(420)), .3)
}

// found is a lid that nobody's lifted for a long time, and the air that was in there.
func found(r *rand.Rand) wave {
	return stack(layer{0, .6, clang(r, 170, .06)}, layer{.03, 1, groan(r, .6, 22, 80, 190)}, layer{.4, .5, breath(r, .9)}, layer{.45, .6, notes(dulcimer, r, .16, "d3", "a3", "eb4").sickly(.003, 3)}, layer{.5, .3, whisper(r, .7)})
}

// memory comes back the wrong way round, and then you nearly have it.
func memory(r *rand.Rand) wave {
	back := notes(warped, r, .09, "a4", "f4", "d4")
	back = back[:samples(.4)].backwards()
	return stack(layer{0, .8, back}, layer{0, .5, inhaled(r, .4, 200, 1300)}, layer{.38, 1, notes(warped, r, .17, "d4", "f4", "a4", "ab4").sickly(.004, 2.6)}, layer{.2, .5, whisper(r, 1.4)}, layer{.4, .4, horror(r, 1.2, 220, 130)})
}

func remembered(r *rand.Rand) wave {
	sung := func(name string) wave { return choir(aah)(r, pitch(name), 1.4, .9) }
	return stack(
		layer{0, 1, bell(r, pitch("d3"), .8, .9).shaped(held(.0005, 2, .5))}, layer{0, .8, doom(r, 0, 0, .9)}, layer{.02, .7, notes(dulcimer, r, .15, "d3", "f3", "a3", "d4", "f4").shaped(held(.0005, 2, .5))},
		layer{0, .6, sung("d3")}, layer{0, .5, sung("a3")}, layer{.05, .4, sung("d4")}, layer{.1, .5, chant(r, pitch("d2"), 1.4, .9)}, layer{.2, .3, whisper(r, 1.4)},
	).crushed(1.3)
}

// rested is a fire, and a breath that doesn't hurt. Leave it alone.
func rested(r *rand.Rand) wave {
	return stack(layer{0, .7, burning(r, 1.6)}, layer{.05, .8, breath(r, 1)}, layer{.1, 1, notes(lute, r, .22, "d3", "a3", "d4", "f4")})
}

func equipped(r *rand.Rand) wave {
	return stack(layer{0, .8, hide(r, .24, 300, 800)}, layer{.1, .7, clang(r, 270, .05)}, layer{.13, .5, links(r, 9, 480)}, layer{.26, 1, clang(r, 150, .1)}, layer{.26, .5, thump(r, 1.6)})
}

// coins are heavy, and dirty, and something noticed.
func coins(r *rand.Rand) wave {
	falling := scatter(r, 14, .6, func(int) wave { return metal(r, .3, 620+700*r.Float64(), 12, .06) })
	return stack(layer{0, 1, falling}, layer{0, .4, hide(r, .3, 400, 700)}, layer{.3, .55, whisper(r, 1)}, layer{.4, .4, horror(r, .9, 150, 84)})
}

// threat is the eye opening a little more. It's wet.
func threat(r *rand.Rand) wave {
	return stack(layer{0, 1, heart(r)}, layer{.05, .7, tentacle(r, .5)}, layer{0, .7, crawl(r, pitch("d3"), .9, .7)}, layer{.55, .9, heart(r)}, layer{.3, .4, horror(r, 1, 110, 70)})
}

// noticed is him, turning round.
func noticed(r *rand.Rand) wave {
	call := func(name string) wave { return maw(r, pitch(name), 1.4, .95) }
	return stack(
		layer{0, 1, doom(r, 0, 0, 1)}, layer{0, .7, clang(r, 58, .6)}, layer{.04, .8, call("d2")}, layer{.04, .6, call("eb2")}, layer{.04, .5, call("ab2")},
		layer{0, .6, crawl(r, pitch("d4"), 1.2, .9)}, layer{.3, .6, horror(r, 1.6, 520, 110)}, layer{1.3, .6, heart(r)}, layer{1.9, .5, heart(r)},
	).crushed(1.8)
}

// keeperComes is a bell that nobody should be ringing, and what comes when it does.
func keeperComes(r *rand.Rand) wave {
	toll := func() wave {
		return stack(layer{0, 1, bell(r, pitch("d2"), 1, 1)}, layer{0, .6, bell(r, pitch("eb3"), 1, .7)}, layer{0, 1, slam(r)})
	}
	said := func(name string) wave { return chant(r, pitch(name), 1.7, .9) }
	roar := growl(r, 2, 50, 24, 1).inhuman(31).plus(.1, throat(r, 1.7, 300, 74, .9, aah).inhuman(71), 1)
	return stack(
		layer{0, 1, toll()}, layer{.3, .6, said("d3")}, layer{.3, .5, said("eb3")}, layer{.3, .5, said("ab2")},
		layer{.35, 1.1, roar.crushed(2)}, layer{.2, .6, under(2.4, 92, 31)}, layer{.4, .5, horror(r, 1.8, 480, 90)}, layer{1.7, 1, toll()},
	).crushed(1.4).shaped(held(.0005, 3, .5))
}

// Cards of their own.

func rain(r *rand.Rand) wave {
	gusts := drift(r, 5)
	w := hiss(r, 1.8).band(steady(1300), .5).shaped(hump(.5, 1.8)).shaped(func(t float64) float64 { return .65 + .35*gusts(t) })
	drops := scatter(r, 45, 1.3, func(int) wave { return drip(r, 300+800*r.Float64(), 0, .8) })
	return stack(layer{0, 1, w}, layer{0, .5, drops}, layer{.2, .4, horror(r, 1.2, 150, 90)}, layer{.1, .25, whisper(r, 1.3)})
}

func totem(r *rand.Rand) wave {
	drums := doom(r, 0, 0, .8).plus(.17, skin(r, 0, 0, .7), .5).plus(.34, doom(r, 0, 0, .95), .9)
	return stack(layer{0, 1, drums}, layer{.05, .8, chant(r, pitch("d2"), .8, .9)}, layer{.05, .4, chant(r, pitch("ab2"), .8, .9)}, layer{.1, .5, bones(.6, 9)(r)})
}

func sand(r *rand.Rand) wave {
	grains := scatter(r, 70, .32, func(int) wave { return hiss(r, .012).band(steady(1500+2300*r.Float64()), 2).shaped(dies(.0004, .002)) })
	return stack(layer{0, .8, whoosh(r, .32, .1, 500, 2000)}, layer{.05, 1, grains}, layer{.06, .4, dragged(r, .3, 800)})
}

// wet is blood, and then it dripping on the stone.
func wet(r *rand.Rand) wave {
	w := stack(layer{0, 1, squelch(r).slowed(1.6)}, layer{0, .6, tentacle(r, .3)}, layer{.02, .4, snap(r, 1.6)})
	for n, at := range []float64{.4, .66, 1.02} {
		w = w.plus(at, drip(r, 150+60*r.Float64(), 0, 1).slowed(1.4).evened(.3), .5-.12*float64(n))
	}
	return w
}

func bubbles(r *rand.Rand) wave {
	rising := scatter(r, 13, .7, func(int) wave { return drip(r, 90+230*r.Float64(), 0, .9).slowed(1.3) })
	return stack(layer{0, 1, rising}, layer{0, .7, flies(r, .9)}, layer{.05, .6, squelch(r).slowed(1.6)}, layer{0, .3, sour(r, pitch("b1"), .4, .6)})
}
