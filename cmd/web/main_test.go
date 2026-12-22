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
	if err := s.start(42, headless.Choice{Fight: 6, Adventurer: "marta", Weapon: "rusty_sword", Offhand: "shield"}); err != nil {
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
	if len(chosen.Enemies) != 3 || chosen.Enemies[0].Name != "Ogre" || chosen.Choice.Weapon != "hammer" {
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
	_, post := open()
	if v := post("/command", `{"end":true}`, 200); v["round"] != 2.0 || v["canContinue"] != false {
		t.Fatalf("unexpected: round %v, can continue %v", v["round"], v["canContinue"])
	}

	// Starting the game again goes back to the start of the fight.
	s, post := open()
	if v := s.view(); v.Round != 1 || v.Seed != 42 || v.FightCount != 5 || v.Choice.Weapon != sim.Weapons()[0].ID {
		t.Fatalf("unexpected: %+v", v)
	}

	// A practice fight offers the way back.
	if v := post("/fight", `{"fight":6,"adventurer":"pip","weapon":"hammer","offhand":"torch"}`, 200); v["canContinue"] != true || v["fightCount"] != 1.0 {
		t.Fatalf("can't get back from a practice fight: %v", v["canContinue"])
	}
	if v := post("/fight", `{"continue":true}`, 200); v["seed"] != 42.0 || v["fightCount"] != 5.0 || v["canContinue"] != false {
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
	for _, eat := range []string{"heal", "fatigue"} {
		s := &server{dir: t.TempDir()}
		if err := s.start(1, headless.Choice{Adventurer: "pip", Weapon: "hammer", Offhand: "shield"}); err != nil {
			t.Fatal(err)
		}
		// Weak enemies and a tired adventurer, so the camp has everything to offer.
		line := `{"run":{"seed":1,"deck":["slash","slash","slash","slash","slash"],"health":30,"fatigue":2,"idol_after":1,"baggage":["ration","ration"],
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
		for _, want := range []headless.Line{{Eat: eat}, {Take: sim.Idol}, {Next: true}} {
			for _, choice := range s.view().Camp {
				if choice.Line.Eat != want.Eat || choice.Line.Take != want.Take || choice.Line.Next != want.Next {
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

func TestOtherSitesCantPlay(t *testing.T) {
	s := &server{dir: t.TempDir()}
	if err := s.start(1, headless.Choice{Fight: 6, Adventurer: "marta", Weapon: "rusty_sword", Offhand: "shield"}); err != nil {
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

// The page only knows what you'd know. A fake wall can't be in what it's sent.
func TestExploringOnThePage(t *testing.T) {
	s := &server{dir: t.TempDir()}
	if err := s.start(1, headless.Choice{Fight: 7, Adventurer: "marta", Weapon: "hammer", Offhand: "shield"}); err != nil {
		t.Fatal(err)
	}
	do := func(line string) view {
		t.Helper()
		w := httptest.NewRecorder()
		s.handler().ServeHTTP(w, httptest.NewRequest("POST", "/command", strings.NewReader(line)))
		if w.Code != http.StatusOK {
			t.Fatalf("%s: %s", line, w.Body)
		}
		if body := strings.ToLower(w.Body.String()); !s.session.Run.Has("true_sight") && (strings.Contains(body, "vault") || strings.Contains(body, "something gold")) {
			t.Errorf("%s: it gives away what's behind the wall: %s", line, body)
		}
		return s.view()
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
	if v.Place == nil || len(v.Place.Rooms) != 2 || v.Place.Name != "Stairs" || v.Ending != "" {
		t.Fatalf("unexpected start: %+v", v)
	}
	find(v, "Leave the dungeon")
	v = do(`{"go":"hall"}`)
	if c := find(v, "Bash down the door to the north"); !strings.Contains(c.Note, "Adds 5 attention") {
		t.Errorf("the door doesn't say what it costs: %q", c.Note)
	}
	do(`{"bash":"storeroom"}`)
	if v = do(`{"go":"storeroom"}`); len(v.Place.Rooms) != 5 {
		t.Errorf("want five rooms on the map: %+v", v.Place.Rooms)
	}
	if v = do(`{"drop":"ration"}`); len(v.Baggage) != 2 || !v.Baggage[0].Drops {
		t.Errorf("want two rations left, which can be dropped: %+v", v.Baggage)
	}
	for i := range s.session.Run.Dungeon.Rooms { // a shortcut to the gem
		room := &s.session.Run.Dungeon.Rooms[i]
		room.Items = append(room.Items, sim.Card{ID: "seers_gem", Num: 999 + i})
	}
	v = do(`{"take":"seers_gem"}`)
	if n := len(v.Place.Rooms); n != 6 || !strings.Contains(v.Place.Rooms[5].Note, "isn't really there") || v.Place.Rooms[5].Line == nil {
		t.Errorf("want to see through the wall: %+v", v.Place.Rooms)
	}
	if v = do(`{"go":"vault"}`); v.Between || v.Enemies[0].Name != "Ogre" {
		t.Errorf("want a fight with the Ogre: %+v", v.Enemies)
	}

	// Once you've left, it shows what you got out with, not the last fight.
	if err := s.start(1, headless.Choice{Fight: 7, Adventurer: "marta", Weapon: "hammer", Offhand: "shield"}); err != nil {
		t.Fatal(err)
	}
	if v = do(`{"leave":true}`); !v.Won || !v.Between || v.Place == nil || len(v.Hand) != 0 || len(v.Satchel) != len(sim.StartingSatchel) || len(v.Camp) != 0 {
		t.Errorf("unexpected ending: %+v", v)
	}
}
