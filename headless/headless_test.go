package headless

import (
	"bytes"
	"encoding/json"
	"errors"
	"io/fs"
	"math/rand/v2"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"knifedrop/internal/check"
	"knifedrop/sim"
)

// Put case-specific definitions after the common debug fixtures so
// replay tests can share stable opponents without changing the deck pool.
func testCatalog(t testing.TB, extra ...fs.FS) *sim.Catalog {
	t.Helper()
	debug := append([]fs.FS{os.DirFS("../scenarios/content")}, extra...)
	cat, err := sim.Compile(os.DirFS("../assets/content"), debug...)
	if err != nil {
		t.Fatal(err)
	}
	return cat
}

func TestScenarios(t *testing.T) {
	cat := testCatalog(t)
	files, err := filepath.Glob("../scenarios/*.jsonl")
	if err != nil || len(files) == 0 {
		t.Fatalf("no scenarios found: %v", err)
	}
	for _, name := range files {
		t.Run(filepath.Base(name), func(t *testing.T) { runScenario(t, cat, name) })
	}
}

func runScenario(t *testing.T, cat *sim.Catalog, name string) {
	b, err := os.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	r, err := Run(cat, name, bytes.NewReader(b))
	if err != nil {
		t.Fatal(err)
	}
	if line, err := checkScenarioEnd(b); err != nil {
		t.Fatalf("%s:%d: %v", name, line, err)
	}
	if strings.HasPrefix(filepath.Base(name), "whole-run-") && r.Outcome == sim.Ongoing {
		t.Error("whole-run recording ended before a win or loss")
	}
}

// This carries on from the scenario, with whichever card you're offered first.
func TestTakingAnUnknownMemory(t *testing.T) {
	const name = "../scenarios/unknown-memory-choosing.jsonl"
	file, err := os.Open(name)
	check.NoError(t, err)
	defer func() { _ = file.Close() }()
	p, err := Play(testCatalog(t), name, file)
	check.NoError(t, err)
	// The same file doubles as a playable example. If its stopping
	// point moves, report which offer this continuation needs.
	d := p.Run.Delve
	if d == nil || len(d.Found) == 0 || len(d.Found[0].Cards) == 0 {
		t.Fatalf("%s must stop at a card offer", name)
	}
	card := d.Found[0].Cards[0]
	for _, line := range []string{`{"pick":"` + string(card) + `"}`, `{"walk":true}`, `{"walk":true,"expect":{"run":{"delve":{"round":2,"offer":0}}}}`} {
		if err := p.line([]byte(line)); err != nil {
			t.Fatal(err)
		}
	}
	if !slices.ContainsFunc(p.Run.Cards, func(c sim.Card) bool { return c.ID == card }) {
		t.Errorf("you took %s, and you don't have it", card)
	}
}

// A recording can stop anywhere. Checked-in scenarios should prove
// what happened after their last command. Replay has already validated
// all expectations, so inspect only the tail, ignoring notes and blanks.
func checkScenarioEnd(data []byte) (int, error) {
	for n, raw := range slices.Backward(bytes.Split(data, []byte("\n"))) {
		if len(bytes.TrimSpace(raw)) == 0 {
			continue
		}
		line, err := Parse(raw)
		switch {
		case err != nil:
			return n + 1, err
		case line.Expect != nil || line.Fails != "":
			return n + 1, nil
		case line.IsCommand() || line.starts() > 0:
			return n + 1, errors.New("finish the scenario with an expect or fails assertion")
		}
	}
	return 1, errors.New("no setup")
}

// A runner that lets mistakes through is worse than none, so check it complains.
func TestMistakesAreCaught(t *testing.T) {
	cat := testCatalog(t)
	const setup = `{"setup":{"seed":1,"hand":["debug_hit","fumble"],"enemies":[{"id":"debug_skeleton","at":"r1"}]}}` + "\n"
	const run = `{"run":{"seed":1,"delve":{"id":"debug_dungeon","shape":{"columns":1,"rows":1},"row":["quiet_corner"],"hand":["rats"]}}}` + "\n"
	const fighting = `{"run":{"seed":1,"delve":{"id":"debug_dungeon","shape":{"columns":1,"rows":1},"row":["skeletons"]}}}` + "\n" + `{"select":1}` + "\n" + `{"commit":true}` + "\n"
	with := func(fields string) string {
		return `{"run":{"seed":1,` + fields + `,"delve":{"id":"debug_dungeon","shape":{"columns":1,"rows":1},"row":["skeletons"]}}}`
	}
	for _, tc := range []struct{ file, want string }{
		{run + `{"expect":{"run":{"choices":{"Rest":""},"hides":["rats"],"ending":"won"}}}`,
			"ending: got , want won\nchoices: got , want Rest\nyou're shown something about \"rats\""},
		{run + `{"select":1,"expect":{"said":["You wait"]}}`, "what it said: got [], want You wait"},
		{fighting + `{"end":true,"expect":{"quiet":true}}`, "want nothing"},
		{`{"start":{"seed":1,"delve":"moon"}}`, `there's no delve called "moon", only crown, chapel, forge`},
		{`{"start":{"seed":1,"adventurer":"spoon"}}`, `no adventurer called "spoon"`},
		{`{"run":{"seed":1}}`, `there's no delve called ""`},
		{`{"run":{"seed":1,"delve":{"id":"debug_dungeon","shape":{"columns":1,"rows":1},"hand":["rats:9"]}}}`, "levels go from 1 to 3"},
		{`{"run":{"seed":1,"delve":{"id":"debug_dungeon","shape":{"columns":1,"rows":1},"row":["debug_shield"]}}}`, "no card for the board"},
		{`{"swap":"rats"}`, "go together"},
		{`{"run":{"delve":{"id":"debug_dungeon","row":["rats"]}}}`, "retired placement board"},
		{`{"put":"rats","in":1}`, "unknown field"},
		{setup + `{"walk":true}`, "no board here"},
		{setup + `{"expect":{"run":{"delve":{"level":1}}}}`, "no board here"},
		{``, "no setup"},
		{`{"end":true}`, "setup has to come first"},
		{`{"expect":{"health":50}}`, "setup has to come first"},
		{setup + setup, "x:2: there's already a setup"},
		{setup + `{"expect":{"helth":50}}`, `unknown field "helth"`},
		{setup + `{"end":true} {"end":true}`, "one JSON object"},
		{setup + `{"end":true,"play":"debug_hit"}`, "only have one setup or command"},
		{setup + `{"end":true,"at":"r1"}`, "only goes with"},
		{setup + `{"play":"debug_hit","at":"d4"}`, "isn't a rank"},
		{setup + `{"play":"slahs"}`, `no card called "slahs"`},
		{setup + `{"play":"debug_big_block"}`, "debug_big_block isn't in your hand"},
		{setup + `{"play":"fumble"}`, "can't be played"},
		{setup + `{"play":"debug_hit","fails":"tired"}`, "but it worked"},
		{setup + `{"play":"fumble","fails":"tired"}`, `not "tired"`},
		{setup + `{"play":"debug_hit","expect":{"health":49,"block":1}}`, "health: got 50, want 49\nblock: got 2, want 1"},
		{setup + `{"expect":{"hand":[]}}`, "hand: got"},
		{setup + `{"expect":{"enemies":[]}}`, "living enemies: got 1, want 0"},
		{setup + `{"expect":{"enemies":[{"at":"r2"}]}}`, "no enemy at r2"},
		{setup + `{"expect":{"enemies":[{"at":"r1","health":0}]}}`, "health of the enemy at r1: got 18, want 0"},
		{setup + `{"end":true,"discard":["debug_hit"]}`, "only goes with"},
		{setup + `{"clear":"fumble","discard":["debug_hit","debug_hit"]}`, "debug_hit isn't in your hand"},
		{setup + `{"expect":{"winded":true}}`, "winded: got false, want true"},
		{setup + `{"expect":{"exertion":1}}`, "exertion: got 0, want 1"},
		{setup + `{"expect":{"strains":1}}`, "strains: got 0, want 1"},
		{`{"setup":{"seed":1,"exertion":10,"enemies":[{"id":"debug_skeleton","at":"r1"}]}}`, "exertion has to be from 0 to 9"},
		{setup + `{"activate":"debug_shield"}`, "debug_shield isn't in your equipment"},
		{setup + `{"take":"debug_shield"}`, "no board here"},
		{setup + `{"end":true,"on":"weapon"}`, `only go with "take"`},
		{setup + `{"play":"debug_shield","remove":["debug_sword"]}`, `unknown field "remove"`},
		{setup + `{"expect":{"item":false}}`, "whether you can use an item: got true, want false"},
		{setup + `{"expect":{"threat":1}}`, "threat: got 0, want 1"},
		{`{"setup":{"seed":1,"enemies":[]}}`, "at least one enemy"},
		{`{"setup":{"seed":1,"enemies":[{"id":"debug_skeleton","at":"r1","step":4}]}}`, "steps 1 to 3"},
		{run + run, "already a setup"},
		{run + setup, "already a setup"},
		{run + `{"eat":"ration"}`, `unknown field "eat"`},
		{fighting + `{"take":"debug_sleep"}`, "during a fight"},
		{run + `{"walk":true,"reroll":true}`, "only have one"},
		{fighting + `{"expect":{"run":{"fight":2,"between":true}}}`, "fight: got 1, want 2\nbetween fights: got false, want true"},
		{with(`"added":["daze"]`), "lasts from fight to fight"},
		{with(`"auras":{"debug_worn_down":1},"health":41`), "from 1 to 40"},
		{with(`"auras":{"burning":1}`), `burning wouldn't outlast a fight`},
		{with(`"auras":{"debug_worn_down":6}`), "from 1 to 5"},
		{`{"setup":{"seed":1,"enemies":[{"id":"debug_skeleton","at":"r1","health":-5}]}}`, "needs 1 health or more, not -5"},
		{with(`"class":"spoon"`), `no class called "spoon"`},
		{with(`"always":["spoon"]`), `no aura called "spoon"`},
		{`{"load":{"version":99}}`, "this save is version 99"},
		{run + `{"load":{"version":1}}`, "already a setup"},
		{setup + `{"reload":true}`, "can't be saved"},
		{run + `{"reload":true,"walk":true}`, "only have one"},
		{run + `{"expect":{"run":{"auras":{"vulnerability":1}}}}`, "your auras in the run: got map[]"},
		{with(`"adventurer":"bob"`), `no adventurer called "bob"`},
	} {
		if _, err := Run(cat, "x", strings.NewReader(tc.file)); err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s\n got: %v\nwant: %s", tc.file, err, tc.want)
		}
	}
}

// Recordings name cards, not their place in your hand, so replaying one can
// play a different copy of the same card. That mustn't change the run.
func TestRecordedRunsReplayExactly(t *testing.T) {
	cat := testCatalog(t)
	tried := map[sim.CommandKind]int{}
	for _, legacy := range []bool{false, true} {
		for seed := range uint64(240) { // enough to clear a card, which is rare when you play at random
			r, file := recordRun(t, cat, seed, tried, legacy)
			checkReplay(t, seed, r, file)
		}
	}
	for kind := sim.PlayCard; kind < sim.CommandKinds; kind++ {
		if tried[kind] == 0 && kind.Real() {
			t.Errorf("command %d never came up, so recording it wasn't tested", kind)
		}
	}
}

func checkReplay(t *testing.T, seed uint64, r *sim.Run, file *bytes.Buffer) {
	t.Helper()
	again, err := Run(r.Catalog, "recording", file)
	if err != nil {
		t.Fatalf("seed %d: %v", seed, err)
	}
	if got, want := howItWent(again), howItWent(r); !slices.Equal(got, want) {
		t.Fatalf("seed %d: ended with %v, then %v", seed, want, got)
	}
	// An identical fight result could still leave different stock, hidden
	// pile order, or knowledge for the continuation of this recording.
	if !reflect.DeepEqual(again.Delve.Stacks, r.Delve.Stacks) {
		t.Fatalf("seed %d: replay diverged on the exploration table", seed)
	}
}

func howItWent(r *sim.Run) []any {
	return []any{r.Outcome, r.Number, r.Fight.Round, r.Health, r.Threat}
}

// classFor gives anyone who rolls dice each of the abilities that change them.
func classFor(who sim.AdventurerID, n int) sim.ClassID {
	if who == "debug_roller" {
		return []sim.ClassID{"debug_flipper", "debug_matcher", "debug_raiser", "debug_keeper"}[n/12%4]
	}
	return "debug_first"
}

// anyRun is a different run for every seed.
func anyRun(t *testing.T, cat *sim.Catalog, seed uint64, legacy bool) (RunSetup, *sim.Run) {
	t.Helper()
	n := int(seed)
	setup, err := Choice{Delve: cat.Delves()[n%len(cat.Delves())].ID, Adventurer: []sim.AdventurerID{"debug_marta", "debug_pip", "debug_roller"}[n/4%3]}.Setup(cat, seed)
	if err != nil {
		t.Fatal(err)
	}
	if legacy {
		board := sim.TheBoard()
		setup.Delve.Shape = &board
	} else if n%5 == 0 {
		setup.Threat = 98 // random combat can kill us long before the final camp
	}
	if n%5 == 4 {
		setup.Always, setup.Deck = []sim.AuraID{"debug_shifting_ground"}, []sim.CardID{"debug_stand", "debug_stand", "debug_hit", "debug_hit", "debug_block"} // or there's nothing to move
	}
	if n%7 == 3 {
		setup.Delve = DelveSetup{ID: "debug_dungeon", Shape: &sim.Board{Wide: 1, Floors: 1}, Row: []string{"debug_passage"}, Grids: []sim.Grid{{Ends: []sim.DelveCardID{"debug_shrine", "debug_shrine"}}}} // or fragments are rare
	}
	if n%11 == 5 {
		setup.Deck = []sim.CardID{"debug_hit", "debug_hit", "debug_hook", "debug_hook", "debug_hook"} // or spares are rare
	}
	setup.Class, setup.Fragments, setup.ImbueSlots = classFor(setup.Adventurer, n), []sim.FragmentID{"debug_cheap", "debug_steadying"}, n%3
	r, _, err := StartRun(cat, setup)
	if err != nil {
		t.Fatal(err)
	}
	return setup, r
}

// recordRun plays at random, and counts each kind of command it tried.
func recordRun(t *testing.T, cat *sim.Catalog, seed uint64, tried map[sim.CommandKind]int, legacy bool) (*sim.Run, *bytes.Buffer) {
	t.Helper()
	setup, r := anyRun(t, cat, seed, legacy)
	var file bytes.Buffer
	save := json.NewEncoder(&file)
	if err := save.Encode(Line{Run: &setup}); err != nil {
		t.Fatal(err)
	}
	choose := rand.New(rand.NewPCG(seed, 1))
	for turns := 0; r.Outcome == sim.Ongoing && turns < 600; turns++ {
		c := likely(r, choose)
		tried[c.Kind]++
		if err := save.Encode(Record(r, c)); err != nil {
			t.Fatal(err)
		}
		if _, err := r.Apply(c); err != nil {
			t.Fatal(err)
		}
	}
	return r, &file
}

func attackIfYouCan(f *sim.Fight, legal []sim.Command, otherwise sim.Command) sim.Command {
	i := slices.IndexFunc(legal, func(c sim.Command) bool {
		return c.Kind == sim.PlayCard && sim.CardByNumber(f.Hand, c.Num).Kind(f.Catalog).Targeted
	})
	if i < 0 {
		return otherwise
	}
	return legal[i]
}

// likely is anything you could do, but more often something that gets you further.
func likely(r *sim.Run, choose *rand.Rand) sim.Command {
	legal := r.Legal()
	c := legal[choose.IntN(len(legal))]
	if !r.Between() && choose.IntN(2) == 0 {
		c = attackIfYouCan(r.Fight, legal, c) // or nobody would ever win
	}
	if i := slices.IndexFunc(legal, func(c sim.Command) bool { return c.Kind == sim.WalkOn }); i >= 0 && choose.IntN(4) == 0 {
		c = legal[i]
	}
	return c
}

// A stale deal can accept every command and still describe a different run.
func TestRecordingVersionCheckedBeforeDealing(t *testing.T) {
	cat := testCatalog(t)
	for _, version := range []int{0, sim.RulesVersion - 1, sim.RulesVersion + 1} {
		b, err := json.Marshal(Line{Run: &RunSetup{Version: version, Content: cat.Version(), Delve: DelveSetup{ID: "debug_dungeon"}}})
		if err != nil {
			t.Fatal(err)
		}
		if r, err := Run(cat, "old", strings.NewReader(string(b))); r != nil || err == nil || !strings.Contains(err.Error(), "recording version") {
			t.Errorf("version %d started a run or returned the wrong error: %v", version, err)
		}
	}
}

// A legal opening is no guarantee that later rolls or draws are still
// the same. Reject a different program before dealing the first card.
func TestRecordingChecksContentBeforePlay(t *testing.T) {
	cat := testCatalog(t)
	setup, err := (Choice{Adventurer: "debug_pip", Delve: "debug_dungeon"}).Setup(cat, 1)
	check.NoError(t, err)
	for content, want := range map[string]string{"": "no content revision", cat.Version(): "", "older": "have changed since"} {
		setup.Content = content
		b, err := json.Marshal(Line{Run: &setup})
		check.NoError(t, err)
		r, err := Run(cat, "x", strings.NewReader(string(b)))
		if want != "" {
			check.ErrorIf(t, r != nil || err == nil || !strings.Contains(err.Error(), want), "mismatched recording: %v", err)
		} else {
			check.NoError(t, err)
		}
	}
}

// A typed line and its JSON equivalent must be rejected before looking up
// cards or dereferencing a missing rank, even for an in-memory caller.
func TestCommandChecksArguments(t *testing.T) {
	for _, l := range []Line{
		{End: true, Reroll: true}, {Move: "debug_stand"}, {Swap: "rats"},
		{End: true, Choose: sim.Heal}, {Play: "debug_hit", Find: []CardRef{"debug_chain_hit"}},
	} {
		b, err := json.Marshal(l)
		if err != nil {
			t.Fatal(err)
		}
		_, decoded := Parse(b)
		_, direct := l.Command(nil)
		if decoded == nil || direct == nil || decoded.Error() != direct.Error() {
			t.Errorf("%s: JSON got %v, typed got %v", b, decoded, direct)
		}
	}
}

// All distinct upgrades must survive the round trip through the text client.
// Reverse both piles to ensure neither the hand index nor the hidden order
// decides which copies the command names.
func TestFindRecordsPhysicalCopies(t *testing.T) {
	cat := testCatalog(t)
	f, err := StartFight(cat, Setup{Hand: []sim.CardID{"debug_well_rested", "debug_hit"}, Draw: []sim.CardID{"debug_star_hit", "debug_star_hit", "debug_block"}, Enemies: []EnemySetup{{ID: "debug_ogre"}}})
	if err != nil {
		t.Fatal(err)
	}
	r := sim.SingleFight(f)
	f.Draw[1].Upgrades = 2
	var found int
	for _, cmd := range f.Legal() {
		if cmd.Way != sim.Find {
			continue
		}
		found++
		checkFindReplay(t, r, cmd)
	}
	if found != 3 {
		t.Fatalf("got %d distinct Find choices, want three", found)
	}
}

// Replay uses the exact same copies even if both piles have been rearranged.
func checkFindReplay(t *testing.T, r *sim.Run, cmd sim.Command) {
	t.Helper()
	line := Record(r, cmd)
	g := r.Fight.Copy(1)
	slices.Reverse(g.Draw)
	slices.Reverse(g.Hand)
	replay, err := line.Command(sim.SingleFight(g))
	check.NoError(t, err)
	if !reflect.DeepEqual(replay, cmd) {
		t.Fatalf("%+v became %+v", cmd, replay)
	}
	_, err = g.Apply(replay)
	check.NoError(t, err)
	for i, num := range cmd.Find {
		if g.Hand[i+1].Num != num {
			t.Fatalf("found %v instead of copy %d", g.Hand, num)
		}
	}
}
