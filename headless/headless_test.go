package headless

import (
	"bytes"
	"encoding/json"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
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
	const run = `{"run":{"seed":1,"fights":[[{"id":"skeleton","at":"a1"}]]}}` + "\n"
	const dungeon = `{"run":{"seed":1,"dungeon":{"floors":[{"map":["<a"],"legend":{"a":{"items":["potion"]}}}]}}}` + "\n"
	thing := func(setup string) string {
		return `{"run":{"seed":1,"dungeon":{"floors":[{"map":["<a"],"legend":{"a":` + setup + `}}]}}}`
	}
	for _, tc := range []struct{ file, want string }{
		{dungeon + `{"expect":{"run":{"depth":2,"hunted":true,"ground":["potion"],"packs":["asleep"],"map":["@."]}}}`,
			"depth: got 1, want 2\nhunted: got false, want true\nground: got [], want [potion]\npacks: got [], want [asleep]\nmap: got\n@!\nwant\n@."},
		{dungeon + `{"go":"up"}`, `there's no direction called "up"`},
		{run + `{"expect":{"run":{"depth":1}}}`, "isn't in a dungeon"},
		{run + `{"expect":{"run":{"sees":[]}}}`, "nowhere to explore"},
		{dungeon + `{"expect":{"run":{"at":{"x":1,"y":0},"items":[],"sees":[{"who":["ogre"]}],"choices":{"Wait":""},"hides":["potion"],"ending":"won","weight":9}}}`,
			"weight: got 0, want 9\nending: got , want won\nchoices: got Leave the dungeon, Wait, want Wait\nyou're shown something about \"potion\""},
		{dungeon + `{"expect":{"run":{"at":{"x":1,"y":0},"items":[],"sees":[{"who":["ogre"]}]}}}`, "items you know of: got [potion], want []\npacks you know of: got 0, want 1"},
		{dungeon + `{"wait":true,"expect":{"said":["You wait"]}}`, "what it said: got [], want You wait"},
		{dungeon + `{"go":"e","expect":{"quiet":true}}`, "want nothing"},
		{dungeon + `{"wait":true,"far":true}`, `"far" only goes with`},
		{`{"start":{"seed":1,"dungeon":"attic"}}`, `there's no dungeon called "attic", only cellars`},
		{`{"start":{"seed":1,"dungeon":"cellars","fight":1}}`, "only one"},
		{`{"start":{"seed":1,"dungeon":"cellars","delve":"crown"}}`, "only one"},
		{`{"start":{"seed":1,"delve":"moon"}}`, "no delve called"},
		{`{"run":{"seed":1,"delve":{"id":"crown","hand":["rats:9"]}}}`, "levels go from 1 to 3"},
		{`{"run":{"seed":1,"delve":{"id":"crown","row":["rope"]}}}`, "has to go on top"},
		{`{"put":"rope"}`, "go together"},
		{`{"run":{"seed":1,"idol_after":1,"dungeon":{"floors":[]}}}`, "can't have fights or idol_after"},
		{`{"run":{"seed":1,"dungeon":{"floors":[]}}}`, "there are no floors"},
		{thing(`{"items":["slash"]}`), `"slash" is a card, not an item`},
		{thing(`{"items":["spoon"]}`), `floor 1, "a": there's no card called "spoon"`},
		{thing(`{"enemies":[{"id":"bat","at":"a1"}]}`), `floor 1, "a": there's no enemy called "bat"`},
		{thing(`{"enemies":[]}`), "needs at least one enemy"},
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
		{setup + `{"expect":{"strains":1}}`, "strains: got 0, want 1"},
		{`{"setup":{"seed":1,"exertion":10,"enemies":[{"id":"skeleton","at":"a1"}]}}`, "exertion has to be from 0 to 9"},
		{setup + `{"take":"oil"}`, "you have to rummage before"},
		{setup + `{"belt":"oil"}`, "oil isn't in your belt"},
		{setup + `{"drop":"oil"}`, "don't have that item"},
		{setup + `{"drop":"spoon"}`, "nothing called"},
		{setup + `{"take":"oil","on":"weapon"}`, "only go with"},
		{setup + `{"expect":{"quick":false}}`, "quick action: got true, want false"},
		{setup + `{"expect":{"attention":1}}`, "attention: got 0, want 1"},
		{`{"setup":{"seed":1,"enemies":[]}}`, "at least one enemy"},
		{`{"setup":{"seed":1,"enemies":[{"id":"skeleton","at":"a1","step":4}]}}`, "steps 1 to 3"},
		{run + run, "already a setup"},
		{run + setup, "already a setup"},
		{run + `{"eat":"cake"}`, `nothing called "cake"`},
		{run + `{"next":true}`, "during a fight"},
		{run + `{"next":true,"eat":"ration"}`, "only have one"},
		{run + `{"expect":{"run":{"fight":2,"strains":1,"between":true}}}`, "fight: got 1, want 2\nbetween fights: got false, want true\nstrains: got 0, want 1"},
		{`{"run":{"seed":1,"fights":[]}}`, "at least one fight"},
		{`{"run":{"seed":1,"fights":[[]]}}`, "fight 1: the setup needs at least one enemy"},
		{`{"run":{"seed":1,"added":["daze"],"fights":[[{"id":"skeleton","at":"a1"}]]}}`, "lasts from fight to fight"},
		{`{"run":{"seed":1,"auras":{"exhausted":1},"health":41,"fights":[[{"id":"skeleton","at":"a1"}]]}}`, "from 1 to 40"},
		{`{"run":{"seed":1,"auras":{"burning":1},"fights":[[{"id":"skeleton","at":"a1"}]]}}`, `no aura called "burning" that outlasts a fight`},
		{`{"run":{"seed":1,"auras":{"exhausted":6},"fights":[[{"id":"skeleton","at":"a1"}]]}}`, "from 1 to 5"},
		{`{"setup":{"seed":1,"enemies":[{"id":"skeleton","at":"a1","health":-5}]}}`, "needs 1 health or more, not -5"},
		{`{"run":{"seed":1,"gear":[{"id":"spoon"}],"fights":[[{"id":"skeleton","at":"a1"}]]}}`, `no gear called "spoon"`},
		{`{"run":{"seed":1,"gear":[{"id":"hammer","cards":["spoon"]}],"fights":[[{"id":"skeleton","at":"a1"}]]}}`, `no card called "spoon"`},
		{`{"load":{"version":99}}`, "this save is version 99"},
		{run + `{"load":{"version":1}}`, "already a setup"},
		{setup + `{"reload":true}`, "can't be saved"},
		{run + `{"reload":true,"next":true}`, "only have one"},
		{run + `{"expect":{"run":{"auras":{"hexed":1}}}}`, "your auras in the run: got map[]"},
		{`{"run":{"seed":1,"adventurer":"bob","fights":[[{"id":"skeleton","at":"a1"}]]}}`, `no adventurer called "bob"`},
	} {
		if _, err := Run("x", strings.NewReader(tc.file)); err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s\n got: %v\nwant: %s", tc.file, err, tc.want)
		}
	}
}

// Recordings name cards, not their place in your hand, so replaying one can
// play a different copy of the same card. That mustn't change the run.
func TestRecordedRunsReplayExactly(t *testing.T) {
	tried := map[sim.CommandKind]int{}
	for seed := range uint64(300) {
		n := int(seed)
		setup, err := Choice{Fight: n % (PracticeFight() + 1), Weapon: sim.Weapons()[n%2].ID, Offhand: sim.Offhands()[n/2%2].ID,
			Adventurer: sim.Adventurers()[n/4%2].ID, Idol: n%3 == 0}.Setup(seed)
		if err != nil {
			t.Fatal(err)
		}
		if n%10 == 9 {
			setup, err = Choice{Fight: PracticeFight() + 1, Weapon: "hammer", Offhand: "shield", Adventurer: "marta"}.Setup(seed)
			if err != nil {
				t.Fatal(err)
			}
			if n%20 == 9 { // somewhere small, so there's a chance to do everything
				setup.Dungeon = &DungeonSetup{Floors: []FloorSetup{
					{Map: []string{"######", "#<._>#", "##=###", "##.###", "######"}},
					{Map: []string{"#####", "#<ab#", "#####"}, Legend: map[string]ThingSetup{"a": {Items: []sim.CardID{"potion"}}, "b": {Gear: &GearSetup{ID: "longsword"}}}},
				}}
			}
		}
		if n%5 != 0 { // weak enough that playing at random gets past the first fight
			for _, fight := range setup.Fights {
				for i := range fight {
					fight[i].Health = 2
				}
			}
		}
		if n%10 == 4 {
			setup.Fights, setup.IdolAfter, setup.Dungeon = nil, 0, nil
			setup.Delve = &DelveSetup{ID: sim.Delves()[n/10%len(sim.Delves())].ID}
		}
		r, _, err := StartRun(setup)
		if err != nil {
			t.Fatal(err)
		}
		var file bytes.Buffer
		save := json.NewEncoder(&file)
		if err := save.Encode(Line{Run: &setup}); err != nil {
			t.Fatal(err)
		}
		choose := rand.New(rand.NewPCG(seed, 1))
		for turns := 0; r.Outcome == sim.Ongoing && turns < 600; turns++ {
			legal := r.Legal()
			c := legal[choose.IntN(len(legal))]
			if way, err := r.Explore(); err == nil && r.Between() && choose.IntN(4) > 0 {
				c = sim.Command{Kind: sim.Step, Dir: way}
			}
			if i := slices.IndexFunc(legal, func(c sim.Command) bool { return c.Kind == sim.BashDoor }); i >= 0 {
				c = legal[i]
			}
			if f := r.Fight; r.Delve != nil && !r.Between() && choose.IntN(2) == 0 {
				if i := slices.IndexFunc(legal, func(c sim.Command) bool {
					return c.Kind == sim.PlayCard && f.Hand[c.Index].Kind().Targeted
				}); i >= 0 {
					c = legal[i] // or nobody would ever win
				}
			}
			if i := slices.IndexFunc(legal, func(c sim.Command) bool { return c.Kind == sim.WalkOn || c.Kind == sim.GoDown }); i >= 0 && choose.IntN(4) == 0 {
				c = legal[i]
			}
			tried[c.Kind]++
			if err := save.Encode(Record(r, c)); err != nil {
				t.Fatal(err)
			}
			if _, err := r.Apply(c); err != nil {
				t.Fatal(err)
			}
		}
		again, err := Run("recording", &file)
		if err != nil {
			t.Fatalf("seed %d: %v", seed, err)
		}
		ending := func(r *sim.Run) []any {
			return []any{r.Outcome, r.Number, r.Fight.Round, r.Health, r.Strains(), r.Attention}
		}
		if got, want := ending(again), ending(r); !slices.Equal(got, want) {
			t.Fatalf("seed %d: ended with %v, then %v", seed, want, got)
		}
	}
	for kind := sim.PlayCard; kind < sim.CommandKinds; kind++ {
		if tried[kind] == 0 {
			t.Errorf("command %d never came up, so recording it wasn't tested", kind)
		}
	}
}
