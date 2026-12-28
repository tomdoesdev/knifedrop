package main

import (
	"fmt"
	"math"
	"math/rand/v2"
	"strconv"
	"strings"
)

// score is a piece of music. It goes round and round, unless it's only played once.
type score struct {
	name  string
	speed float64 // beats a minute
	bar   float64 // beats
	beats float64 // in all of it
	once  bool
	loud  float64 // in decibels
	hall  float64 // how many seconds the echoes last
	parts []part
}

// part is one instrument. How loud it is counts from the others, and it's worked out from what it
// really sounds like, so a quiet instrument doesn't need a bigger number.
type part struct {
	name  string
	voice voice
	loud  float64 // in decibels
	side  float64 // -1 is left, and 1 is right
	wide  bool    // there are two of them, one on each side
	far   float64 // how much of the hall you hear
	notes []note
}

type note struct {
	at, long float64 // in beats
	hz, hard float64
}

const usualHard = .72

// play reads notes that are written like this:
//
//	d4/1 f4 a4!/2 | - bb3+d4/.5
//
// Each is a note, and then how many beats it lasts, if that's changed since the last one. - is a
// gap, + joins the notes of a chord, and ! is louder. | has to be at the end of a bar, to catch
// mistakes.
func (s *score) play(from float64, text string) []note {
	var notes []note
	at, long := from*s.bar, 1.0
	for _, word := range strings.Fields(text) {
		if word == "|" {
			s.checkBar(at, text)
			continue
		}
		names, beats, changes := strings.Cut(word, "/")
		if changes {
			long = number(beats)
		}
		notes = append(notes, sounding(names, at, long)...)
		at += long
	}
	s.checkBar(at, text)
	return notes
}

func (s *score) checkBar(at float64, text string) {
	if off := math.Mod(at+.001, s.bar); off > .01 {
		panic(fmt.Sprintf("%s: a bar isn't %v beats, at beat %v of %q", s.name, s.bar, at, text))
	}
}

func number(text string) float64 {
	v, err := strconv.ParseFloat(text, 64)
	if err != nil {
		panic(err) // it's a mistake in the music, which is all in this program
	}
	return v
}

func sounding(names string, at, long float64) []note {
	if names == "-" {
		return nil
	}
	loud := strings.HasSuffix(names, "!")
	var all []note
	for _, name := range strings.Split(strings.TrimSuffix(names, "!"), "+") {
		all = append(all, note{at: at, long: long, hz: pitch(name), hard: pick(loud, .98, usualHard)})
	}
	return all
}

// pitch is how high a note is. a4 is 440.
func pitch(name string) float64 {
	steps := map[byte]int{'c': 0, 'd': 2, 'e': 4, 'f': 5, 'g': 7, 'a': 9, 'b': 11}[name[0]]
	rest := name[1:]
	switch rest[0] {
	case '#':
		steps, rest = steps+1, rest[1:]
	case 'b':
		steps, rest = steps-1, rest[1:]
	}
	return 440 * math.Pow(2, (float64(steps)-9)/12+number(rest)-4)
}

// chords are how each one's spread over the strings, from the lowest. Most of them have nothing to do
// with each other, which is why it never feels as if you're getting anywhere.
var chords = map[string]string{
	"dm": "d3 a3 d4 f4", "ddim": "d3 ab3 d4 f4", "eb": "eb3 bb3 eb4 g4", "ebm": "eb3 bb3 eb4 gb4", "fm": "f2 c3 ab3 c4",
	"gm": "g2 d3 bb3 d4", "abm": "ab2 eb3 ab3 b3", "a": "a2 e3 a3 c#4", "bb": "bb2 f3 bb3 d4", "bbm": "bb2 f3 bb3 db4",
	"bdim": "b2 f3 b3 d4", "c": "c3 g3 c4 e4", "d": "d3 a3 d4 f#4",
}

// picked plays the strings of each chord one at a time. order is which of them, from 1, and
// each chord lasts for a bar.
func (s *score) picked(from float64, order string, names string) []note {
	var notes []note
	step := s.bar / float64(len(order))
	for i, name := range strings.Fields(names) {
		played := strings.Fields(chords[name])
		for j, which := range order {
			if which == '-' {
				continue
			}
			at := (from+float64(i))*s.bar + float64(j)*step
			notes = append(notes, note{at: at, long: step * 2, hz: pitch(played[which-'1']), hard: pick(j == 0, .8, .58)})
		}
	}
	return notes
}

// chorded holds each chord for a bar.
func (s *score) chorded(from float64, names string) []note {
	var notes []note
	for i, name := range strings.Fields(names) {
		for _, each := range strings.Fields(chords[name]) {
			notes = append(notes, note{at: (from + float64(i)) * s.bar, long: s.bar, hz: pitch(each), hard: usualHard})
		}
	}
	return notes
}

// drummed is one bar of drumming, over and over. X is hard, x is softer, and o is hardly there.
func (s *score) drummed(from, times float64, bar string) []note {
	var notes []note
	step := s.bar / float64(len(bar))
	for n := range int(times) {
		for i, c := range bar {
			hard := map[rune]float64{'X': .95, 'x': .62, 'o': .34}[c]
			if hard > 0 {
				notes = append(notes, note{at: (from+float64(n))*s.bar + float64(i)*step, long: step, hz: 100, hard: hard})
			}
		}
	}
	return notes
}

// scattered is things that happen whenever they like.
func scattered(r *rand.Rand, many int, beats, lowest, highest float64) []note {
	var notes []note
	for range many {
		notes = append(notes, note{at: r.Float64() * beats, long: 1, hz: lowest * math.Pow(highest/lowest, r.Float64()), hard: .3 + .7*r.Float64()})
	}
	return notes
}

func words(text string) []string { return strings.Fields(text) }

func semitones(up int) float64 { return math.Pow(2, float64(up)/12) }

func all(parts ...[]note) []note {
	var notes []note
	for _, p := range parts {
		notes = append(notes, p...)
	}
	return notes
}

// softer is the same notes, not played as hard.
func softer(k float64, notes []note) []note {
	for i := range notes {
		notes[i].hard *= k
	}
	return notes
}

// higher is the same notes, some semitones up, for someone else to play along.
func higher(up int, notes []note) []note {
	moved := append([]note{}, notes...)
	for i := range moved {
		moved[i].hz *= semitones(up)
	}
	return moved
}

// Putting it together.

func (s *score) seconds() float64 { return s.beats * 60 / s.speed }

// lingers is how long there is after the last beat, for the echoes to go.
func (s *score) lingers() float64 { return s.hall + 3 }

// take is one instrument playing all of its notes. Nobody's exactly on the beat.
func (s *score) take(p part, r *rand.Rand) wave {
	w := make(wave, samples(s.seconds()+s.lingers()))
	for _, n := range p.notes {
		at := n.at*60/s.speed + r.Float64()*.009
		sound := p.voice(r, n.hz, n.long*60/s.speed, n.hard*(.93+r.Float64()*.14))
		if room := len(w) - samples(at); len(sound) > room {
			sound = sound[:room]
		}
		w = w.plus(at, sound, 1)
	}
	return w
}

// mix is the left and right of the whole thing.
func (s *score) mix() (left, right wave) {
	n := samples(s.seconds() + s.lingers())
	left, right = make(wave, n), make(wave, n)
	sent := make(wave, n)
	for i, p := range s.parts {
		r := rand.New(rand.NewPCG(uint64(i), uint64(len(s.name))))
		if p.wide {
			l, m := p, p
			l.side, m.side, l.loud, m.loud = -.75, .75, p.loud-3, p.loud-3
			s.seat(l, r, left, right, sent)
			s.seat(m, r, left, right, sent)
			continue
		}
		s.seat(p, r, left, right, sent)
	}
	l, r := newRoom(1.5, s.hall, .52).echoes(sent.high(steady(170)), 0)
	return left.plus(0, l, 1), right.plus(0, r, 1)
}

// seat puts one instrument somewhere in the hall.
func (s *score) seat(p part, r *rand.Rand, left, right, sent wave) {
	w := s.take(p, r)
	w.times(fromDecibels(p.loud - w.usual()))
	turn := (p.side + 1) * math.Pi / 4
	left.plus(0, w, math.Cos(turn)*math.Sqrt2)
	right.plus(0, w, math.Sin(turn)*math.Sqrt2)
	sent.plus(0, w, p.far)
}

// extra is how much of the start comes again at the end. Turning music into an MP3 puts a little
// silence at the front, and nobody says how much. With this, the game can start its loop a bit
// later, and everything it needs is still there.
const extra = 1.0

// recorded is the finished piece. What's still ringing at the end is moved to the start, so that
// you can't hear it go round.
func (s *score) recorded() (left, right wave) {
	left, right = s.mix()
	left.high(steady(28))
	right.high(steady(28))
	if !s.once {
		left, right = left.wrapped(samples(s.seconds())), right.wrapped(samples(s.seconds()))
	}
	k := fromDecibels(s.loud - (left.usual()+right.usual())/2)
	return left.times(k).tamed(), right.times(k).tamed()
}

func (w wave) wrapped(n int) wave {
	round := make(wave, n)
	for i, v := range w {
		round[i%n] += v
	}
	return append(round, round[:samples(extra)]...)
}
