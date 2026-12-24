package main

import (
	"fmt"
	"math/rand/v2"
	"os"
	"slices"
	"strings"
	"testing"

	"knifedrop/headless"
	"knifedrop/player"
	"knifedrop/session"
	"knifedrop/sim"
)

func TestMain(m *testing.M) {
	if err := sim.Load(os.DirFS("../../assets/content")); err != nil {
		panic(err)
	}
	m.Run()
}

// Anything you can do can be typed, and whole runs can be played that way. If this
// fails after adding a command, teach words.go about it before the page.
func TestEverythingCanBeTyped(t *testing.T) {
	tried := map[sim.CommandKind]int{}
	ended := 0
	for seed := range uint64(60) {
		if typeARun(t, seed, tried) {
			ended++
		}
	}
	for kind := range sim.CommandKinds {
		if tried[kind] == 0 {
			t.Errorf("command %d never came up, so typing it wasn't tested", kind)
		}
	}
	if ended == 0 {
		t.Error("no run was played to the end")
	}
}

// typeARun plays at random, by typing, and says whether the run ended. It counts
// each kind of command it tried.
func typeARun(t *testing.T, seed uint64, tried map[sim.CommandKind]int) bool {
	t.Helper()
	n := int(seed)
	setup, err := headless.Choice{Delve: sim.Delves()[n%len(sim.Delves())].ID, Adventurer: sim.Adventurers()[n/3%2].ID}.Setup(seed)
	if err != nil {
		t.Fatal(err)
	}
	s, err := session.New(t.TempDir(), setup)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := s.Close(); err != nil {
			t.Error(err)
		}
	})
	luck := rand.New(rand.NewPCG(seed, 3))
	for range 500 {
		if s.Run.Outcome != sim.Ongoing {
			return true
		}
		weaken(s.Run)
		c := somethingNew(s.Run.Legal(), luck, tried)
		tried[c.Kind]++
		typeIt(t, s, c)
	}
	return false
}

// weaken leaves enemies with so little health that runs go on.
func weaken(r *sim.Run) {
	if r.Between() {
		return
	}
	for i := range r.Fight.Enemies {
		r.Fight.Enemies[i].Health = min(r.Fight.Enemies[i].Health, 3)
	}
}

// somethingNew is a kind of command that hasn't been tried, if there is one. If
// not, it's anything, but more often something that gets you further.
func somethingNew(legal []sim.Command, luck *rand.Rand, tried map[sim.CommandKind]int) sim.Command {
	c := legal[luck.IntN(len(legal))]
	if i := slices.IndexFunc(legal, func(c sim.Command) bool { return c.Kind == sim.WalkOn || c.Kind == sim.TakePath }); i >= 0 && luck.IntN(3) == 0 {
		c = legal[i]
	}
	if i := slices.IndexFunc(legal, func(c sim.Command) bool { return tried[c.Kind] == 0 }); i >= 0 {
		c = legal[i]
	}
	return c
}

// typeIt gives a command by typing it, and checks what's shown.
func typeIt(t *testing.T, s *session.Session, c sim.Command) {
	t.Helper()
	want := headless.Record(s.Run, c)
	typed := write(want)
	if got, err := read(typed); err != nil || !same(got, want) {
		t.Fatalf("%+v is written %q, which reads as %+v, %v", want, typed, got, err)
	}
	var out strings.Builder
	if err := play(s, strings.NewReader(typed+"\n"), &out, true); err != nil {
		t.Fatal(err)
	}
	// It's drawn before and after, or only before if nothing happened.
	if strings.Count(out.String(), "Health ") != 2 || !strings.Contains(out.String(), "> "+typed+"\n") || strings.Contains(out.String(), "%!") {
		t.Fatalf("after %q:\n%s", typed, &out)
	}
}

// checkReading also checks that what you'd be told to type means the same thing.
func checkReading(t *testing.T, typed, want string) {
	t.Helper()
	line, err := headless.Parse([]byte(want))
	if err != nil {
		t.Fatal(err)
	}
	if got, err := read(typed); err != nil || !same(got, line) {
		t.Errorf("%q: got %+v, %v, want %s", typed, got, err, want)
	}
	if again, err := read(write(line)); err != nil || !same(again, line) {
		t.Errorf("%s is written %q", want, write(line))
	}
}

func TestReading(t *testing.T) {
	for typed, want := range map[string]string{
		"back flash powder": `{"back":"flash_powder"}`, "belt oil": `{"belt":"oil"}`,
		"play well_rested choose find punch roundhouse": `{"play":"well_rested","choose":"find","find":["punch","roundhouse"]}`,
		"drop punch brace": `{"drop":["punch","brace"]}`,
		`{"rest":true}`:    `{"rest":true}`,
		"put rope 3":       `{"put":"rope","in":3}`, "put rope#12 3": `{"put":"rope#12","in":3}`, "back rope": `{"back":"rope"}`,
		"give potion": `{"give_up":"potion"}`, "buckle picks": `{"buckle":"picks"}`, "pick none": `{"pick":"none"}`, "walk": `{"walk":true}`, "go 3": `{"go":3}`,
		"remember heavy hands": `{"remember":"heavy_hands"}`, "unlock shaman": `{"open_tree":"shaman"}`, "move totem#12 r3": `{"move":"totem#12","at":"r3"}`,
		"play lightning choose absorb": `{"play":"lightning","choose":"absorb"}`, "open": `{"open":true}`,
	} {
		checkReading(t, typed, want)
	}
	for _, wrong := range []string{"", "dance", "play", "learn siphon", "play punch z9", `{"walk":`, "play punch r1 r2 on", "move totem", "remember", "put rope", "put rope there", "go", "go down", "go 0"} {
		if l, err := read(wrong); err == nil {
			t.Errorf("%q was read as %+v", wrong, l)
		}
	}
}

// The screen shows everything you know, and how to do everything you can.
func TestTheScreenShowsYourChoices(t *testing.T) {
	for seed := range uint64(12) {
		s, err := session.Start(t.TempDir(), seed, headless.Choice{Adventurer: "pip"})
		if err != nil {
			t.Fatal(err)
		}
		luck := rand.New(rand.NewPCG(seed, 4))
		for n := 0; n < 120 && s.Run.Outcome == sim.Ongoing; n++ {
			checkScreen(t, seed, s)
			wander(t, s, luck)
		}
	}
}

func checkScreen(t *testing.T, seed uint64, s *session.Session) {
	t.Helper()
	var out strings.Builder
	v := player.Look(s.Run)
	screen{&out, v}.draw()
	want := []string{fmt.Sprintf("Health %d/%d", v.Health, v.MaxHealth), fmt.Sprintf("Threat %d", v.Threat)}
	for _, text := range slices.Concat(want, choicesShown(v), fightShown(v), rowShown(v)) {
		if !strings.Contains(out.String(), text) {
			t.Fatalf("seed %d: there's no %q in\n%s", seed, text, &out)
		}
	}
}

func choicesShown(v player.View) (want []string) {
	for _, c := range v.Choices {
		want = append(want, write(headless.Record(nil, c.Command)), c.Note)
	}
	return want
}

func fightShown(v player.View) (want []string) {
	for _, e := range v.Enemies {
		want = append(want, e.Name, e.Plan)
	}
	for _, c := range slices.Concat(v.Hand, v.Belt) {
		want = append(want, string(c.ID))
	}
	return want
}

func rowShown(v player.View) (want []string) {
	if !v.Between {
		return nil
	}
	for _, c := range v.Row.Hand {
		want = append(want, describe(c))
	}
	if v.Row.Phase == sim.Routing {
		return want
	}
	for _, p := range v.Row.Places {
		if p.Card != nil {
			want = append(want, describe(*p.Card))
		}
	}
	return want
}

// wander does anything you could, but walks on more often.
func wander(t *testing.T, s *session.Session, luck *rand.Rand) {
	t.Helper()
	legal := s.Run.Legal()
	c := legal[luck.IntN(len(legal))]
	if i := slices.IndexFunc(legal, func(c sim.Command) bool { return c.Kind == sim.WalkOn }); i >= 0 && luck.IntN(4) == 0 {
		c = legal[i]
	}
	if _, err := s.Do(c); err != nil {
		t.Fatal(err)
	}
}

// A gap changes both the second fight and the prize. The terminal should
// update both before the player commits to walking.
func TestTrialPreview(t *testing.T) {
	setup := `{"run":{"seed":1,"deck":["punch"],"delve":{"id":"trial","row":["thin_air","rats","prize","","ogre"]}}}`
	s, err := session.Replay(t.TempDir(), "trial", strings.NewReader(setup))
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := s.Close(); err != nil {
			t.Error(err)
		}
	}()
	for _, tc := range []struct{ command, fight, prize string }{
		{"look", "Fight at 5 (danger 1, fresh)", "Prize at 3, danger 2 → 0 memories"},
		{"put ogre 4", "Fight at 4 (danger 2, arrive tired)", "Prize at 3, danger 4 → 1 memory"},
	} {
		got := typed(t, s, tc.command)
		if !strings.Contains(got, tc.fight) || !strings.Contains(got, tc.prize) {
			t.Errorf("%s: wrong preview\n%s", tc.command, got)
		}
	}
}

// The floors are drawn above each other, and you're told how strong the terrain will be
// by the time you reach each fight.
func TestDescentPreview(t *testing.T) {
	setup := `{"run":{"seed":1,"deck":["punch"],"delve":{"id":"descent","row":["","rats^","","skeletons","thin_air","deep_prize","","","ogre"]}}}`
	s, err := session.Replay(t.TempDir(), "descent", strings.NewReader(setup))
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := s.Close(); err != nil {
			t.Error(err)
		}
	}()
	got := typed(t, s, "look")
	for _, want := range []string{
		"  4 Skeletons              5 Thin air               6 Memory prize\n",
		" Floor 2\n",
		"touches Skeletons at 4, Memory prize at 6, Rats at 2\n",
		"the dungeon's, so you can't leave it out",
		"Fight at 2 (danger 2, fresh)", "Fighting in Thin air, level 1",
		"Fight at 4 (danger 3, fresh)", "Fighting in Thin air, level 2",
		"Prize at 6, danger 1 → 0 memories",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("it doesn't say %q\n%s", want, got)
		}
	}
}
