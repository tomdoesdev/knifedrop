package main

import (
	"encoding/json"
	"fmt"
	"maps"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"knifedrop/headless"
	"knifedrop/player"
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
	if len(again.Pack) != 8 || len(again.Belt) != 3 || again.Attention != 3 {
		t.Fatalf("unexpected items: %+v", again)
	}
	used := request("POST", "/command", `{"belt":"fireball"}`, http.StatusOK) // the only enemy is the obvious target
	if used.Quick || used.Enemies[0].Health != 13 {
		t.Errorf("want the scroll used: %+v", used)
	}
	request("POST", "/command", `{"rummage":true}`, http.StatusUnprocessableEntity)
	request("POST", "/command", `{"end":true}`, http.StatusOK)
	found := request("POST", "/command", `{"rummage":true}`, http.StatusOK)
	if len(found.Rummaged) != 3 || len(found.Pack) != 5 {
		t.Fatalf("want three items to choose from: %+v", found)
	}
	took := request("POST", "/command", fmt.Sprintf(`{"take":%q}`, found.Rummaged[0].ID), http.StatusOK)
	if len(took.Rummaged) != 0 || len(took.Pack) != 7 || len(took.Aside) != 1 || took.Aside[0] != found.Rummaged[0] {
		t.Errorf("want it ready for next turn: %+v", took)
	}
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
	s.session.Do(sim.Command{Kind: sim.Rummage})
	s.session.Run.Fight.Bag[0].ID = "nonsense" // looking this up panics, after it's left your pack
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
			var aim player.Target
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
	for _, plan := range sim.Delves() {
		cards := []sim.DelveCardID{plan.Keeper}
		for _, level := range plan.Levels {
			cards = append(cards, slices.Concat(level.Deck, level.Fixtures, plan.Nasty)...)
		}
		for _, card := range cards {
			for _, id := range slices.Concat(card.Kind().Enemies...) {
				ids = append(ids, string(id))
			}
		}
		for _, id := range plan.Finds {
			ids = append(ids, string(id))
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

// So does everything that could be in the row, which is painted instead.
func TestEveryRoomIsPainted(t *testing.T) {
	b, err := files.ReadFile("page/room.js")
	if err != nil {
		t.Fatal(err)
	}
	painted := func(id string) {
		if !regexp.MustCompile(`(?m)^  ` + id + `(\(|:)`).Match(b) {
			t.Errorf("%s has no room", id)
		}
	}
	for _, k := range sim.DelveCards() {
		if len(k.Enemies) == 0 && k.Kind != sim.Tool {
			painted(string(k.ID))
		}
	}
	for _, g := range sim.Grounds() {
		painted(string(g.ID))
	}
	for _, d := range sim.Delves() {
		painted(d.ID)
	}
}

// Exploring from the same place with the same seed takes the same path, whether you
// click on the page a step at a time or do it all at once somewhere else.
func TestThePageGoesTheSameWay(t *testing.T) {
	for seed := range uint64(8) {
		t.Run(fmt.Sprint(seed), func(t *testing.T) {
			t.Parallel()
			choice := headless.Choice{Fight: headless.PracticeFight() + 1, Adventurer: "marta", Weapon: "hammer", Offhand: "shield"}
			s := &server{dir: t.TempDir()}
			if err := s.start(seed, choice); err != nil {
				t.Fatal(err)
			}
			elsewhere, err := headless.Start(t.TempDir(), seed, choice)
			if err != nil {
				t.Fatal(err)
			}
			for range 12 {
				line := headless.Line{Explore: true, Far: true}
				if !elsewhere.Run.Between() {
					line = headless.Line{End: true}
				} else if _, err := elsewhere.Run.Explore(); err != nil {
					line = headless.Line{Wait: true}
				}
				if elsewhere.Run.Outcome != sim.Ongoing {
					break
				}
				if _, err := elsewhere.Play(line); err != nil {
					t.Fatal(err)
				}
				body, _ := json.Marshal(line)
				for more := true; more; {
					w := httptest.NewRecorder()
					s.handler().ServeHTTP(w, httptest.NewRequest("POST", "/command", strings.NewReader(string(body))))
					var v view
					if err := json.Unmarshal(w.Body.Bytes(), &v); err != nil {
						t.Fatal(err)
					}
					more = w.Code == http.StatusOK && v.GoesOn
				}
			}
			page, err := os.ReadFile(s.session.File)
			if err != nil {
				t.Fatal(err)
			}
			other, _ := os.ReadFile(elsewhere.File)
			if string(page) != string(other) {
				t.Errorf("they went different ways:\n%s\n%s", page[len(page)-300:], other[len(other)-300:])
			}
			if strings.Count(string(page), `"go"`) == 0 {
				t.Error("nobody went anywhere")
			}
		})
	}
}

// Each key does one thing, and none of the keys you'd hold down ends the run.
func TestKeysOnThePage(t *testing.T) {
	for setup, want := range map[string]map[string]string{
		`{"seed":1,"deck":["slash"],"baggage":["ration","waterskin"],"dungeon":{"floors":[{"map":["#<#"]}]}}`: {"Leave the dungeon": "<", "Wait": ".", "Rest, and eat a Ration": "f"},
		`{"seed":1,"deck":["slash"],"dungeon":{"floors":[{"map":["#<>#"]},{"map":["#<#"]}]}}`:                 {"Leave the dungeon": "<", "Wait": "."},
	} {
		var run headless.RunSetup
		if err := json.Unmarshal([]byte(setup), &run); err != nil {
			t.Fatal(err)
		}
		s := &server{dir: t.TempDir()}
		if err := s.use(headless.NewSession(s.dir, run)); err != nil {
			t.Fatal(err)
		}
		got := map[string]string{}
		for _, c := range s.view().Camp {
			got[c.Name] = c.Key
			if command, err := c.Line.Command(s.session.Run); err != nil || s.session.Run.Check(command) != nil {
				t.Errorf("%s doesn't work: %v", c.Name, err)
			}
		}
		if !maps.Equal(got, want) {
			t.Errorf("got %v, want %v", got, want)
		}
	}
}
