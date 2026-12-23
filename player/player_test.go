package player_test

import (
	"math/rand/v2"
	"slices"
	"testing"

	"knifedrop/headless"
	"knifedrop/player"
	"knifedrop/sim"
)

func start(t *testing.T, setup headless.RunSetup) *sim.Run {
	t.Helper()
	r, _, err := headless.StartRun(setup)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

// Every choice you're offered works, whatever happens.
func TestChoicesWork(t *testing.T) {
	names := map[string]bool{}
	for seed := range uint64(12) {
		setup, err := headless.Choice{}.Setup(seed)
		if err != nil {
			t.Fatal(err)
		}
		r, luck := start(t, setup), rand.New(rand.NewPCG(seed, 1))
		for range 400 {
			if r.Outcome != sim.Ongoing {
				break
			}
			for _, c := range player.Look(r).Choices {
				if c.Name == "" || c.Note == "" {
					t.Fatalf("a choice with nothing on it: %+v", c)
				}
				names[c.Name] = true
				if err := r.Check(c.Command); err != nil {
					t.Fatalf("%s: %v", c.Name, err)
				}
			}
			for i := range r.Fight.Enemies { // weak, so runs go on
				r.Fight.Enemies[i].Health = min(r.Fight.Enemies[i].Health, 3)
			}
			legal := r.Legal()
			c := legal[luck.IntN(len(legal))]
			if i := slices.IndexFunc(legal, func(c sim.Command) bool { return c.Kind == sim.WalkOn || c.Kind == sim.GoDown }); i >= 0 && luck.IntN(3) == 0 {
				c = legal[i]
			}
			if _, err := r.Apply(c); err != nil {
				t.Fatal(err)
			}
		}
	}
	for _, want := range []string{"Walk the row", "Walk on", "Go down to level 2", "Rest, and eat a Ration"} {
		if !names[want] {
			t.Errorf("%q never came up in %v", want, names)
		}
	}
}

// Between fights, you're shown how weighed down you'd be in the next one.
func TestWhatYouCarry(t *testing.T) {
	r := start(t, headless.RunSetup{Seed: 1, Bringing: headless.Bringing{Baggage: slices.Repeat([]sim.CardID{"ration"}, 24)}, Delve: headless.DelveSetup{ID: "crown"}})
	if v := player.Look(r); !v.Between || v.Blocked == 0 || v.Exertion != v.Blocked {
		t.Errorf("weighing %d, %d of the bar is blocked, and %d is filled", v.Weight, v.Blocked, v.Exertion)
	}
}
