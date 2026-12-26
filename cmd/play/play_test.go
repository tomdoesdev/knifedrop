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
// fails after adding a command, teach words.go about it before the real game.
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
		"back quiet corner": `{"back":"quiet_corner"}`, "activate buckler": `{"activate":"buckler"}`,
		"activate hookblade#2 r3":                       `{"activate":"hookblade#2","at":"r3"}`,
		"equip greatsword remove hookblade buckler":     `{"equip":"greatsword","remove":["hookblade","buckler"]}`,
		"play buckler remove greatsword":                `{"play":"buckler","remove":["greatsword"]}`,
		"unequip buckler#5":                             `{"unequip":"buckler#5"}`,
		"play well_rested choose find punch roundhouse": `{"play":"well_rested","choose":"find","find":["punch","roundhouse"]}`,
		"drop punch brace":                              `{"drop":["punch","brace"]}`,
		`{"rest":true}`:                                 `{"rest":true}`,
		"put rats 3":                                    `{"put":"rats","in":3}`, "put rats#12 3": `{"put":"rats#12","in":3}`, "back rats": `{"back":"rats"}`,
		"equip buckler": `{"equip":"buckler"}`, "pick none": `{"pick":"none"}`, "walk": `{"walk":true}`, "go 3": `{"go":3}`,
		"remember boxer":                   `{"remember":"combination"}`,
		"remember whos next replace jab#3": `{"remember":"whos_next","replace":"jab#3"}`,
		"remember heavy hands":             `{"remember":"heavy_hands"}`, "unlock shaman": `{"open_tree":"shaman"}`, "move totem#12 r3": `{"move":"totem#12","at":"r3"}`,
		"play lightning choose absorb": `{"play":"lightning","choose":"absorb"}`, "open": `{"open":true}`, "reset": `{"reset":true}`,
	} {
		checkReading(t, typed, want)
	}
	for _, wrong := range []string{"", "dance", "play", "learn siphon", "play punch z9", `{"walk":`, "play punch r1 r2 on", "move totem", "remember", "put rats", "put rats there", "go", "go down", "go 0"} {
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
	for _, c := range slices.Concat(v.Hand, v.Equipped) {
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
	if v.Row.Phase == sim.Routing || v.Row.Phase == sim.Choosing {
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

// The floors are drawn above each other. You're told how strong the terrain will be by the
// time you reach each fight, what a gap would do, and what every prize would give you.
func TestBoardPreview(t *testing.T) {
	setup := `{"run":{"seed":1,"deck":["punch"],"delve":{"id":"crown","row":["","rats^","","skeletons","thin_air","unknown_memory","","","ogre"]}}}`
	s, err := session.Replay(t.TempDir(), "board", strings.NewReader(setup))
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := s.Close(); err != nil {
			t.Error(err)
		}
	}()
	shows(t, typed(t, s, "look"),
		"  4 Skeletons              5 Thin air               6 Unknown memory\n",
		" Floor 2\n",
		"touches Skeletons at 4, Unknown memory at 6, Rats at 2\n",
		"the dungeon's, so you can't leave it out, and it stays on floor 1",
		"  1  empty. Rest here, and start with an extra card",
		"Fight at 2 (danger 2, arrive rested)", "Fighting in Thin air, level 1",
		"Fight at 4 (danger 3, arrive rested)", "Fighting in Thin air, level 2",
		"Unknown memory at 6, for 1 danger: choose 1 of 3 cards",
		"Challenge at 5, Thin air: ", "Fights it goes by: 2",
	)
	typed(t, s, "back skeletons")
	shows(t, typed(t, s, "put skeletons 6"), "6 Skeletons", "  unknown_memory ") // they swap
}

// Each floor says what it asks for, whether it has that, and what comes of it.
func TestRoomsOnTheScreen(t *testing.T) {
	setup := `{"run":{"seed":1,"deck":["punch"],"delve":{"id":"crown","path":["crypt"],"asks":["terrain","gap","full"],"row":["","","","","","","","","ogre!"],"hand":["thin_air"]}}}`
	s, err := session.Replay(t.TempDir(), "room", strings.NewReader(setup))
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := s.Close(); err != nil {
			t.Error(err)
		}
	}()
	shows(t, typed(t, s, "look"),
		"Floor 1 asks you to: Have some terrain [not yet]. If not, everyone on floor 3 gets Fierce 2: hits do 2 more damage\n",
		"Floor 2 asks you to: Leave an empty place [done]", "Everyone here gets Fierce 2, because floor 1")
	shows(t, typed(t, s, "put thin_air 1"), "Floor 1 asks you to: Have some terrain [done]")
	shows(t, typed(t, s, "walk"), "Floor 3 doesn't have what it asked for: leave no empty places")
}

// An unknown memory stops you at the end of the round, until you've chosen.
func TestChoosingAnUnknownMemory(t *testing.T) {
	setup := `{"run":{"seed":1,"deck":["punch"],"delve":{"id":"crown","row":["rats","unknown_memory"]}}}`
	s, err := session.Replay(t.TempDir(), "unknown", strings.NewReader(setup))
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := s.Close(); err != nil {
			t.Error(err)
		}
	}()
	typed(t, s, "walk")
	choose := rand.New(rand.NewPCG(1, 1))
	for !s.Run.Between() {
		s.Run.Health, s.Run.Fight.Enemies[0].Health = 50, 1
		wander(t, s, choose)
	}
	typed(t, s, "walk")
	got := typed(t, s, "walk")
	shows(t, got, "pick hookblade")
	shows(t, typed(t, s, "pick none"), "Reward.", "Cards you can take: 1", "  pick none ")
	shows(t, typed(t, s, "pick "+string(s.Run.Delve.Found[0].Cards[0])), "is yours now, for the rest of the run")
}

func shows(t *testing.T, got string, wants ...string) {
	t.Helper()
	for _, want := range wants {
		if !strings.Contains(got, want) {
			t.Errorf("it doesn't say %q\n%s", want, got)
		}
	}
}
