package main

import (
	"math/rand/v2"
	"strings"
)

// tunes is all of the music. They're all made from one tune: it climbs d, f, a, and then it slips
// to a flat, which is as far from home as a note can get. It only finds its way back when you do.
func tunes() []*score {
	return append([]*score{title(), wandering(), fight(), keeper(), camp(), escaped(), died()}, dreads()...)
}

// title is a waltz in a house with nobody left in it.
func title() *score {
	s := &score{name: "title", speed: 62, bar: 3, beats: 96, loud: -22, hall: 6}
	first := "dm ddim eb dm dm ebm a dm"
	second := "fm abm ebm bbm dm eb a a"
	climb := "d4/1 f4 a4 | ab4/3 | g4/1 f4 eb4 | d4/3 | d4/1 f4 a4 | bb4/2 gb4/1 | e4/1.5 bb3/.5 c#4/1 | d4/3 |"
	over := "f4/1 ab4 c5 | b4/3 | bb4/1 gb4 eb4 | f4/3 | a4/1 d5 f5 | eb5/2 bb4/1 | a4/1.5 g4/.5 e4/1 | c#4/3 |"
	s.parts = []part{
		{name: "organ", voice: organ, loud: -25, side: -.15, far: .7, notes: all(softer(.7, s.chorded(12, second)), s.chorded(20, first))},
		{name: "wail", voice: wail, loud: -20, side: .15, far: .8, notes: all(s.play(4, climb), s.play(12, over), s.play(20, climb))},
		{name: "low strings", voice: viol, loud: -24, side: -.4, far: .6, notes: s.play(12,
			"f2/3 | ab2 | eb2 | bb2 | d2 | eb2 | a2 | a2 | d2 | ab2 | eb2 | d2 | d2 | eb2 | a2 | d2 |")},
		{name: "lute", voice: lute, loud: -24, side: -.3, far: .5, notes: all(
			s.picked(4, "1-2-3-", first), s.picked(12, "1-3-2-", second), s.picked(20, "123432", first))},
		{name: "music box", voice: warped, loud: -26, side: .5, far: 1.1, notes: all(
			s.play(0, "d5/1 f5 a5 | ab5/3 | d5/1 f5 a5 | ab5/2 eb5/1 |"), s.play(11, "-/1 a5/.5 ab5 f5 d5 |"),
			softer(.7, higher(12, s.play(20, climb))), s.play(28, "d5/1 f5 a5 | ab5/3 | -/1 d5 f5 | -/3 |"))},
		{name: "chant", voice: chant, loud: -26, wide: true, far: .9, notes: all(
			softer(.7, s.play(8, "d2/6 | eb2/6 |")), s.play(20, "d3/3 | d3 | eb3 | d3 | d3 | eb3 | a2 | d3 |"))},
		{name: "choir", voice: choir(ooh), loud: -28, wide: true, far: 1.1, notes: s.chorded(20, first)},
		{name: "bell", voice: bell, loud: -27, side: -.35, far: 1, notes: all(
			s.play(0, "d2/3 |"), s.play(4, "d2/3 |"), s.play(12, "f2/3 |"), s.play(20, "d2!/3 |"), s.play(24, "d2/3 |"), s.play(28, "d2/3 |"))},
		{name: "doom", voice: doom, loud: -28, far: .7, notes: all(s.drummed(12, 8, "x-----"), s.drummed(20, 8, "X---o-"))},
		{name: "crawl", voice: crawl, loud: -29, wide: true, far: .8, notes: all(s.play(11, "d3/3 |"), s.play(19, "a3/3 |"), s.play(27, "d3/3 |"))},
		{name: "asleep", voice: asleep, loud: -34, far: .7, notes: droning(s, 16, "a4")},
		{name: "whispers", voice: whispers, loud: -37, side: .8, far: .6, notes: all(s.play(10, "a4/5 -/1 |"), s.play(29, "a4/6 |"))},
		{name: "more whispers", voice: whispers, loud: -38, side: -.8, far: .6, notes: all(s.play(18, "a4/4 -/2 |"), s.play(30, "a4/4 -/2 |"))},
		{name: "endless", voice: endless, loud: -37, wide: true, far: .5, notes: droning(s, 6, "d1")},
		{name: "drone", voice: drone, loud: -32, wide: true, far: .4, notes: droning(s, 8, "d2", "a2")},
	}
	return s
}

// droning is one long note after another, each starting before the last has gone.
func droning(s *score, many float64, names ...string) []note {
	var notes []note
	each := s.beats / many
	for i := range int(many) {
		for _, name := range names {
			notes = append(notes, note{at: float64(i) * each, long: each, hz: pitch(name), hard: usualHard})
		}
	}
	return notes
}

// wandering is for the dungeon, between fights. It's hardly music at all. It's somewhere much too big,
// with you in it, and there's room to think. A string takes a step and waits. A pipe tries to remember the tune. Halfway through, the
// floor goes away, and there are people singing underneath it. Nothing's breathing or whispering in
// here, because that comes with threat. See dreads.
func wandering() *score {
	s := &score{name: "dungeon", speed: 58, bar: 4, beats: 128, loud: -26, hall: 7.5}
	r := rand.New(rand.NewPCG(4, 7))
	steps := all(s.creeping(2, "d2 d2 ab1 ab1 g1 g1 a1 a1 d2 d2"), s.creeping(20, "d2 d2 b1 b1 bb1 bb1 a1 a1 d2 d2 d2"))
	s.parts = []part{
		{name: "bass", voice: bass, loud: -26, far: .5, notes: steps},
		{name: "pipe", voice: pipe, loud: -25, side: .3, far: 1.7, notes: all(
			s.play(4, "-/1 d4 f4 a4 | ab4/4 |"), s.play(10, "-/1 d4 f4 a4 | bb4/3 ab4/1 | f4/2 eb4 | d4/4 |"),
			softer(.75, s.play(24, "-/1 f4 ab4 c5 | b4/4 | -/1 bb4 ab4 e4 | eb4/4 |")))},
		{name: "scraped", voice: scraped, loud: -30, side: -.6, far: 1.4, notes: all(
			s.play(1, "eb4/8 |"), s.play(14, "ab4/8 |"), s.play(22, "a3/8 |"), s.play(29, "eb5/8 |"))},
		{name: "choir", voice: choir(ooh), loud: -30, wide: true, far: 1.5, notes: s.chorded(16, "ddim ebm ddim abm")},
		{name: "music box", voice: warped, loud: -33, side: .65, far: 1.7, notes: all(
			s.play(8, "-/1 a5/.5 ab5 f5 d5 -/1 |"), s.play(21, "-/2 d5/.5 f5 a5 ab5 |"), s.play(31, "-/1 a5/.5 ab5 f5 d5 -/1 |"))},
		{name: "bell", voice: bell, loud: -31, side: -.35, far: 1.6, notes: all(s.play(0, "d2/4 |"), s.play(16, "d2/4 | - | eb2 | - |"))},
		{name: "knocks", voice: knock, loud: -34, side: .7, far: 1.8, notes: all(
			s.drummed(6, 1, "----------x-x---"), s.drummed(13, 1, "--------x-x-x---"), s.drummed(26, 1, "----------x-x---"))},
		{name: "drone", voice: drone, loud: -32, wide: true, far: .5, notes: droning(s, 8, "d2")},
		{name: "wind", voice: wind, loud: -36, wide: true, far: .4, notes: all(windy(s, 7, 260), windy(s, 5, 520))},
		{name: "drips", voice: drip, loud: -38, side: .4, far: 2.4, notes: scattered(r, 24, s.beats, 420, 1300)},
	}
	return s
}

// creeping is a low string following the chords, one bar for each. It takes a step, thinks about
// it, and then it waits before it goes on.
func (s *score) creeping(from float64, roots string) []note {
	down, wait := []int{0, -1, -1, 1, 0, -1, -1, -1}, []int{6, -1, -1, -1, -1, -1, 3, -1}
	var notes []note
	for i, root := range words(roots) {
		notes = append(notes, s.riff(from+float64(i), pick(i%2 == 0, down, wait), root)...)
	}
	return notes
}

func windy(s *score, many float64, hz float64) []note {
	notes := droning(s, many, "a4")
	for i := range notes {
		notes[i].hz = hz * (1 + .25*float64(i%3))
	}
	return notes
}

// riff is a pattern of low notes that follows the chords. Each number is how many steps it is
// above the bottom one.
func (s *score) riff(from float64, steps []int, roots string) []note {
	var notes []note
	each := s.bar / float64(len(steps))
	for i, root := range words(roots) {
		for j, up := range steps {
			if up < 0 {
				continue
			}
			at := (from+float64(i))*s.bar + float64(j)*each
			notes = append(notes, note{at: at, long: each, hz: pitch(root) * semitones(up), hard: pick(j%4 == 0, .9, .64)})
		}
	}
	return notes
}

// fight is a march, and it doesn't care whether you keep up. The low strings grind round a note that
// doesn't fit, and somebody's hitting iron.
func fight() *score {
	s := &score{name: "fight", speed: 112, bar: 4, beats: 160, loud: -22, hall: 2.8}
	falling := "d2 d2 d2 eb2 b1 bb1 bb1 a1"
	over := "ab1 ab1 g1 g1 eb2 eb2 a1 a1"
	grind := []int{0, 0, 12, 0, 1, 0, 6, 3}
	theme := "d4/1.5 f4/.5 a4/2 | ab4/4 | g4/1.5 f4/.5 eb4/1 f4 | gb4/2 eb4 | d4/1.5 f4/.5 b4/2 | bb4/1 ab4 f4/2 | f4/1.5 ab4/.5 d5/2 | c#5/1 bb4 a4/2 |"
	answer := "eb5/2 b4 | c5/1 b4 ab4/2 | d5/2 bb4 | c5/1 bb4 g4/2 | gb5/2 eb5 | f5/1 eb5 bb4/2 | e5/2 c#5 | bb4/1 g4 a4/2 |"
	calls := "d2!/3 eb2/1 | d2/4 | d2!/3 eb2/1 | eb2/4 | b1!/3 b1/1 | bb1/4 | bb1!/3 bb1/1 | a1/4 |"
	march := "X-----x-X--x--x-"
	s.parts = []part{
		{name: "low strings", voice: chop, loud: -21, wide: true, far: .3, notes: all(
			s.riff(4, grind, "d2 d2 d2 eb2"), s.riff(8, grind, falling), s.riff(16, grind, falling), s.riff(24, grind, over),
			softer(.8, s.riff(36, grind, "b1 bb1 bb1 a1")))},
		{name: "bass", voice: bass, loud: -28, far: .1, notes: s.riff(8, []int{0, -1, -1, 0, -1, -1, 0, -1}, falling+" "+falling+" "+over)},
		{name: "maw", voice: maw, loud: -23, side: -.15, far: .5, notes: all(s.play(0, "d2!/4 | - | d2! | eb2 |"), s.play(16, calls), s.play(32, "d2!/4 | - | eb2! | - | b1! | bb1! | bb1! | a1! |"))},
		{name: "wail", voice: wail, loud: -20, side: .2, far: .6, notes: all(s.play(8, theme), higher(12, softer(.8, s.play(16, theme))), s.play(24, answer))},
		{name: "low wail", voice: viol, loud: -22, side: -.3, far: .5, notes: s.play(16, theme)},
		{name: "chant", voice: chant, loud: -23, wide: true, far: .7, notes: all(
			s.play(16, "d3/4 | d3 | d3 | eb3 | b2 | bb2 | bb2 | a2 |"), s.play(32, "d2+d3/8 | d2+eb3/8 | b1+b2/8 | bb1+bb2/4 | a1+a2 |"))},
		{name: "choir", voice: choir(aah), loud: -24, wide: true, far: .9, notes: s.chorded(24, "abm abm gm gm ebm ebm a a")},
		{name: "shiver", voice: shiver, loud: -29, side: .5, far: .9, notes: all(
			s.play(4, "d5/8 | d5+eb5/8 |"), s.play(12, "b4/4 | bb4 | d5 | c#5 |"), s.play(32, "a5/8 | bb5/8 | b5/8 | bb5+d5/4 | a5+c#5 |"))},
		{name: "crawl", voice: crawl, loud: -25, wide: true, far: .7, notes: all(s.play(7, "eb3/4 |"), s.play(23, "a3/4 |"), s.play(38, "a3/8 |"))},
		{name: "doom", voice: doom, loud: -30, far: .35, notes: all(
			s.drummed(0, 4, "X---------------"), s.drummed(4, 4, "X-----------x-x-"), s.drummed(8, 15, march), s.drummed(23, 1, "X-X-X-X-XxXxXXXX"),
			s.drummed(24, 7, march), s.drummed(31, 1, "X-----X---X-X-XX"), s.drummed(32, 4, "X---------------"), s.drummed(36, 3, "X-----x-X-------"), s.drummed(39, 1, "X---x---X-x-XxXX"))},
		{name: "skin", voice: skin, loud: -26, side: -.3, far: .4, notes: all(s.drummed(8, 24, "o-oox-oo-ooox-ox"), s.drummed(36, 4, "--o-x-o---o-x-oo"))},
		{name: "anvil", voice: anvil, loud: -26, side: .35, far: .7, notes: all(
			s.drummed(0, 8, "--------X-------"), s.drummed(8, 24, "----X-------X--o"), s.drummed(32, 8, "--------X-------"))},
		{name: "shackles", voice: shackles, loud: -32, side: -.55, far: .5, notes: all(s.drummed(0, 32, "x-o-x-oox-o-x-xo"), s.drummed(36, 4, "x-o-x-oox-o-x-xo"))},
		{name: "drone", voice: drone, loud: -33, wide: true, far: .4, notes: droning(s, 8, "d2")},
	}
	return s
}

// limping is one bar of seven for each note: a long step, and two that are too short.
func limping(names string) string {
	var bars []string
	for _, name := range words(names) {
		bars = append(bars, name+"!/3 "+name+"/2 "+name+" |")
	}
	return strings.Join(bars, " ")
}

// keeper has seven beats in each bar, so there's always one missing. He's heavy, he limps, and he
// doesn't stop. In the middle he does, and that's worse.
func keeper() *score {
	s := &score{name: "keeper", speed: 222, bar: 7, beats: 336, loud: -21, hall: 4.2}
	stomp := "d2!/3 eb2/2 d2 | d2!/3 ab2/2 a2 | d2!/3 eb2/2 d2 | b1!/3 bb1/2 a1 |"
	stomps := stomp + " " + stomp
	roots := "d2 ab1 g1 d2 eb2 b1 bb1 a1"
	under := "dm abm gm dm ebm bdim bb a"
	long := "a4/5 d5/2 | b4/3 ab4/4 | bb4/5 g4/2 | a4/7 | gb4/3 bb4/2 eb5 | d5/5 b4/2 | d5/3 f5/4 | e5/3 c#5/4 |"
	dig := []int{0, 0, 1, 0, 0, 6, 3}
	still := "d2 d2 d2 d2 d2 d2 d2 d2"
	march, hard := "X-----x---x---", "X--x--X-x-X-xx"
	s.parts = []part{
		{name: "maw", voice: maw, loud: -21, side: -.1, far: .45, notes: all(s.play(0, stomps), s.play(8, stomps), s.play(16, limping(roots)), s.play(32, limping(roots)), s.play(40, stomps))},
		{name: "low strings", voice: chop, loud: -23, wide: true, far: .3, notes: all(
			s.riff(8, dig, still), s.riff(16, []int{0, 12, 0, 0, 12, 0, 1}, roots), s.riff(32, []int{0, 12, 0, 0, 12, 0, 1}, roots), s.riff(40, dig, still))},
		{name: "organ", voice: organ, loud: -23, side: .1, far: .8, notes: all(s.chorded(32, under), softer(.7, s.chorded(40, "ddim ddim ebm ddim ddim ddim ebm a")))},
		{name: "chant", voice: chant, loud: -21, wide: true, far: .7, notes: all(
			s.play(8, "d3/7 | d3 | eb3 | d3 | d3 | ab2 | eb3 | a2 |"), softer(.35, s.play(25, "d3/7 | eb3+ab2/14 | d3+ab2/14 | b2+bb2/14 |")), s.play(40, "d3+ab3/7 | d3 | eb3 | d3 | d3+ab3 | ab2 | eb3 | a2 |"))},
		{name: "choir", voice: choir(aah), loud: -22, wide: true, far: .9, notes: all(softer(.8, s.chorded(16, under)), s.chorded(32, under))},
		{name: "wail", voice: wail, loud: -20, wide: true, far: .7, notes: all(s.play(16, long), s.play(32, long))},
		{name: "singing", voice: choir(ooh), loud: -25, side: .3, far: 1.3, notes: s.play(24, "a4/7 | ab4 | f4 | d4 | d4/3 f4/4 | a4/7 | bb4/3 ab4/4 | e4/7 |")},
		{name: "shiver", voice: shiver, loud: -28, side: -.5, far: .9, notes: all(
			s.play(12, "d5+eb5/14 | ab5+a5/14 |"), s.play(28, "d5/14 | d5+eb5+a5/14 |"), s.play(40, "a5/14 | bb5/14 | b5/14 | eb5+a5/14 |"))},
		{name: "crawl", voice: crawl, loud: -24, wide: true, far: .8, notes: all(s.play(7, "d3/7 |"), s.play(15, "a3/7 |"), s.play(30, "a2/14 |"), s.play(46, "d3/14 |"))},
		{name: "endless", voice: endless, loud: -31, wide: true, far: .6, notes: droning(s, 12, "d1")},
		{name: "bell", voice: bell, loud: -23, side: .3, far: .9, notes: all(
			s.play(0, "d2!/7 |"), s.play(4, "d2!/7 |"), s.play(8, "d2!/7 |"), s.play(16, "d2!/7 |"), s.play(24, "d2!/7 | - | eb3 | - | d2 | - | ab2 | - |"), s.play(32, "d2!/7 |"), s.play(36, "eb2!/7 |"), s.play(40, "d2!/7 |"))},
		{name: "doom", voice: doom, loud: -29, wide: true, far: .4, notes: all(
			s.drummed(0, 8, march), s.drummed(8, 15, hard), s.drummed(23, 1, "X-X-X-XXXXXXXX"), s.drummed(24, 6, "x-o-----------"),
			s.drummed(30, 2, "X-x-X-x-X-XxXX"), s.drummed(32, 15, hard), s.drummed(47, 1, "X-X-X-X-------"))},
		{name: "skin", voice: skin, loud: -26, side: .35, far: .4, notes: all(s.drummed(8, 16, "oxo-x-ooxo-xox"), s.drummed(32, 15, "oxo-x-ooxo-xox"))},
		{name: "anvil", voice: anvil, loud: -25, side: -.35, far: .8, notes: all(s.drummed(4, 20, "------X---x---"), s.drummed(32, 16, "------X---X---"))},
		{name: "shackles", voice: shackles, loud: -32, side: .55, far: .5, notes: all(s.drummed(0, 24, "x-o-x-xox-o-xo"), s.drummed(32, 16, "x-o-x-xox-o-xo"))},
		{name: "whispers", voice: whispers, loud: -31, side: .85, far: .6, notes: s.play(25, "a4/14 | -/7 | a4/14 |")},
		{name: "more whispers", voice: whispers, loud: -32, side: -.85, far: .6, notes: s.play(26, "a4/14 | -/7 | a4/14 |")},
		{name: "drone", voice: drone, loud: -33, wide: true, far: .4, notes: droning(s, 12, "d2")},
	}
	return s
}

// camp is as safe as it gets. The fire's real, and so is the lute.
func camp() *score {
	s := &score{name: "camp", speed: 66, bar: 3, beats: 72, loud: -25, hall: 3}
	r := rand.New(rand.NewPCG(9, 2))
	first, then, rest := "dm gm dm a bb gm a dm", "gm dm c a gm dm a dm", "dm gm bb a dm gm a d"
	s.parts = []part{
		{name: "lute", voice: lute, loud: -21, side: -.2, far: .4, notes: all(s.picked(0, "1-3-2-", first), s.picked(8, "123432", then), s.picked(16, "1-3-2-", rest))},
		{name: "singing lute", voice: lute, loud: -20, side: .25, far: .5, notes: s.play(0,
			"d4/1 f4 a4 | bb4/2 g4/1 | a4/2 f4/1 | e4/3 | f4/1 d4 bb3 | d4/1.5 c4/.5 bb3/1 | a3/1 c#4 e4 | d4/3 |")},
		{name: "wail", voice: wail, loud: -24, side: .15, far: .8, notes: softer(.7, s.play(8,
			"g4/1 bb4 g4 | f4/3 | e4/1 g4 e4 | c#4/3 | g4/1 a4 bb4 | a4/2 f4/1 | e4/1 f4 c#4 | d4/3 |"))},
		{name: "low viol", voice: viol, loud: -28, side: -.4, far: .7, notes: s.play(8,
			"g2/3 | d3 | c3 | a2 | g2 | d3 | a2 | d3 | d3/3 | g2 | bb2 | a2 | d3 | g2 | a2 | d3 |")},
		{name: "music box", voice: warped, loud: -33, side: .5, far: 1.2, notes: all(
			s.play(7, "-/1 a5/.5 f5 d5 a4 |"), s.play(16, "f5/3 | g5 | f5/2 d5/1 | e5/3 | f5/1 a5 f5 | g5/3 | e5/1 c#5 a4 | d5/3 |"))},
		{name: "bass", voice: bass, loud: -29, far: .15, notes: s.play(0,
			"d2/3 | g2 | d2 | a1 | bb1 | g2 | a1 | d2 | g2/3 | d2 | c2 | a1 | g2 | d2 | a1 | d2 | d2/3 | g2 | bb1 | a1 | d2 | g2 | a1 | d2 |")},
		{name: "wind", voice: wind, loud: -41, wide: true, far: .5, notes: windy(s, 4, 300)},
		{name: "fire", voice: crackle, loud: -33, side: .35, far: .15, notes: scattered(r, 420, s.beats, 100, 200)},
		{name: "embers", voice: embers, loud: -37, side: .35, far: .1, notes: droning(s, 6, "a4")},
	}
	return s
}

// escaped is the only time you hear the tune finish. Then you hear what you left behind, and it's
// still asleep.
func escaped() *score {
	s := &score{name: "escaped", speed: 76, bar: 3, beats: 36, once: true, loud: -20, hall: 5}
	tune := "d4/1 f4 a4 | bb4/2 a4/1 | g4/1 bb4 d5 | c#5/3 | d5/1 f5 e5 | d5/2 a4/1 | bb4/1.5 g4/.5 e4/1 | d4/1 f#4 a4 | d5/9 |"
	under := "dm gm gm a bb dm a d"
	s.parts = []part{
		{name: "wail", voice: wail, loud: -19, side: .1, far: .7, notes: s.play(0, tune)},
		{name: "viol", voice: viol, loud: -22, wide: true, far: .7, notes: s.play(4, "d4/1 f4 e4 | d4/2 a3/1 | bb3/1.5 g3/.5 e3/1 | d3/1 f#3 a3 | d4+a4/9 |")},
		{name: "horns", voice: horn, loud: -25, side: -.3, far: .6, notes: s.play(4, "bb2/3 | d3 | a2 | d3 | d2+d3/6 |")},
		{name: "lute", voice: lute, loud: -23, side: .3, far: .5, notes: s.picked(0, "123432", under+" d d")},
		{name: "choir", voice: choir(aah), loud: -23, wide: true, far: 1, notes: all(softer(.5, s.chorded(2, "gm a")), s.chorded(4, "bb dm a d d"))},
		{name: "bell", voice: bell, loud: -25, side: .4, far: .9, notes: all(s.play(0, "d2/3 |"), s.play(4, "d3/3 |"), s.play(8, "d3+d4!/3 | a3 | d4 |"))},
		{name: "glass", voice: glass, loud: -30, side: .6, far: 1, notes: s.play(8, "a5/.5 d6 f#6 a5 d6 f#6 | a6/3 |")},
		{name: "doom", voice: doom, loud: -27, far: .5, notes: all(s.drummed(4, 4, "X---x-"), s.drummed(8, 1, "X-----"))},
		{name: "asleep", voice: asleep, loud: -31, far: 1.4, notes: s.play(9, "-/2 a4/6 -/1 |")},
	}
	return s
}

// died is the tune falling the rest of the way. Your heart's in it, until it isn't.
func died() *score {
	s := &score{name: "died", speed: 54, bar: 3, beats: 21, once: true, loud: -21, hall: 6}
	s.parts = []part{
		{name: "bell", voice: bell, loud: -22, far: 1, notes: s.play(0, "d2!/3 | - | - | eb2 | - | d2 | - |")},
		{name: "wail", voice: wail, loud: -20, side: .15, far: .9, notes: s.play(0, "-/1 a4 ab4 | f4/2 eb4/1 | d4/1.5 c#4/.5 ab3/1 | a3/3 | -/1 f3 eb3 | d3/3 | - |")},
		{name: "chant", voice: chant, loud: -23, wide: true, far: 1, notes: s.play(1, "d2+d3/6 | eb3+ab2/6 | d2+ab2/5 -/1 |")},
		{name: "crawl", voice: crawl, loud: -28, wide: true, far: .9, notes: s.play(2, "d3/6 |")},
		{name: "endless", voice: endless, loud: -27, wide: true, far: .7, notes: s.play(0, "d1/9 | d1/9 |")},
		{name: "heart", voice: doom, loud: -29, far: .4, notes: all(s.drummed(0, 2, "X-o---"), s.drummed(2, 1, "x-o---"), s.drummed(3, 1, "x-o---"), s.drummed(5, 1, "o-----"))},
		{name: "whispers", voice: whispers, loud: -31, side: .8, far: .7, notes: s.play(4, "a4/5 -/1 |")},
		{name: "more whispers", voice: whispers, loud: -32, side: -.8, far: .7, notes: s.play(5, "a4/5 -/1 |")},
		{name: "drone", voice: drone, loud: -30, wide: true, far: .5, notes: s.play(0, "d2/15 |")},
	}
	return s
}

// dreads go over the other tunes, one after another, as the Keeper gets closer. The game says how
// loud each of them is, in assets/look/moves/dread.lua. It can't promise to start two tunes at
// exactly the same moment, so there's no beat in any of these. They're different lengths, so they
// don't come round together.
func dreads() []*score {
	return []*score{breathing(), whispering(), falling(), heartbeat()}
}

// breathing is him, asleep.
func breathing() *score {
	s := &score{name: "dread_asleep", speed: 60, bar: 1, beats: 51, loud: -27, hall: 7}
	s.parts = []part{
		{name: "asleep", voice: asleep, loud: -22, wide: true, far: .8, notes: droning(s, 5, "a4")},
		{name: "chest", voice: drone, loud: -30, wide: true, far: .4, notes: droning(s, 5, "d2")},
	}
	return s
}

// whispering is everybody who already knows you're here. The ones a long way down are singing.
func whispering() *score {
	s := &score{name: "dread_whispers", speed: 60, bar: 1, beats: 61, loud: -28, hall: 6}
	s.parts = []part{
		{name: "left", voice: whispers, loud: -24, side: -.85, far: .5, notes: s.play(0, "-/3 a4/4 -/9 a4/3 -/11 a4/5 -/8 a4/2 -/3 a4/4 -/9 |")},
		{name: "right", voice: whispers, loud: -25, side: .85, far: .5, notes: s.play(0, "-/11 a4/3 -/6 a4/5 -/13 a4/3 -/9 a4/4 -/7 |")},
		{name: "chant", voice: chant, loud: -24, wide: true, far: 1.4, notes: s.play(0, "d3/14 | eb3+ab2/15 | d3/16 | ab2+a2/16 |")},
	}
	return s
}

// falling is him looking for you, and the ground going.
func falling() *score {
	s := &score{name: "dread_falling", speed: 60, bar: 1, beats: 67, loud: -27, hall: 7}
	s.parts = []part{
		{name: "endless", voice: endless, loud: -22, wide: true, far: .7, notes: droning(s, 6, "d1")},
		{name: "scraped", voice: scraped, loud: -28, side: -.6, far: 1.3, notes: s.play(0, "-/6 eb4/10 -/12 a3/9 -/14 ab4/9 -/7 |")},
		{name: "crawl", voice: crawl, loud: -29, wide: true, far: 1.1, notes: s.play(0, "-/18 d3/9 -/22 ab2/11 -/7 |")},
	}
	return s
}

// heartbeat is yours, and there's no beat that you could follow.
func heartbeat() *score {
	s := &score{name: "dread_heart", speed: 60, bar: 1, beats: 57, loud: -32, hall: 3}
	s.parts = []part{
		{name: "heart", voice: pounding, loud: -21, far: .25, notes: unsteady(rand.New(rand.NewPCG(6, 6)), s.beats)},
		{name: "shiver", voice: shiver, loud: -31, side: .4, far: 1.2, notes: s.play(0, "-/4 d5+eb5/13 -/9 ab4+a4/12 -/6 d5+eb5+a5/10 -/3 |")},
		{name: "maw", voice: maw, loud: -29, wide: true, far: 1.2, notes: s.play(0, "-/16 d2/8 -/19 eb2/9 -/5 |")},
	}
	return s
}

// unsteady is a heart that's going too fast, and sometimes trips.
func unsteady(r *rand.Rand, beats float64) []note {
	var notes []note
	for at := .2; at < beats-1; {
		notes = append(notes, note{at: at, long: 1, hz: 100, hard: .7 + .3*r.Float64()})
		at += .8 + .35*r.Float64() + pick(r.IntN(7) == 0, .5, 0)
	}
	return notes
}
