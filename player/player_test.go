package player_test

import (
	"fmt"
	"math/rand/v2"
	"os"
	"slices"
	"strings"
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

// lookAt is what you'd see in a fight set up by hand, after doing some things.
func lookAt(t *testing.T, lines ...string) player.View {
	t.Helper()
	p, err := headless.Play("fight", strings.NewReader(strings.Join(lines, "\n")))
	if err != nil {
		t.Fatal(err)
	}
	return player.Look(p.Run)
}

func TestHowYouAreStanding(t *testing.T) {
	const setup = `{"setup":{"seed":1,"talents":["striker"],"hand":["weave","jab","slip"],"draw":["brace"],"exertion":%d,"enemies":[{"id":"rat","at":"r1","health":40}]}}`
	for _, c := range []struct {
		what  string
		lines []string
		want  sim.Footing
	}{
		{"fresh", []string{fmt.Sprintf(setup, 0)}, sim.Footing{Fleet: true, Damage: 27}},
		{"weaving", []string{fmt.Sprintf(setup, 4), `{"play":"weave"}`}, sim.Footing{Fleet: true, Attacks: 4}},
		{"out of breath", []string{fmt.Sprintf(setup, 9)}, sim.Footing{Fleet: true}},
		{"after overexerting", []string{fmt.Sprintf(setup, 9), `{"play":"jab","at":"r1"}`}, sim.Footing{Flat: true}},
		{"not a Striker", []string{`{"setup":{"seed":1,"hand":["brace"],"enemies":[{"id":"rat","at":"r1"}]}}`}, sim.Footing{}},
	} {
		if got := lookAt(t, c.lines...).Footing; got != c.want {
			t.Errorf("%s: got %+v, want %+v", c.what, got, c.want)
		}
	}
}

// The Slip you're given for overexerting gets your footing back, but only if you kept a card, and
// so got enough breath back to play it. Otherwise it would overexert you again.
func TestSlipSaysItSteadiesYou(t *testing.T) {
	for hand, want := range map[string]bool{`"lunge","brace"`: true, `"lunge"`: false} {
		v := lookAt(t, fmt.Sprintf(`{"setup":{"seed":1,"talents":["striker"],"hand":[%s],"draw":["brace","brace"],"exertion":9,"enemies":[{"id":"rat","at":"r1","health":40}]}}`, hand),
			`{"play":"lunge","at":"r1"}`)
		i := slices.IndexFunc(v.Hand, func(c player.Card) bool { return c.ID == "slip" })
		if slip := v.Hand[i]; slip.Targets[0].Then.Steadies != want || slip.Overexerts == want {
			t.Errorf("holding %s: %+v", hand, slip)
		}
	}
}
