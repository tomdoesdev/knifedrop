package player_test

import (
	"math/rand/v2"
	"os"
	"slices"
	"testing"

	"knifedrop/headless"
	"knifedrop/player"
	"knifedrop/sim"
)

func TestMain(m *testing.M) {
	if err := sim.Load(os.DirFS("../assets/content")); err != nil {
		panic(err)
	}
	m.Run()
}

func start(t *testing.T, setup headless.RunSetup) *sim.Run {
	t.Helper()
	r, _, err := headless.StartRun(setup)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func startUsual(t *testing.T, seed uint64) *sim.Run {
	t.Helper()
	setup, err := headless.Choice{}.Setup(seed)
	if err != nil {
		t.Fatal(err)
	}
	return start(t, setup)
}

// Every choice you're offered works, whatever happens.
func TestChoicesWork(t *testing.T) {
	names := map[string]bool{}
	for seed := range uint64(12) {
		r, luck := startUsual(t, seed), rand.New(rand.NewPCG(seed, 1))
		for n := 0; n < 400 && r.Outcome == sim.Ongoing; n++ {
			checkChoices(t, r, names)
			playOn(t, r, luck)
		}
	}
	for _, want := range []string{"Walk the row", "Walk on", "Camp, 1 round", "Stairs, 1 round", "Open the Vault", "Rest, and eat a Ration"} {
		if !names[want] {
			t.Errorf("%q never came up in %v", want, names)
		}
	}
}

// checkChoices also notes the names of the ones that have come up.
func checkChoices(t *testing.T, r *sim.Run, names map[string]bool) {
	t.Helper()
	for _, c := range player.Look(r).Choices {
		if c.Name == "" || c.Note == "" {
			t.Fatalf("a choice with nothing on it: %+v", c)
		}
		names[c.Name] = true
		if err := r.Check(c.Command); err != nil {
			t.Fatalf("%s: %v", c.Name, err)
		}
	}
}

// playOn does anything you could, against enemies weak enough for runs to go on.
func playOn(t *testing.T, r *sim.Run, luck *rand.Rand) {
	t.Helper()
	for i := range r.Fight.Enemies {
		r.Fight.Enemies[i].Health = min(r.Fight.Enemies[i].Health, 3)
	}
	legal := r.Legal()
	c := legal[luck.IntN(len(legal))]
	if i := slices.IndexFunc(legal, func(c sim.Command) bool { return c.Kind == sim.WalkOn || c.Kind == sim.TakePath }); i >= 0 && luck.IntN(3) == 0 {
		c = legal[i]
	}
	if _, err := r.Apply(c); err != nil {
		t.Fatal(err)
	}
}

// Lockpicks are only for the row, so a fight mustn't offer them.
func TestTheBeltInAFight(t *testing.T) {
	r := start(t, headless.RunSetup{Seed: 1, Delve: headless.DelveSetup{ID: "crown", Row: []string{"skeletons"}, Belt: []string{"picks", "healing_flask"}}})
	if v := player.Look(r); len(v.Belt) != 0 || v.Row.Belt[0].InFight || !v.Row.Belt[1].InFight || v.Row.Belt[1].Uses != 3 {
		t.Errorf("before the fight, the belt is %+v and %+v", v.Belt, v.Row.Belt)
	}
	if _, err := r.Apply(sim.Command{Kind: sim.WalkOn}); err != nil {
		t.Fatal(err)
	}
	if v := player.Look(r); len(v.Belt) != 1 || v.Belt[0].ID != "healing_flask" || v.Belt[0].Uses != 3 {
		t.Errorf("in the fight, the belt is %+v", v.Belt)
	}
}
