package look_test

import (
	"strings"
	"testing"

	"knifedrop/sim"
)

const dread = `dread { settles = 1, sinks = { from = 0, full = 100, by = .5 }, places = { dungeon = 1, fight = .5 },
  layers = { { tune = "low", from = 0, full = 50, loud = 1 }, { tune = "high", from = 50, full = 100, loud = .8 } } }`

func TestDreadRisesWithThreat(t *testing.T) {
	l, err := loadMoves(dread)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		tune                     string
		threat, under, low, high float64
	}{
		{"dungeon", 0, 1, 0, 0},
		{"dungeon", 12.5, .9375, .5, 0},
		{"dungeon", 62.5, .6875, 1, .4},
		{"dungeon", 100, .5, 1, .8},
		{"dungeon", 130, .5, 1, .8},
		{"fight", 100, .5, .5, .4},
		{"keeper", 100, 1, 0, 0},
	} {
		mix := l.Dread().Mix(c.tune, c.threat)
		if mix[c.tune] != c.under || mix["low"] != c.low || mix["high"] != c.high {
			t.Errorf("%s at %v: got %v", c.tune, c.threat, mix)
		}
	}
}

// This is about the real settings: every point of threat has to be worse than the last.
func TestEveryPointOfThreatIsWorse(t *testing.T) {
	d := load(t).Dread()
	for place := range d.Places {
		for threat := range sim.FullThreat {
			checkWorse(t, place, threat, d.Mix(place, float64(threat)), d.Mix(place, float64(threat+1)))
		}
	}
}

func checkWorse(t *testing.T, place string, threat int, before, after map[string]float64) {
	t.Helper()
	if after[place] >= before[place] {
		t.Errorf("%s: the tune doesn't sink after %d", place, threat)
	}
	delete(before, place)
	delete(after, place)
	worse := false
	for tune, loud := range after {
		worse = worse || loud > before[tune]
	}
	for tune, loud := range before {
		worse = worse && after[tune] >= loud
	}
	if !worse {
		t.Errorf("%s: %v after %d, and then %v", place, before, threat, after)
	}
}

func TestMistakesInDreadSayWhere(t *testing.T) {
	for from, to := range map[string]string{
		"settles = 1": "settles = 0",
		"full = 50":   "full = 0",
		"loud = .8":   "loud = 8",
		"fight = .5":  "fight = 2",
		"by = .5":     "bye = .5",
	} {
		if _, err := loadMoves(strings.Replace(dread, from, to, 1)); err == nil || !strings.Contains(err.Error(), "new.lua:1") {
			t.Errorf("%s should be a mistake, and it said %v", to, err)
		}
	}
}
