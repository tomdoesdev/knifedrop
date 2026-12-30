package main

import (
	"bytes"
	"math"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"knifedrop/internal/check"
)

// A clean build and an upgrade must both leave only the approved master.
func TestLanternRebuild(t *testing.T) {
	t.Chdir("../..")
	master, err := os.ReadFile("tools/compose/recordings/lantern.wav")
	check.NoError(t, err)
	to := t.TempDir()
	for _, old := range []string{"", "lantern-2.wav", "lantern-3.wav"} {
		if old != "" {
			check.NoError(t, write(filepath.Join(to, old), []byte("retired")))
		}
		check.NoError(t, run(to, "lantern"))
		got, err := os.ReadFile(filepath.Join(to, "lantern.wav"))
		check.NoError(t, err)
		files, err := filepath.Glob(filepath.Join(to, "lantern*.wav"))
		check.NoError(t, err)
		check.ErrorIf(t, len(files) != 1 || !bytes.Equal(got, master), "expected only Warm Flare, found %v", files)
	}
}

func testRand() *rand.Rand { return rand.New(rand.NewPCG(1, 1)) }

// strength is how much of one exact note there is in a sound.
func strength(w wave, hz float64) float64 {
	var a, b float64
	for i, v := range w {
		turn := 2 * math.Pi * hz * float64(i) / rate
		a, b = a+v*math.Cos(turn), b+v*math.Sin(turn)
	}
	return math.Hypot(a, b)
}

// cents is how far out of tune something is, in hundredths of a semitone.
func cents(w wave, hz float64) float64 {
	most, at := 0.0, 0.0
	for off := -60.0; off <= 60; off++ {
		if s := strength(w, hz*math.Pow(2, off/1200)); s > most {
			most, at = s, off
		}
	}
	return at
}

// A string is a loop of noise, so if its length's a little wrong, it's out of tune with everyone.
func TestEveryoneIsInTune(t *testing.T) {
	voices := map[string]voice{"lute": lute, "dulcimer": dulcimer, "bass": bass, "viol": viol, "horn": horn, "bell": bell, "glass": glass, "pipe": pipe, "organ": organ, "wail": wail}
	for name, v := range voices {
		for _, note := range []string{"d3", "a3", "f4", "d5"} {
			if off := cents(v(testRand(), pitch(note), 1, .7), pitch(note)); math.Abs(off) > 8 {
				t.Errorf("a %s playing %s is %.0f cents out", name, note, off)
			}
		}
	}
}

func TestPitch(t *testing.T) {
	for name, want := range map[string]float64{"a4": 440, "a3": 220, "c4": 261.63, "bb3": 233.08, "c#5": 554.37, "b4": 493.88} {
		if got := pitch(name); math.Abs(got-want) > .01 {
			t.Errorf("%s is %.2f, and not %.2f", name, got, want)
		}
	}
}

// Every bar's checked as it's read, so this finds a mistake in any of the music.
func TestTheMusicFits(t *testing.T) {
	for _, s := range tunes() {
		for _, p := range s.parts {
			s.checkPart(t, p)
		}
	}
}

func (s *score) checkPart(t *testing.T, p part) {
	t.Helper()
	if len(p.notes) == 0 {
		t.Errorf("%s: the %s has nothing to play", s.name, p.name)
	}
	if slices.ContainsFunc(p.notes, func(n note) bool { return n.at < 0 || n.at >= s.beats }) {
		t.Errorf("%s: the %s plays after the end", s.name, p.name)
	}
}

// The game starts its loop anywhere in the first second, so the end has to be the start again.
func TestMusicGoesRound(t *testing.T) {
	s := &score{name: "test", speed: 240, bar: 4, beats: 16, loud: -20, hall: 1}
	s.parts = []part{{name: "lute", voice: lute, loud: -20, far: .5, notes: s.play(0, "d4/1 f4 a4 d5 | d4 f4 a4 d5 | d4 f4 a4 d5 | d4 f4 a4 d5 |")}}
	left, right := s.recorded()
	n := samples(s.seconds())
	if len(left) != n+samples(extra) || len(right) != len(left) {
		t.Fatalf("it's %d samples, and should be %d and a bit", len(left), n)
	}
	if !slices.Equal(left[n:], left[:samples(extra)]) {
		t.Error("what comes after the end isn't the start")
	}
}

func TestEffectsCanBeHeard(t *testing.T) {
	for _, e := range effects() {
		t.Run(e.name, func(t *testing.T) {
			t.Parallel()
			for take := range e.takes {
				left, right := e.finished(take)
				e.check(t, left, right)
			}
		})
	}
}

func (e effect) check(t *testing.T, left, right wave) {
	t.Helper()
	if slices.Equal(left, right) || len(left) != len(right) {
		t.Error("it isn't anywhere: both sides are the same")
	}
	w := middle(left, right)
	if got := w.loudness(.05); math.IsNaN(got) || math.Abs(got-e.loud) > 2.5 {
		t.Errorf("it's %.1f dB, and should be %.1f", got, e.loud)
	}
	if w.seconds() > 5 {
		t.Errorf("it's %.1f seconds long", w.seconds())
	}
	if most := max(slices.Max(left), -slices.Min(left), slices.Max(right), -slices.Min(right)); most >= 1 {
		t.Errorf("it's too loud for the file, at %.2f", most)
	}
	if last := math.Abs(w[len(w)-1]); last > .002 {
		t.Errorf("it stops with a click, at %.4f", last)
	}
}
