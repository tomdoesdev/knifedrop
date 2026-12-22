package headless

import (
	"bytes"
	"encoding/json"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"knifedrop/sim"
)

func TestScenarios(t *testing.T) {
	files, err := filepath.Glob("../scenarios/*.jsonl")
	if err != nil || len(files) == 0 {
		t.Fatalf("no scenarios found: %v", err)
	}
	for _, name := range files {
		t.Run(filepath.Base(name), func(t *testing.T) {
			b, err := os.ReadFile(name)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := Run(name, bytes.NewReader(b)); err != nil {
				t.Error(err)
			}
		})
	}
}

// A runner that lets mistakes through is worse than none, so check it complains.
func TestMistakesAreCaught(t *testing.T) {
	const setup = `{"setup":{"seed":1,"hand":["slash","fumble"],"enemies":[{"id":"skeleton","at":"a1"}]}}` + "\n"
	for _, tc := range []struct{ file, want string }{
		{``, "no setup"},
		{`{"end":true}`, "setup has to come first"},
		{`{"expect":{"health":50}}`, "setup has to come first"},
		{setup + setup, "x:2: there's already a setup"},
		{setup + `{"expect":{"helth":50}}`, `unknown field "helth"`},
		{setup + `{"end":true} {"end":true}`, "one JSON object"},
		{setup + `{"end":true,"play":"slash"}`, "only have one setup or command"},
		{setup + `{"end":true,"at":"a1"}`, "only go with"},
		{setup + `{"play":"slash","at":"d4"}`, "isn't a square"},
		{setup + `{"play":"slahs"}`, `no card called "slahs"`},
		{setup + `{"play":"block"}`, "block isn't in your hand"},
		{setup + `{"play":"fumble"}`, "can't be played"},
		{setup + `{"play":"slash","fails":"tired"}`, "but it worked"},
		{setup + `{"play":"fumble","fails":"tired"}`, `not "tired"`},
		{setup + `{"play":"slash","expect":{"health":49,"block":1}}`, "health: got 50, want 49\nblock: got 0, want 1"},
		{setup + `{"expect":{"hand":[]}}`, "hand: got"},
		{setup + `{"expect":{"enemies":[]}}`, "living enemies: got 1, want 0"},
		{setup + `{"expect":{"enemies":[{"at":"b1"}]}}`, "no enemy at b1"},
		{setup + `{"expect":{"enemies":[{"at":"a1","health":0}]}}`, "health of the enemy at a1: got 18, want 0"},
		{setup + `{"end":true,"discard":["slash"]}`, "only goes with"},
		{setup + `{"clear":"fumble","discard":["slash","slash"]}`, "slash isn't in your hand"},
		{setup + `{"expect":{"winded":true}}`, "winded: got false, want true"},
		{setup + `{"expect":{"exertion":1}}`, "exertion: got 0, want 1"},
		{setup + `{"expect":{"overexertion":1}}`, "overexertion: got 0, want 1"},
		{`{"setup":{"seed":1,"exertion":10,"enemies":[{"id":"skeleton","at":"a1"}]}}`, "exertion has to be from 0 to 9"},
		{setup + `{"take":"oil"}`, "oil isn't in your satchel"},
		{setup + `{"belt":"oil"}`, "oil isn't in your belt"},
		{setup + `{"drop":"oil"}`, "don't have that item"},
		{setup + `{"drop":"spoon"}`, "nothing called"},
		{setup + `{"take":"oil","on":"weapon"}`, "only go with"},
		{setup + `{"expect":{"quick":false}}`, "quick action: got true, want false"},
		{setup + `{"expect":{"attention":1}}`, "attention: got 0, want 1"},
		{`{"setup":{"seed":1,"enemies":[]}}`, "at least one enemy"},
		{`{"setup":{"seed":1,"enemies":[{"id":"skeleton","at":"a1","step":4}]}}`, "steps 1 to 3"},
	} {
		if _, err := Run("x", strings.NewReader(tc.file)); err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s\n got: %v\nwant: %s", tc.file, err, tc.want)
		}
	}
}

// Recordings name cards, not their place in your hand, so replaying one can
// play a different copy of the same card. That mustn't change the fight.
func TestRecordedFightsReplayExactly(t *testing.T) {
	tried := map[sim.CommandKind]int{}
	for seed := range uint64(300) {
		setup, err := Choice{int(seed) % len(sim.Encounters), sim.Weapons[seed%2].ID, sim.Offhands[seed/2%2].ID, seed%3 == 0}.Setup(seed)
		if err != nil {
			t.Fatal(err)
		}
		f, err := Start(setup)
		if err != nil {
			t.Fatal(err)
		}
		var file bytes.Buffer
		save := json.NewEncoder(&file)
		if err := save.Encode(Line{Setup: &setup}); err != nil {
			t.Fatal(err)
		}
		choose := rand.New(rand.NewPCG(seed, 1))
		for f.Outcome == sim.Ongoing {
			legal := f.Legal()
			c := legal[choose.IntN(len(legal))]
			tried[c.Kind]++
			if err := save.Encode(Record(f, c)); err != nil {
				t.Fatal(err)
			}
			if _, err := f.Apply(c); err != nil {
				t.Fatal(err)
			}
		}
		again, err := Run("recording", &file)
		if err != nil {
			t.Fatalf("seed %d: %v", seed, err)
		}
		if again.Outcome != f.Outcome || again.Round != f.Round || again.Health != f.Health || again.Attention != f.Attention {
			t.Fatalf("seed %d: ended %s in round %d with %d health, then %s in round %d with %d",
				seed, f.Outcome, f.Round, f.Health, again.Outcome, again.Round, again.Health)
		}
	}
	for kind := sim.PlayCard; kind <= sim.EndTurn; kind++ {
		if tried[kind] == 0 {
			t.Errorf("command %d never came up, so recording it wasn't tested", kind)
		}
	}
}
