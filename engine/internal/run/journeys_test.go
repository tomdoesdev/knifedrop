package run

import (
	"fmt"
	"math/rand/v2"
	"os"
	"reflect"
	"testing"
)

// Explore several independent paths. Keep the test policy's random choices
// separate from game luck so changing how often we inspect a run is harmless.
func TestSeededJourneys(t *testing.T) {
	everyJourney(t, "../../../testdata/core")
}

// Reloading, replaying and forecasting must hold for the content that ships
// too. This never names a card or a number, so any valid pack should pass.
func TestShippedJourneys(t *testing.T) {
	everyJourney(t, "../../../assets/core")
}

func everyJourney(t *testing.T, pack string) {
	t.Helper()
	p, err := Load(os.DirFS(pack))
	if err != nil {
		t.Fatal(err)
	}
	for chapter := range p.p.Chapters {
		for class := range p.p.Classes {
			sampleJourneys(t, p, chapter, class)
		}
	}
}

func sampleJourneys(t *testing.T, p *Content, chapter, class string) {
	t.Helper()
	for seed := uint64(1); seed <= 8; seed++ {
		t.Run(fmt.Sprintf("%s/%s/%d", chapter, class, seed), func(t *testing.T) {
			r, err := p.New(Start{Class: class, Chapter: chapter, Seed: seed})
			if err != nil {
				t.Fatal(err)
			}
			samplePath(t, r, rand.New(rand.NewPCG(seed, 14)))
		})
	}
}

// Reload immediately before the next choice. A report can be correct while
// the next roll, cue order or recorded cause diverges, so check all three.
func samplePath(t *testing.T, r *Run, policy *rand.Rand) {
	t.Helper()
	for i := 0; i < 90 && !r.Finished(); i++ {
		other := restore(t, r)
		moves := r.Choices()
		c := moves[policy.IntN(len(moves))]
		if r.live.Combat != nil {
			checkForecastCopy(t, r, c)
		}
		a, b := play(t, r, c), play(t, other, c)
		if !reflect.DeepEqual(a, b) || !reflect.DeepEqual(r.last, other.last) {
			t.Fatalf("restart changed %+v", c)
		}
		identical(t, r, other)
	}
	replay(t, r)
}

func checkForecastCopy(t *testing.T, r *Run, c Command) {
	t.Helper()
	before := r.live.clone()
	f, err := r.Forecast(c)
	if err != nil || !reflect.DeepEqual(before, r.live) {
		t.Fatalf("forecast %+v changed state or failed: %v", c, err)
	}
	if f.Uncertain {
		return
	}
	probe := restore(t, r)
	play(t, probe, c)
	if c.Action != "end" && probe.live.Decision == Fight {
		play(t, probe, choice(t, probe, "end"))
	}
	if r.live.Hero.HP-probe.live.Hero.HP != f.Incoming || f.Lethal != (probe.live.Hero.HP == 0) {
		t.Fatalf("wrong forecast %+v for %+v", f, c)
	}
}
