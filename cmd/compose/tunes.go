package main

import "math/rand/v2"

// tunes is all of the music. They're all made from one tune: it climbs d, f, a, and then it's a
// long way down.
func tunes() []*score {
	return []*score{title(), stair(), fight(), keeper(), camp(), escaped(), died()}
}

// title is a slow waltz, for someone who's just woken up.
func title() *score {
	s := &score{name: "title", speed: 92, bar: 3, beats: 120, loud: -22, hall: 3.2}
	first := "dm dm bb f gm dm a a"
	again := "dm dm bb c bb gm dm dm"
	high := "f c gm dm bb f gm a"
	climb := s.play(4, "d4/1 f4 a4 | d5/2 c5/1 | bb4/2 a4/.5 g4 | a4/3 | g4/1 bb4 d5 | a4/2 f4/1 | e4/1.5 f4/.5 e4 d4 | c#4/3 |")
	home := s.play(12, "d4/1 f4 a4 | d5/2 c5/1 | bb4/2 a4/1 | c5/2 g4/1 | d5/1 c5 bb4 | a4/1 g4 e4 | f4/1.5 e4/.5 d4/1 | d4/3 |")
	over := s.play(20, "f5/2 e5/1 | e5/1 d5 c5 | d5/2 bb4/1 | a4/3 | bb4/1 d5 f5 | f5/1 c5/2 | bb4/1 a4 g4 | a4/3 |")
	last := s.play(28, "d4/1 f4 a4 | d5/2 c5/1 | bb4/2 a4/1 | c5/2 g4/1 | d5/1 c5 bb4 | a4/1 g4 e4 | f4/1.5 e4/.5 d4/1 | d4/3 |")
	s.parts = []part{
		{name: "lute", voice: lute, loud: -20, side: -.25, far: .3, notes: all(
			s.picked(0, "123432", "dm dm bb a"), s.picked(4, "123432", first), s.picked(12, "123432", again),
			s.picked(20, "132432", high), s.picked(28, "123432", again), s.picked(36, "1234--", "dm dm bb a"))},
		{name: "singing lute", voice: lute, loud: -18, side: .2, far: .4, notes: all(climb, softer(.85, last))},
		{name: "viol", voice: viol, loud: -21, side: .3, far: .6, notes: all(home, over)},
		{name: "low viol", voice: viol, loud: -25, side: -.4, far: .6, notes: s.play(12,
			"d3/3 | d3 | bb2 | c3 | bb2 | g2 | d3 | d3 | f3/3 | c3 | g3 | d3 | bb2 | f3 | g3 | a3 | d3/3 | d3 | bb2 | c3 | bb2 | g2 | d3 | d3 |")},
		{name: "music box", voice: glass, loud: -27, side: .55, far: .9, notes: all(
			s.play(2, "-/1 a5/.5 f5 d5 a4 | a4/3 |"), s.play(11, "-/1.5 a5/.5 e5 c#5 |"), s.play(19, "a5/.5 f5 d5 a4 f4 d4 |"),
			softer(.7, s.play(20, "f6/2 e6/1 | e6/1 d6 c6 | d6/2 bb5/1 | a5/3 |")), s.play(27, "-/1.5 a5/.5 e5 c#5 |"),
			s.play(36, "d6/.5 a5 f5 d5 a4 f4 | d6/.5 a5 f5 d5 a4 f4 | d6/.5 bb5 f5 d5 bb4 f4 | c#6/.5 a5 e5 c#5 a4 e4 |"))},
		{name: "choir", voice: choir(ooh), loud: -28, wide: true, far: .9, notes: all(s.chorded(20, high), softer(.7, s.chorded(28, again)))},
		{name: "drum", voice: skin, loud: -30, side: -.1, far: .7, notes: all(s.drummed(12, 8, "x-----"), s.drummed(20, 16, "x--o-o"))},
		{name: "drone", voice: drone, loud: -33, wide: true, far: .4, notes: droning(s, 10, "d2", "a2")},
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

// stair is creeping through somewhere you shouldn't be. The bass is your feet: a step, a wait, and
// a few more. A pipe has the tune, a long way off. Halfway through, the walls open out into
// somewhere huge, and then it's dark again, and something else is down here.
func stair() *score {
	s := &score{name: "stair", speed: 84, bar: 4, beats: 160, loud: -25, hall: 5}
	r := rand.New(rand.NewPCG(4, 7))
	steps := all(s.creeping(0, "d2 d2 d2 d2 d2 d2 g1 a1 d2 d2 g1 a1 bb1 g1 a1 a1"), s.creeping(24, "d2 d2 d2 ab1 g1 bb1 a1 a1 d2 d2 d2 d2 g1 a1 d2 d2"))
	s.parts = []part{
		{name: "bass", voice: bass, loud: -25, far: .3, notes: steps},
		{name: "fingers", voice: pizz, loud: -24, side: -.25, far: .7, notes: softer(.8, higher(12, steps))},
		{name: "pipe", voice: pipe, loud: -22, side: .25, far: 1.3, notes: all(
			s.play(4, "-/1 d4 f4 a4 | d5/3 c5/1 | bb4/1.5 a4/.5 ab4/1 f4 | a4/4 |"),
			s.play(12, "-/1 f4 a4 d5 | eb5/3 d5/1 | c5/1 bb4 a4 g4 | a4/4 |"),
			softer(.7, s.play(28, "d5/1 c#5 c5 b4 | bb4/3 a4/1 | ab4/2 a4 | e4/4 |")),
			s.play(34, "-/1 d4 f4 a4 | d5/3 c5/1 | bb4/1.5 a4/.5 ab4/1 f4 | d4/4 |"))},
		{name: "dulcimer", voice: dulcimer, loud: -27, side: .45, far: 1, notes: all(
			s.play(8, "-/2 a4/.5 ab4 f4 d4 | -/4 | -/2 a4/.5 bb4 a4 f4 | -/4 |"), s.play(26, "-/2 a4/.5 ab4 f4 d4 | -/4 | -/2 g4/.5 ab4 g4 d4 | -/4 |"),
			s.play(33, "-/2 a4/.5 ab4 f4 d4 |"))},
		{name: "viol", voice: viol, loud: -24, side: .1, far: 1, notes: s.play(16,
			"g4/2 bb4 | eb5/3 d5/1 | a4/4 | f4/1 a4 d5/2 | d5/2 f5 | d5/1 bb4 g4/2 | a4/4 | c#5 |")},
		{name: "choir", voice: choir(ooh), loud: -25, wide: true, far: 1.2, notes: all(s.chorded(16, "eb eb dm dm bb gm a a"), softer(.5, s.chorded(24, "dm")))},
		{name: "low viol", voice: viol, loud: -28, side: -.5, far: .8, notes: s.play(16, "eb3/4 | eb3 | d3 | d3 | bb2 | g2 | a2 | a2 | d3 | eb3 | d3 | ab2 | g2 | bb2 | a2 | a2 |")},
		{name: "glass", voice: glass, loud: -32, side: .6, far: 1.5, notes: all(
			s.play(7, "-/2 a5/.5 ab5 f5 d5 |"), s.play(16, "g5/.5 bb5 eb6 bb5 g5/2 | -/4 | a5/.5 d6 f6 d6 a5/2 | -/4 | bb5/.5 d6 f6 d6 bb5/2 | -/4 | a5/.5 c#6 e6 c#6 a5/2 | -/4 |"),
			s.play(27, "-/2 ab5/.5 d5 ab5 d5 |"), s.play(39, "-/2 a5/.5 ab5 f5 d5 |"))},
		{name: "bell", voice: bell, loud: -31, side: -.35, far: 1.5, notes: all(s.play(16, "d3/4 |"), s.play(24, "d3/4 | - | - | - | d3 |"))},
		{name: "heart", voice: big, loud: -33, far: .7, notes: all(s.drummed(24, 8, "x-o-------------"), s.drummed(8, 8, "o---------------"))},
		{name: "knocks", voice: rim, loud: -36, side: .5, far: 2, notes: all(s.drummed(1, 7, "----------o-----"), s.drummed(8, 8, "------o---o--o--"), s.drummed(33, 7, "----------o-----"))},
		{name: "drone", voice: drone, loud: -32, wide: true, far: .5, notes: droning(s, 10, "d2")},
		{name: "wind", voice: wind, loud: -37, wide: true, far: .3, notes: all(windy(s, 7, 420), windy(s, 5, 760))},
		{name: "drips", voice: drip, loud: -36, side: .4, far: 2.2, notes: scattered(r, 34, s.beats, 700, 1900)},
	}
	return s
}

// creeping is a low string following the chords, one bar for each. It slides down through a note
// that doesn't belong, and then waits before it goes on.
func (s *score) creeping(from float64, roots string) []note {
	down, wait := []int{0, -1, 7, -1, 6, -1, 3, -1}, []int{0, -1, -1, -1, -1, 3, 1, -1}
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

// fight never stops moving. The low strings run, and the drums push them.
func fight() *score {
	s := &score{name: "fight", speed: 126, bar: 4, beats: 160, loud: -22, hall: 1.9}
	falling := "d2 d2 c2 c2 bb1 bb1 a1 a1"
	over := "g1 g1 d2 d2 eb2 eb2 a1 a1"
	run := []int{0, 12, 0, 7, 12, 0, 10, 7}
	theme := "a4/1.5 d5/.5 c5/1 a4 | f4/1 a4/3 | g4/1.5 c5/.5 bb4/1 g4 | e4/1 g4/3 | f4/1.5 bb4/.5 a4/1 f4 | d4/1 f4 g4 a4 | a4/1 bb4 c#5 e5 | d5/.5 c#5 a4/3 |"
	answer := "g4/.5 bb4 d5/3 | d5/.5 c5 bb4/1 a4 g4 | a4/.5 d5 f5/3 | f5/.5 e5 d5/1 c5 a4 | bb4/.5 eb5 g5/3 | g5/.5 f5 eb5/1 d5 bb4 | a4/1 c#5 e5/2 | e5/.5 d5 c#5/1 bb4 a4 |"
	chop1 := "d4+f4/.5 - - d4+f4 - - d4+f4 - | d4+f4 - - d4+f4 - - d4+a4 - | e4+g4 - - e4+g4 - - e4+g4 - | e4+g4 - - e4+g4 - - e4+c5 - | " +
		"d4+f4 - - d4+f4 - - d4+f4 - | d4+f4 - - d4+f4 - - d4+bb4 - | c#4+e4 - - c#4+e4 - - c#4+e4 - | c#4+e4 - - c#4+g4 - - c#4+a4 - |"
	s.parts = []part{
		{name: "low strings", voice: chop, loud: -21, wide: true, far: .25, notes: all(
			s.riff(0, run, falling), s.riff(8, run, falling), s.riff(16, run, falling), s.riff(24, run, over), s.riff(32, []int{0, -1, -1, 0, -1, -1, 0, -1}, falling))},
		{name: "bass", voice: bass, loud: -29, far: .1, notes: all(
			s.riff(8, []int{0, -1, -1, 0, -1, -1, 0, -1}, falling+" "+falling+" "+over))},
		{name: "lute", voice: lute, loud: -20, side: .3, far: .3, notes: all(s.play(8, theme), softer(.8, s.play(16, theme)))},
		{name: "viol", voice: viol, loud: -20, side: .1, far: .5, notes: all(s.play(16, theme), s.play(24, answer))},
		{name: "chops", voice: chop, loud: -25, side: -.45, far: .4, notes: all(s.play(16, chop1), softer(.8, s.play(8, chop1)))},
		{name: "choir", voice: choir(aah), loud: -27, wide: true, far: .8, notes: all(s.chorded(24, "gm gm dm dm eb eb a a"))},
		{name: "glass", voice: glass, loud: -28, side: .6, far: .9, notes: all(
			s.play(33, "a5/.5 f5 d5 a4 -/2 |"), s.play(35, "g5/.5 e5 c5 g4 -/2 |"), s.play(37, "f5/.5 d5 bb4 f4 -/2 |"), s.play(39, "e5/.5 c#5 a4 e4 a4/.5 c#5 e5 a5 |"))},
		{name: "big drum", voice: big, loud: -29, far: .3, notes: all(
			s.drummed(0, 4, "X---------------"), s.drummed(4, 4, "X-----x-----x---"), s.drummed(8, 23, "X--x--x---x-x---"),
			s.drummed(31, 1, "X-X-X-X-XxXxXXXX"), s.drummed(32, 7, "X-------------x-"), s.drummed(39, 1, "X---x---X-x-XxXX"))},
		{name: "skin", voice: skin, loud: -24, side: -.3, far: .35, notes: all(
			s.drummed(4, 4, "--o-x-o---o-x-oo"), s.drummed(8, 24, "o-oox-oo-ooox-ox"), s.drummed(36, 4, "--o-x-o---o-x-oo"))},
		{name: "rim", voice: rim, loud: -31, side: .5, far: .5, notes: all(s.drummed(0, 40, "x--o--x--o--x-o-"))},
		{name: "shaker", voice: shaker, loud: -34, side: .35, far: .2, notes: all(s.drummed(4, 28, "xoxoXoxoxoxoXoxo"))},
	}
	return s
}

// keeper is slower and much heavier, and the second note is too close to the first.
func keeper() *score {
	s := &score{name: "keeper", speed: 132, bar: 4, beats: 160, loud: -21, hall: 2.6}
	stomp := "d2/1.5 d2 eb2/1 | d2/1.5 f2 eb2/1 | d2/1.5 d2 eb2/1 | d2/1.5 a2 ab2/1 |"
	stomps := stomp + " " + stomp
	walk := "d2/1.5 d2 d2/1 | c2/1.5 c2 c2/1 | g1/1.5 g1 g1/1 | d2/1.5 d2 eb2/1 | g1/1.5 g1 g1/1 | eb2/1.5 eb2 eb2/1 | a1/1.5 a1 a1/1 | a1/1.5 bb1 c#2/1 |"
	long := "a4/3 d5/1 | c5/2 a4 | bb4/3 g4/1 | a4/4 | g4/1 bb4 d5/2 | eb5/3 d5/1 | c#5/2 e5 | a4/4 |"
	under := "dm dm gm dm gm eb a a"
	hammer := "d5/.5 a4 d5 eb5 d5 a4 f4 a4 | d5/.5 a4 d5 f5 eb5 d5 bb4 a4 |"
	hammered := hammer + " " + hammer + " " + hammer + " " + hammer
	march, hard := "X--x--X-X--x--x-", "X--x--XoX-xx-xXx"
	s.parts = []part{
		{name: "horns", voice: horn, loud: -22, side: -.2, far: .45, notes: all(s.play(0, stomps), s.play(8, stomps), s.play(16, walk), s.play(32, walk))},
		{name: "low strings", voice: chop, loud: -25, wide: true, far: .3, notes: all(
			s.riff(8, []int{0, 0, 0, 0, 0, 0, 1, 1}, "d2 d2 d2 d2 d2 d2 d2 d2"), s.riff(16, []int{0, 12, 0, 0, 12, 0, 7, 0}, "d2 c2 g1 d2 g1 eb2 a1 a1"),
			s.riff(28, []int{0, 0, 0, 0, 0, 0, 1, 1}, "d2 d2 d2 d2"), s.riff(32, []int{0, 12, 0, 0, 12, 0, 7, 0}, "d2 c2 g1 d2 g1 eb2 a1 a1"))},
		{name: "choir", voice: choir(aah), loud: -21, wide: true, far: .8, notes: all(
			s.chorded(8, "dm dm eb dm gm eb a a"), softer(.8, s.chorded(16, under)), softer(.6, s.chorded(24, "dm eb dm eb gm eb a a")), s.chorded(32, under))},
		{name: "high viols", voice: viol, loud: -19, wide: true, far: .6, notes: all(s.play(16, long), s.play(32, long))},
		{name: "singing", voice: choir(ooh), loud: -23, side: .2, far: 1, notes: s.play(24, "a4/4 | bb4 | a4/2 f4 | g4/4 | bb4/2 d5 | eb5/2 d5 | c#5/4 | e5 |")},
		{name: "dulcimer", voice: dulcimer, loud: -21, side: -.35, far: .5, notes: all(
			s.play(8, hammered), s.play(16, long), s.play(32, long))},
		{name: "shaker", voice: shaker, loud: -31, side: .4, far: .3, notes: all(s.drummed(8, 16, "X-o-x-o-X-o-x-oo"), s.drummed(32, 8, "X-o-x-o-X-o-x-oo"))},
		{name: "bell", voice: bell, loud: -25, side: .35, far: .8, notes: all(
			s.play(0, "d3!/4 |"), s.play(4, "d3!/4 |"), s.play(8, "d3!/4 |"), s.play(16, "d3!/4 |"), s.play(24, "d3!/4 | - | d3 | - | g3 | - | a3 | - |"), s.play(32, "d3!/4 |"), s.play(36, "g3!/4 |"))},
		{name: "big drum", voice: big, loud: -28, wide: true, far: .4, notes: all(
			s.drummed(0, 8, march), s.drummed(8, 15, hard), s.drummed(23, 1, "X-X-X-X-XXXXXXXX"), s.drummed(24, 6, "x-x-------------"),
			s.drummed(30, 2, "X-x-X-x-X-x-XxXx"), s.drummed(32, 7, hard), s.drummed(39, 1, "X-X-X-X-X-------"))},
		{name: "skin", voice: skin, loud: -23, side: .3, far: .4, notes: all(s.drummed(8, 16, "oxo-x-ooxoo-x-ox"), s.drummed(32, 8, "oxo-x-ooxoo-x-ox"))},
		{name: "rim", voice: rim, loud: -28, side: -.5, far: .6, notes: all(s.drummed(4, 36, "x-o-x-o-x-o-x-oo"))},
		{name: "drone", voice: drone, loud: -37, wide: true, far: .4, notes: droning(s, 10, "d2")},
	}
	return s
}

// camp is the same tune with the sun out, or as near as you'll get down here.
func camp() *score {
	s := &score{name: "camp", speed: 80, bar: 3, beats: 72, loud: -24, hall: 1.7}
	r := rand.New(rand.NewPCG(9, 2))
	first, then, rest := "d g d a bm g a d", "g d em a g d a d", "d g d a d g a d"
	s.parts = []part{
		{name: "lute", voice: lute, loud: -21, side: -.2, far: .3, notes: all(s.picked(0, "123432", first), s.picked(8, "132432", then), s.picked(16, "123432", rest))},
		{name: "singing lute", voice: lute, loud: -20, side: .25, far: .4, notes: s.play(0,
			"d4/1 f#4 a4 | d5/2 b4/1 | a4/2 f#4/1 | e4/3 | f#4/1 a4 b4 | b4/1.5 a4/.5 g4/1 | a4/1 g4 e4 | f#4/3 |")},
		{name: "viol", voice: viol, loud: -23, side: .15, far: .6, notes: s.play(8,
			"b4/1 d5 b4 | a4/3 | g4/1 b4 g4 | e4/3 | b4/1 c#5 d5 | a4/2 f#4/1 | e4/1 f#4 g4 | d4/3 |")},
		{name: "low viol", voice: viol, loud: -29, side: -.4, far: .6, notes: s.play(8,
			"g2/3 | d3 | e3 | a2 | g2 | d3 | a2 | d3 | d3/3 | g2 | d3 | a2 | d3 | g2 | a2 | d3 |")},
		{name: "glass", voice: glass, loud: -31, side: .5, far: .9, notes: all(
			s.play(7, "a5/.5 f#5 d5 a4 -/1 |"), s.play(15, "a5/.5 f#5 d5 a4 -/1 |"), s.play(16, "f#5/3 | g5 | f#5/2 d5/1 | e5/3 | f#5/1 a5 f#5 | g5/3 | e5/1 c#5 a4 | d5/3 |"))},
		{name: "bass", voice: bass, loud: -28, far: .15, notes: s.play(0,
			"d2/3 | g2 | d2 | a1 | b1 | g2 | a1 | d2 | g2/3 | d2 | e2 | a1 | g2 | d2 | a1 | d2 | d2/3 | g2 | d2 | a1 | d2 | g2 | a1 | d2 |")},
		{name: "fire", voice: crackle, loud: -34, side: .35, far: .15, notes: scattered(r, 420, s.beats, 100, 200)},
		{name: "embers", voice: embers, loud: -40, side: .35, far: .1, notes: droning(s, 6, "a4")},
	}
	return s
}

// escaped is the only time you hear the tune finish.
func escaped() *score {
	s := &score{name: "escaped", speed: 96, bar: 3, beats: 33, once: true, loud: -19, hall: 3.4}
	tune := "d4/1 f#4 a4 | d5/2 c#5/1 | b4/1 d5 f#5 | a5/3 | g5/1 f#5 e5 | f#5/2 d5/1 | e5/1.5 d5/.5 c#5/1 | d5/9 | - | - |"
	under := "d d g d em bm a d"
	s.parts = []part{
		{name: "viol", voice: viol, loud: -19, wide: true, far: .6, notes: s.play(0, tune)},
		{name: "horns", voice: horn, loud: -24, side: -.3, far: .5, notes: s.play(0, "d3/3 | d3 | g2 | d3 | e3 | b2 | a2 | d3/6 | - |")},
		{name: "lute", voice: lute, loud: -22, side: .3, far: .4, notes: s.picked(0, "123432", under+" d d")},
		{name: "choir", voice: choir(aah), loud: -23, wide: true, far: .9, notes: all(softer(.6, s.chorded(0, "d d g d")), s.chorded(4, "em bm a d d"))},
		{name: "bell", voice: bell, loud: -26, side: .4, far: .8, notes: all(s.play(3, "a4!/3 |"), s.play(7, "d4+d3!/3 | a4 | d5 |"))},
		{name: "glass", voice: glass, loud: -28, side: .6, far: .9, notes: s.play(8, "a5/.5 d6 f#6 a5 d6 f#6 | a6/3 |")},
		{name: "big drum", voice: big, loud: -26, far: .5, notes: all(s.drummed(0, 7, "X---x-"), s.drummed(7, 1, "X-----"))},
	}
	return s
}

// died is the tune falling the rest of the way.
func died() *score {
	s := &score{name: "died", speed: 66, bar: 3, beats: 18, once: true, loud: -21, hall: 4.5}
	s.parts = []part{
		{name: "bell", voice: bell, loud: -22, far: .9, notes: s.play(0, "d3!/3 | - | - | d3 | - | - |")},
		{name: "lute", voice: lute, loud: -20, side: .15, far: .6, notes: s.play(0, "-/1 d5 c5 | a4/2 f4/1 | e4/1.5 d4/.5 c#4/1 | d4/3 | - | - |")},
		{name: "low viol", voice: viol, loud: -25, side: -.3, far: .7, notes: s.play(0, "d3/3 | d3 | a2 | d3/6 | - |")},
		{name: "choir", voice: choir(ooh), loud: -28, wide: true, far: 1, notes: s.chorded(2, "a dm dm")},
		{name: "drone", voice: drone, loud: -30, wide: true, far: .4, notes: s.play(0, "d2/12 | - | - |")},
		{name: "big drum", voice: big, loud: -28, far: .8, notes: s.drummed(3, 1, "X-----")},
	}
	return s
}
