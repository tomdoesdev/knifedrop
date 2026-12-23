package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"knifedrop/headless"
	"knifedrop/sim"
)

func TestPlayingOverHTTP(t *testing.T) {
	s := &server{dir: t.TempDir()}
	if err := s.start(42, headless.Choice{Fight: headless.PracticeFight(), Adventurer: "marta", Weapon: "rusty_sword", Offhand: "shield"}); err != nil {
		t.Fatal(err)
	}
	h := s.handler()
	request := func(method, path, body string, wantStatus int) view {
		t.Helper()
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest(method, path, strings.NewReader(body)))
		if w.Code != wantStatus {
			t.Fatalf("%s %s %s: status %d, %s", method, path, body, w.Code, w.Body)
		}
		var v view
		if err := json.Unmarshal(w.Body.Bytes(), &v); err != nil {
			t.Fatal(err)
		}
		return v
	}

	first := request("GET", "/fight", "", http.StatusOK)
	if len(first.Hand) != 5 || len(first.Enemies) != 1 || first.Seed != 42 {
		t.Fatalf("unexpected fight: %+v", first)
	}
	request("POST", "/command", `{"play":"daze"}`, http.StatusUnprocessableEntity)
	request("POST", "/command", `{}`, http.StatusUnprocessableEntity)
	request("POST", "/command", `nonsense`, http.StatusBadRequest)

	v := first
	for !v.Over {
		v = request("POST", "/command", `{"end":true}`, http.StatusOK)
	}
	request("POST", "/command", `{"end":true}`, http.StatusUnprocessableEntity)

	// What was played in the browser runs headless, and ends the same way.
	file, err := os.Open(v.File)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	f, err := headless.Run(v.File, file)
	if err != nil || f.Outcome != sim.Lost || f.Fight.Round != v.Round || v.Ending == "" || v.Health != 0 {
		t.Errorf("the recording ended differently: %+v, %v", f, err)
	}

	again := request("POST", "/fight", `{"again":true}`, http.StatusOK)
	if again.Seed != 42 || again.Round != 1 || again.File == first.File {
		t.Errorf("want the same fight in a new file, got seed %d, round %d, %s", again.Seed, again.Round, again.File)
	}
	if len(again.Satchel) != 5 || len(again.Belt) != 3 || again.Attention != 3 {
		t.Fatalf("unexpected items: %+v", again)
	}
	request("POST", "/command", `{"belt":"fireball"}`, http.StatusOK) // the only enemy is the obvious target
	took := request("POST", "/command", fmt.Sprintf(`{"take":%q}`, again.Satchel[0].ID), http.StatusOK)
	if len(took.Satchel) != 4 || took.Quick || took.Enemies[0].Health != 13 {
		t.Errorf("want an item taken and the scroll used: %+v", took)
	}
	request("POST", "/command", `{"rummage":true}`, http.StatusUnprocessableEntity)
	request("POST", "/fight", `{"fight":99,"adventurer":"pip","weapon":"hammer","offhand":"torch"}`, http.StatusUnprocessableEntity)
	request("POST", "/fight", `{"fight":1,"adventurer":"pip","weapon":"spoon","offhand":"torch"}`, http.StatusUnprocessableEntity)
	chosen := request("POST", "/fight", `{"fight":5,"adventurer":"pip","weapon":"hammer","offhand":"torch"}`, http.StatusOK)
	if len(chosen.Enemies) != 4 || chosen.Enemies[0].Name != "Ogre" || chosen.Choice.Weapon != "hammer" {
		t.Errorf("want fight 5 with the hammer, got %+v", chosen)
	}
}

func TestGoingBackToYourRun(t *testing.T) {
	dir := t.TempDir()
	open := func() (*server, func(string, string, int) map[string]any) {
		s := &server{dir: dir}
		if err := s.open(42); err != nil {
			t.Fatal(err)
		}
		return s, func(path, body string, status int) map[string]any {
			t.Helper()
			w := httptest.NewRecorder()
			s.handler().ServeHTTP(w, httptest.NewRequest("POST", path, strings.NewReader(body)))
			var answer map[string]any
			if err := json.Unmarshal(w.Body.Bytes(), &answer); err != nil || w.Code != status {
				t.Fatalf("%s %s: status %d, %s", path, body, w.Code, w.Body)
			}
			return answer
		}
	}
	first, post := open()
	if v := first.view(); v.Place == nil || v.Seed != 42 {
		t.Fatalf("want to start in the dungeon: %+v", v)
	}
	if err := first.start(42, headless.Choice{Adventurer: "marta", Weapon: sim.Weapons()[0].ID, Offhand: "shield"}); err != nil {
		t.Fatal(err)
	}
	if v := post("/command", `{"end":true}`, 200); v["round"] != 2.0 || v["canContinue"] != false {
		t.Fatalf("unexpected: round %v, can continue %v", v["round"], v["canContinue"])
	}

	// Starting the game again goes back to the start of the fight.
	s, post := open()
	if v := s.view(); v.Round != 1 || v.Seed != 42 || v.FightCount != len(sim.Encounters()) || v.Choice.Weapon != sim.Weapons()[0].ID {
		t.Fatalf("unexpected: %+v", v)
	}

	// A practice fight offers the way back.
	if v := post("/fight", fmt.Sprintf(`{"fight":%d,"adventurer":"pip","weapon":"hammer","offhand":"torch"}`, headless.PracticeFight()), 200); v["canContinue"] != true || v["fightCount"] != 1.0 {
		t.Fatalf("can't get back from a practice fight: %v", v["canContinue"])
	}
	if v := post("/fight", `{"continue":true}`, 200); v["seed"] != 42.0 || v["fightCount"] != float64(len(sim.Encounters())) || v["canContinue"] != false {
		t.Fatalf("went back to seed %v", v["seed"])
	}

	// So does a crash, which stops everything else.
	s.session.Run.Fight.Satchel[0].ID = "nonsense"
	s.session.Do(sim.Command{Kind: sim.TakeItem})
	if v := post("/command", `{"end":true}`, 500); v["canContinue"] != true || !strings.Contains(v["error"].(string), "broke") {
		t.Fatalf("after a crash, it says %v", v)
	}
	if v := post("/fight", `{"continue":true}`, 200); v["round"] != 1.0 || v["over"] != false {
		t.Fatalf("went back to round %v", v["round"])
	}

	// A save that can't be read is kept, in case a newer game can read it.
	path := filepath.Join(dir, "save.json")
	if err := os.WriteFile(path, []byte("nonsense"), 0o644); err != nil {
		t.Fatal(err)
	}
	if s, _ := open(); s.view().FightCount != 1 {
		t.Error("want a practice fight")
	}
	if b, _ := os.ReadFile(path); string(b) != "nonsense" {
		t.Error("the save was replaced")
	}
}

// Whatever the camp offers has to work, because the page sends it as it is.
func TestCampChoicesWork(t *testing.T) {
	seen := map[string]bool{}
	for _, resting := range []headless.Line{{Rest: true}, {Eat: "ration"}} {
		s := &server{dir: t.TempDir()}
		if err := s.start(1, headless.Choice{Adventurer: "pip", Weapon: "hammer", Offhand: "shield"}); err != nil {
			t.Fatal(err)
		}
		// Weak enemies and a tired adventurer, so the camp has everything to offer.
		line := `{"run":{"seed":1,"deck":["slash","slash","slash","slash","slash"],"health":30,"added":["strain","strain"],"idol_after":1,"baggage":["ration","ration"],
			"fights":[[{"id":"skeleton","at":"a1","health":1}],[{"id":"skeleton","at":"a1","health":1}]]}}`
		var l headless.Line
		if err := json.Unmarshal([]byte(line), &l); err != nil {
			t.Fatal(err)
		}
		session, err := headless.NewSession(s.dir, *l.Run)
		if err != nil {
			t.Fatal(err)
		}
		s.session = session
		if _, err := session.Do(sim.Command{Kind: sim.PlayCard}); err != nil {
			t.Fatal(err)
		}
		first := s.view()
		if !first.Between || first.Over != true || first.Ending != "" || len(first.Hand) != 0 || len(first.Camp) != 4 {
			t.Fatalf("unexpected camp: %+v", first)
		}
		// Between fights, it shows what you'd start the next one with.
		packed := session.Run.Baggage
		session.Run.Baggage = slices.Repeat(packed, 12)
		if v := s.view(); v.Blocked == 0 || v.Exertion != v.Blocked || v.Winded || v.Block != 0 {
			t.Errorf("weighing %d, %d of the bar is blocked, and %d is filled", v.Weight, v.Blocked, v.Exertion)
		}
		session.Run.Baggage = packed
		for _, want := range []headless.Line{resting, {Take: sim.Idol}, {Next: true}} {
			for _, choice := range s.view().Camp {
				if choice.Line.Rest != want.Rest || choice.Line.Eat != want.Eat || choice.Line.Take != want.Take || choice.Line.Next != want.Next {
					continue
				}
				c, err := choice.Line.Command(session.Run)
				if err == nil {
					_, err = session.Do(c)
				}
				if err != nil || choice.Name == "" || choice.Note == "" {
					t.Errorf("%+v: %v", choice, err)
				}
				seen[choice.Name] = true
			}
		}
		if v := s.view(); v.Between || v.Fight != 2 || v.Blocked != 0 {
			t.Errorf("want the second fight: %+v", v)
		}
	}
	if len(seen) != 4 {
		t.Errorf("tried %v", seen)
	}
}

// The page shows found gear before you take it, next to what you'd leave.
func TestLookingAtFoundGear(t *testing.T) {
	s := &server{dir: t.TempDir()}
	line := `{"seed":1,"adventurer":"marta","gear":[{"id":"rusty_sword"}],"dungeon":{"floors":[{"map":["<g.."],"legend":{"g":{"gear":{"id":"longsword"}}}}]}}`
	var run headless.RunSetup
	if err := json.Unmarshal([]byte(line), &run); err != nil {
		t.Fatal(err)
	}
	session, err := headless.NewSession(s.dir, run)
	if err != nil {
		t.Fatal(err)
	}
	s.session = session
	if v := s.view(); len(v.Found) != 0 || len(v.Place.Items) != 1 || v.Place.Items[0].Text != "Guarded slash, Slash, Cleave, Thrust" {
		t.Errorf("before getting there: %+v, %+v", v.Found, v.Place.Items)
	}
	for _, c := range []sim.Command{{Kind: sim.Step, Dir: "e"}, {Kind: sim.Wear, Gear: "longsword"}} {
		if _, err := session.Do(c); err != nil {
			t.Fatal(err)
		}
	}
	if v := s.view(); len(v.Found) != 1 || v.Found[0].Name != "Rusty sword" || v.Found[0].Instead.Name != "Longsword" || len(v.Found[0].Cards) != 4 {
		t.Errorf("after swapping: %+v", v.Found)
	}
}

func TestOtherSitesCantPlay(t *testing.T) {
	s := &server{dir: t.TempDir()}
	if err := s.start(1, headless.Choice{Fight: headless.PracticeFight(), Adventurer: "marta", Weapon: "rusty_sword", Offhand: "shield"}); err != nil {
		t.Fatal(err)
	}
	r := httptest.NewRequest("POST", "/fight", nil)
	r.Header.Set("Sec-Fetch-Site", "cross-site")
	w := httptest.NewRecorder()
	s.handler().ServeHTTP(w, r)
	if w.Code != http.StatusForbidden {
		t.Errorf("status %d", w.Code)
	}
}

// The page promises what a card will do to each enemy, so that has to come true.
func TestThePageKeepsItsPromises(t *testing.T) {
	kept := 0
	for seed := range uint64(60) {
		s := &server{dir: t.TempDir()}
		if err := s.start(seed, headless.Choice{Fight: 5, Adventurer: "marta", Weapon: "rusty_sword", Offhand: []string{"shield", "torch"}[seed%2]}); err != nil {
			t.Fatal(err)
		}
		h := s.handler()
		for v := s.view(); !v.Over; {
			line := `{"end":true}`
			var aim targetView
			var card sim.CardID
			for _, c := range v.Hand {
				if len(c.Targets) > 0 && !c.Item {
					card, aim = c.ID, c.Targets[len(c.Targets)-1]
					line = fmt.Sprintf(`{"play":%q,"at":%q}`, card, aim.At)
					break
				}
			}
			w := httptest.NewRecorder()
			h.ServeHTTP(w, httptest.NewRequest("POST", "/command", strings.NewReader(line)))
			var next view
			if err := json.Unmarshal(w.Body.Bytes(), &next); err != nil || w.Code != http.StatusOK {
				t.Fatalf("%s: %d, %v", line, w.Code, err)
			}
			if card != "" && next.Round == v.Round {
				kept++
				before, after := 0, 0
				for _, e := range v.Enemies {
					if e.At == aim.At {
						before = e.Health
					}
				}
				alive := false
				for _, e := range next.Enemies {
					if e.At == aim.At {
						after, alive = e.Health, true
					}
				}
				if before-after != aim.Loses || alive == aim.Dies {
					t.Fatalf("seed %d: %s promised %d (dies: %v), but it went from %d to %d", seed, card, aim.Loses, aim.Dies, before, after)
				}
			}
			v = next
		}
	}
	if kept < 200 {
		t.Errorf("only checked %d promises", kept)
	}
}

// The page only knows what you'd know, so nothing hidden can be in what it's sent.
func TestExploringOnThePage(t *testing.T) {
	setup := `{"run":{"seed":1,"deck":["slash"],"attention":20,"baggage":["ration"],"dungeon":{"floors":[
		{"name":"Attic","map":["############","#i%<g.=.B.A#","####>#######","############"],"legend":{"g":{"items":["seers_gem"]},"i":{"items":["idol"]},
			"A":{"enemies":[{"id":"ogre","at":"a1"}]},"B":{"enemies":[{"id":"archer","at":"a3","health":1}],"asleep":true}}},
		{"name":"Secret vault","map":["#<#"]}]}}}`
	var line headless.Line
	if err := json.Unmarshal([]byte(setup), &line); err != nil {
		t.Fatal(err)
	}
	s := &server{dir: t.TempDir()}
	session, err := headless.NewSession(s.dir, *line.Run)
	if err := s.use(session, err); err != nil {
		t.Fatal(err)
	}
	do := func(line string) view {
		t.Helper()
		w := httptest.NewRecorder()
		s.handler().ServeHTTP(w, httptest.NewRequest("POST", "/command", strings.NewReader(line)))
		if w.Code != http.StatusOK {
			t.Fatalf("%s: %s", line, w.Body)
		}
		var v view
		if err := json.Unmarshal(w.Body.Bytes(), &v); err != nil {
			t.Fatal(err)
		}
		return v
	}
	hides := func(when string, secrets ...string) {
		t.Helper()
		v := s.view()
		v.options, v.Choice, v.Log = options{}, headless.Choice{}, nil
		b, _ := json.Marshal(v)
		for _, secret := range secrets {
			if strings.Contains(strings.ToLower(string(b)), secret) {
				t.Errorf("%s, it gives away %q: %s", when, secret, b)
			}
		}
	}
	find := func(v view, name string) campChoice {
		t.Helper()
		i := slices.IndexFunc(v.Camp, func(c campChoice) bool { return c.Name == name })
		if i < 0 {
			t.Fatalf("there's no %q in %+v", name, v.Camp)
		}
		return v.Camp[i]
	}
	v := s.view()
	if v.Place.Name != "Attic" || v.Place.Depth != 1 || v.Place.Floors != 2 || v.Ending != "" || v.Place.Map[1] != "  #<..=     " {
		t.Fatalf("unexpected start: %+v", v.Place)
	}
	hides("at the start", "golden", "ogre", "archer", "vault", "isn't", "%", "behind a")
	if c := find(v, "Leave the dungeon"); c.Key != "<" {
		t.Errorf("leaving is too easy: %+v", c)
	}
	v = do(`{"go":"e"}`)
	if v.News != 1 || !strings.Contains(v.Log[len(v.Log)-1], "Here") {
		t.Errorf("want to be told what's here: %d, %v", v.News, v.Log)
	}
	take := find(v, "Take the Seer's gem")
	if take.Key != "g" {
		t.Errorf("unexpected: %+v", take)
	}
	if v = do(`{"take":"seers_gem"}`); v.Place.Map[1] != "#.%<..=     " || v.Place.Items[0].ID != string(sim.Idol) || v.Place.Tiles["%"] == "" {
		t.Errorf("want to see through the wall: %+v", v.Place)
	}
	if v = do(`{"drop":"seers_gem"}`); v.Place.Map[1] != "#.#<..=     " || !v.Baggage[0].Drops {
		t.Errorf("want the wall back: %+v", v.Place)
	}
	hides("without the gem", "%", "ogre", "vault")
	do(`{"go":"e"}`)
	v = do(`{"bash":"e"}`)
	if v.News < 2 || v.Attention != 25 || v.Between && len(v.Place.Packs) == 0 {
		t.Errorf("want everyone to come: %+v", v.Place)
	}
	for v.Between {
		v = do(`{"wait":true}`)
	}
	if v.Enemies[0].ID != "archer" && v.Enemies[0].ID != "ogre" {
		t.Errorf("want a fight, got %+v", v.Enemies)
	}

	// Once you've left, it shows what you got out with, not the last fight.
	session, err = headless.NewSession(s.dir, *line.Run)
	if err := s.use(session, err); err != nil {
		t.Fatal(err)
	}
	if v = do(`{"stairs":true}`); !v.Won || !v.Between || v.Place == nil || len(v.Hand) != 0 || len(v.Camp) != 0 {
		t.Errorf("unexpected ending: %+v", v)
	}
}

func TestRememberingWhoWasAsleep(t *testing.T) {
	setup := headless.RunSetup{Seed: 1, Bringing: headless.Bringing{Deck: []sim.CardID{"slash"}}, Dungeon: &headless.DungeonSetup{Floors: []headless.FloorSetup{{
		Map: []string{"#<+.A#"}, Legend: map[string]headless.ThingSetup{"A": {Enemies: []headless.EnemySetup{{ID: "archer"}}, Asleep: true}},
	}}}}
	session, err := headless.NewSession(t.TempDir(), setup)
	s := &server{}
	if err := s.use(session, err); err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct {
		way    sim.Direction
		packs  int
		memory bool
	}{{"e", 1, false}, {"w", 1, true}} {
		if n := len(s.view().Place.Packs); test.way == "e" && n != 0 {
			t.Errorf("it shows %d packs behind the door", n)
		}
		if _, err := session.Do(sim.Command{Kind: sim.Step, Dir: test.way}); err != nil {
			t.Fatal(err)
		}
		if p := s.view().Place.Packs; len(p) != test.packs || p[0].Memory != test.memory || p[0].Who[0].Name != "Archer" || p[0].Mood != sim.Asleep {
			t.Errorf("after going %s: %+v", test.way, p)
		}
	}
}

// Every choice the page is offered in a dungeon works, whatever happens.
func TestDungeonChoicesWork(t *testing.T) {
	names := map[string]bool{}
	for seed := range uint64(12) {
		s := &server{dir: t.TempDir()}
		if err := s.start(seed, headless.Choice{Fight: headless.PracticeFight() + 1, Adventurer: "marta", Weapon: "hammer", Offhand: "shield"}); err != nil {
			t.Fatal(err)
		}
		run := s.session.Run
		for range 250 {
			if !run.Between() {
				break
			}
			for _, c := range s.view().Camp {
				if c.Name == "" || c.Note == "" {
					t.Fatalf("a choice with nothing on it: %+v", c)
				}
				names[c.Name] = true
				if command, err := c.Line.Command(run); err != nil || run.Check(command) != nil {
					t.Fatalf("%s: %v, %v", c.Name, err, run.Check(command))
				}
			}
			way, err := run.Explore()
			for y, row := range run.Dungeon.Floor().Known {
				if x := strings.IndexByte(row, sim.StairsDown); x >= 0 && run.Dungeon.At != (sim.Point{X: x, Y: y}) {
					way, err = run.Toward(sim.Point{X: x, Y: y})
				}
			}
			if err != nil {
				break
			}
			if _, err := s.session.Do(sim.Command{Kind: sim.Step, Dir: way}); err != nil {
				t.Fatal(err)
			}
		}
	}
	for _, want := range []string{leaving, "Wait", "Go down the stairs"} {
		if !names[want] {
			t.Errorf("%q never came up in %v", want, names)
		}
	}
}

func TestHits(t *testing.T) {
	s := &server{dir: t.TempDir()}
	if err := s.start(42, headless.Choice{Fight: headless.PracticeFight(), Adventurer: "marta", Weapon: "rusty_sword", Offhand: "shield"}); err != nil {
		t.Fatal(err)
	}
	w := httptest.NewRecorder()
	s.handler().ServeHTTP(w, httptest.NewRequest("POST", "/command", strings.NewReader(`{"belt":"fireball"}`)))
	v := s.view()
	if want := []hitView{{At: v.Enemies[0].At.String(), Text: "-5"}}; !slices.Equal(v.Hits, want) {
		t.Errorf("got %+v, want %+v", v.Hits, want)
	}
	health := v.Health
	s.handler().ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("POST", "/command", strings.NewReader(`{"end":true}`)))
	v = s.view()
	i := slices.IndexFunc(v.Hits, func(h hitView) bool { return h.At == "you" })
	if i < 0 || v.Hits[i].Text != fmt.Sprintf("-%d", health-v.Health) {
		t.Errorf("you lost %d health, but it shows %+v", health-v.Health, v.Hits)
	}
}

// Everything in the game has a picture, or is meant to share one.
func TestEverythingHasAPicture(t *testing.T) {
	b, err := files.ReadFile("page/sprites.js")
	if err != nil {
		t.Fatal(err)
	}
	var ids []string
	for _, a := range sim.Adventurers() {
		ids = append(ids, string(a.ID))
	}
	for _, e := range sim.Encounters() {
		for _, enemy := range e.Enemies {
			ids = append(ids, string(enemy.ID))
		}
	}
	for _, plan := range sim.Dungeons() {
		for _, f := range plan.Floors {
			for _, id := range slices.Concat(f.Items, f.Always, f.Locked, f.Hidden) {
				ids = append(ids, string(id))
			}
			ids = append(ids, f.Gear...)
			for _, id := range slices.Concat(append(f.Enemies, f.Guards)...) {
				ids = append(ids, string(id))
			}
		}
	}
	for _, id := range ids {
		if !strings.Contains(string(b), " "+id+": ") {
			t.Errorf("%s has no picture", id)
		}
	}
}
