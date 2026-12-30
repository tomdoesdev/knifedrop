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

// Each test owns its fixtures. A batch of runs can share the same immutable definitions.
func testCatalog(t *testing.T) *sim.Catalog {
	t.Helper()
	catalog, err := sim.Compile(os.DirFS("../../assets/content"), os.DirFS("../../scenarios/content"))
	if err != nil {
		t.Fatal(err)
	}
	return catalog
}

// Anything you can do can be typed, and whole runs can be played that way. If this
// fails after adding a command, teach words.go about it before the real game.
func TestEverythingCanBeTyped(t *testing.T) {
	catalog := testCatalog(t)
	tried := map[sim.CommandKind]int{}
	ended := 0
	for seed := range uint64(60) {
		if typeARun(t, catalog, seed, tried) {
			ended++
		}
	}
	typeStackMoves(t, catalog, tried)
	checkTypedKinds(t, tried)
	if ended == 0 {
		t.Error("no run was played to the end")
	}
}

func checkTypedKinds(t *testing.T, tried map[sim.CommandKind]int) {
	for kind := range sim.CommandKinds {
		if tried[kind] == 0 && kind.Real() {
			t.Errorf("command %d never came up, so typing it wasn't tested", kind)
		}
	}

}

// typeARun plays at random, by typing, and says whether the run ended. It counts
// each kind of command it tried.
func typeARun(t *testing.T, catalog *sim.Catalog, seed uint64, tried map[sim.CommandKind]int) bool {
	t.Helper()
	s := aRunToType(t, catalog, seed)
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

// aRunToType is a different sort of run for each seed.
func aRunToType(t *testing.T, catalog *sim.Catalog, seed uint64) *session.Session {
	t.Helper()
	n := int(seed)
	setup, err := headless.Choice{Delve: []string{"debug_dungeon", "debug_rewards"}[n%2], Adventurer: []sim.AdventurerID{"debug_marta", "debug_pip", "debug_roller"}[n/3%3]}.Setup(catalog, seed)
	if err != nil {
		t.Fatal(err)
	}
	if n%5 == 4 { // or there's nothing to move
		setup.Always, setup.Deck = []sim.AuraID{"debug_shifting_ground"}, []sim.CardID{"debug_stand", "debug_stand", "debug_hit", "debug_hit", "debug_block"}
	}
	if setup.Adventurer != "debug_roller" {
		setup.Class = "debug_first"
	}
	setup.Fragments, setup.ImbueSlots = []sim.FragmentID{"debug_cheap", "debug_steadying"}, n%3
	if n%7 == 3 { // or you never have a card in your way
		setup.Auras, setup.Health = headless.Auras{"debug_worn_down": {Stacks: 1}}, 40
	}
	setup.Memories = 20 // so that there's something to spend at each stop
	s, err := session.New(catalog, t.TempDir(), setup)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := s.Close(); err != nil {
			t.Error(err)
		}
	})
	return s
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
// not, it's anything.
func somethingNew(legal []sim.Command, luck *rand.Rand, tried map[sim.CommandKind]int) sim.Command {
	c := legal[luck.IntN(len(legal))]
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
		"activate debug_shield":                                    `{"activate":"debug_shield"}`,
		"activate debug_hook#2 r3":                                 `{"activate":"debug_hook#2","at":"r3"}`,
		"reroll":                                                   `{"reroll":true}`,
		"take debug star on debug_hit#3":                           `{"take":"debug_star","on":"debug_hit#3"}`,
		"take debug copy copy debug_cheap":                         `{"take":"debug_copy","copy":"debug_cheap"}`,
		"merge debug_shield":                                       `{"merge":"debug_shield"}`,
		"take debug shield give debug_hook debug_axe":              `{"take":"debug_shield","give":["debug_hook","debug_axe"]}`,
		"unequip debug_shield#5":                                   `{"unequip":"debug_shield#5"}`,
		"play debug_well_rested choose find debug_hit debug_sweep": `{"play":"debug_well_rested","choose":"find","find":["debug_hit","debug_sweep"]}`,
		"play debug_well_rested choose find debug_star_hit#4 debug_star_hit#5": `{"play":"debug_well_rested","choose":"find","find":["debug_star_hit#4","debug_star_hit#5"]}`,
		`{"leave":true}`:                         `{"leave":true}`,
		"cheat card debug shield 2":              `{"cheat":{"do":"card","id":"debug_shield","to":2}}`,
		"cheat stars debug hit 3":                `{"cheat":{"do":"stars","on":"debug_hit","to":3}}`,
		"cheat imbue debug cheap into debug hit": `{"cheat":{"do":"imbue","id":"debug_cheap","on":"debug_hit"}}`,
		"cheat imbue into debug hit":             `{"cheat":{"do":"imbue","on":"debug_hit"}}`,
		"cheat win":                              `{"cheat":{"do":"win"}}`,

		"equip debug_shield": `{"equip":"debug_shield"}`, "pick none": `{"pick":"none"}`, "cheat meet debug vault": `{"cheat":{"do":"meet","id":"debug_vault"}}`,
		"imbue debug burning into debug_hit#3": `{"imbue":"debug_burning","into":"debug_hit#3"}`, "move debug_stand#12 r3": `{"move":"debug_stand#12","at":"r3"}`,
		"play debug_odd_even r1 with 1 4": `{"play":"debug_odd_even","at":"r1","dice":[1,4]}`, "charge debug_charged with 5 2": `{"charge":"debug_charged","dice":[5,2]}`, "borrow": `{"borrow":true}`, "borrow 2": `{"borrow":true,"to":2}`,
		"play debug_six with 6:debug_wolf:debug_jagged 5#12": `{"play":"debug_six","dice":["6:debug_wolf:debug_jagged","5#12"]}`,
		"play debug_sharpen with 3 on 5:debug_jagged":        `{"play":"debug_sharpen","dice":[3],"die":"5:debug_jagged"}`,
		"ability on 3 side 2":                                `{"ability":true,"die":3,"side":2}`,
		"activate debug_whetstone on 3":                      `{"activate":"debug_whetstone","die":3}`,
		"ability with 3 to 5 side 2":                         `{"ability":true,"dice":[3],"to":5,"side":2}`,
		"ability with 3 5":                                   `{"ability":true,"dice":[3,5]}`, "ability with 3 to 5": `{"ability":true,"dice":[3],"to":5}`,
		"play debug_well_rested with 3 choose heal": `{"play":"debug_well_rested","dice":[3],"choose":"heal"}`,
		"play debug_strike choose absorb":           `{"play":"debug_strike","choose":"absorb"}`, "take debug open": `{"take":"debug_open"}`,
	} {
		checkReading(t, typed, want)
	}
	for _, wrong := range []string{"", "dance", "play", "learn siphon", "play debug_hit z9", `{"leave":`, "play debug_hit r1 r2 on", "move debug_stand", "imbue ember", "select 1", "walk"} {
		if l, err := read(wrong); err == nil {
			t.Errorf("%q was read as %+v", wrong, l)
		}
	}
}

// The screen shows everything you know, and how to do everything you can.
func TestTheScreenShowsYourChoices(t *testing.T) {
	catalog := testCatalog(t)
	for seed := range uint64(12) {
		s, err := session.Start(catalog, t.TempDir(), seed, headless.Choice{Adventurer: "debug_pip"})
		if err != nil {
			t.Fatal(err)
		}
		checkScreens(t, s, seed)
	}
}

func checkScreens(t *testing.T, s *session.Session, seed uint64) {
	t.Helper()
	t.Cleanup(func() {
		if err := s.Close(); err != nil {
			t.Error(err)
		}
	})
	luck := rand.New(rand.NewPCG(seed, 4))
	for n := 0; n < 120 && s.Run.Outcome == sim.Ongoing; n++ {
		checkScreen(t, seed, s)
		wander(t, s, luck)
	}
}

func checkScreen(t *testing.T, seed uint64, s *session.Session) {
	t.Helper()
	var out strings.Builder
	view := look(s, &out)
	view.draw()
	v := view.v
	want := []string{fmt.Sprintf("Health %d of %d", v.Health, v.MaxHealth), fmt.Sprintf("Threat %d", v.Threat)}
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
	return stacksShown(v.Row.Stacks)
}

// wander does anything you could.
func wander(t *testing.T, s *session.Session, luck *rand.Rand) {
	t.Helper()
	legal := s.Run.Legal()
	if _, err := s.Do(legal[luck.IntN(len(legal))]); err != nil {
		t.Fatal(err)
	}
}

// An unknown memory and what the robbers had both wait for you to choose.
func TestChoosingAnUnknownMemory(t *testing.T) {
	setup := `{"run":{"seed":1,"deck":["debug_hit"],"equipped":["debug_sword"],"delve":{"id":"debug_dungeon","stacks":[["debug_memory","debug_robbers[debug_rat]"]]}}}`
	s, err := session.Replay(testCatalog(t), t.TempDir(), "unknown", strings.NewReader(setup))
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := s.Close(); err != nil {
			t.Error(err)
		}
	}()
	shows(t, typed(t, s, "use 1"), "Reward.", "Cards you can take: 1")
	shows(t, typed(t, s, "pick "+string(s.Run.Delve.Found[0].Cards[0])), "is yours for the rest of the run")
	typed(t, s, "use 1")
	typed(t, s, "activate debug_sword")
	shows(t, typed(t, s, "play debug_sword_swing"), "Reward.", "pick none")
}

func shows(t *testing.T, got string, wants ...string) {
	t.Helper()
	for _, want := range wants {
		if !strings.Contains(got, want) {
			t.Errorf("it doesn't say %q\n%s", want, got)
		}
	}
}

// typing is what the terminal says, once you've done each of these.
func typing(t *testing.T, you headless.Bringing, stop sim.DelveCardID, lines ...headless.Line) string {
	t.Helper()
	r, _, err := headless.StartRun(testCatalog(t), headless.RunSetup{Seed: 1, Bringing: you, Delve: headless.DelveSetup{ID: "debug_dungeon", Stacks: [][]string{{string(stop)}}}})
	if err != nil {
		t.Fatal(err)
	}
	for _, l := range append([]headless.Line{{Stack: 1}}, lines...) {
		c, err := l.Command(r)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := r.Apply(c); err != nil {
			t.Fatal(err)
		}
	}
	var out strings.Builder
	screen{&out, player.Look(r), r.Catalog}.draw()
	return out.String()
}

func TestTheScreenSaysWhatSparesAreFor(t *testing.T) {
	you := headless.Bringing{Deck: []sim.CardID{"debug_hit", "debug_shield", "debug_hook", "debug_hook", "debug_hook"}}
	for _, tc := range []struct {
		stop sim.DelveCardID
		says []string
		do   []headless.Line
	}{
		{"debug_market", []string{"merge debug_hook", "Spare copies: 2. The next star needs 2, but doesn't change", "take debug_axe", "or give 2 spares: debug_hook (you have 2)"}, nil},
		{"debug_vault", []string{"pick debug_shield", "Spare copies: 0. The next star needs 2", "You don't have this yet"}, []headless.Line{{Take: "debug_open"}}},
	} {
		got := typing(t, you, tc.stop, tc.do...)
		for _, want := range tc.says {
			if !strings.Contains(got, want) {
				t.Errorf("%s: there's no %q in\n%s", tc.stop, want, got)
			}
		}
	}
}

// The terminal names what's working on each die, says what that does, and shows how to type it.
func TestTheScreenShowsEnchantedDice(t *testing.T) {
	const setup = `{"setup":{"seed":1,"adventurer":"debug_roller","class":"debug_flipper","your_dice":["debug_spirit_die:debug_jagged","plain_die"],"dice":[2,3],"hand":["debug_wolf_card","debug_high_wolf"],"enemies":[{"id":"debug_ogre","at":"r1"}]}}`
	r, err := headless.Run(testCatalog(t), "test", strings.NewReader(setup))
	if err != nil {
		t.Fatal(err)
	}
	var out strings.Builder
	screen{&out, player.Look(r), r.Catalog}.draw()
	got := out.String()
	shows(t, got, "2 Debug Wolf and Debug Jagged", "Debug Jagged: each hit does 2 more damage", "Costs: Debug Wolf 4 or higher", "borrow 1", "Take your Debug Spirit Die (Debug Jagged)")
}

// When something enchants a die you choose, the terminal says how to choose it.
func TestTheScreenSaysHowToChooseADie(t *testing.T) {
	const setup = `{"setup":{"seed":1,"adventurer":"debug_roller","class":"debug_etcher","dice":[2,3],"hand":["debug_sharpen"],"enemies":[{"id":"debug_cracker","at":"r1","step":1}]}}`
	r, err := headless.Run(testCatalog(t), "test", strings.NewReader(setup))
	if err != nil {
		t.Fatal(err)
	}
	var out strings.Builder
	screen{&out, player.Look(r), r.Catalog}.draw()
	shows(t, out.String(), `Add "on 2" to choose which die gets Debug Jagged`, `Add "on 2 side 1" to choose which die gets Debug Wolf, and on which side`, "puts Debug Cracked on your highest die for 2 turns")
}
