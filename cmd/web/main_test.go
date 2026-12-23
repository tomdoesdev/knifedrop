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

// inAFight starts a run that's just met some enemies.
func inAFight(t *testing.T, s *server, setup string) {
	t.Helper()
	var run headless.RunSetup
	if err := json.Unmarshal([]byte(setup), &run); err != nil {
		t.Fatal(err)
	}
	if err := s.use(headless.NewSession(s.dir, run)); err != nil {
		t.Fatal(err)
	}
	if _, err := s.session.Play(headless.Line{Walk: true}); err != nil || s.session.Run.Between() {
		t.Fatalf("there's no fight: %v", err)
	}
}

// post sends the server something, and reads what comes back.
func post[Answer any](t *testing.T, s *server, method, path, body string, wantStatus int) Answer {
	t.Helper()
	w := httptest.NewRecorder()
	s.handler().ServeHTTP(w, httptest.NewRequest(method, path, strings.NewReader(body)))
	var answer Answer
	if err := json.Unmarshal(w.Body.Bytes(), &answer); err != nil || w.Code != wantStatus {
		t.Fatalf("%s %s %s: status %d, %s", method, path, body, w.Code, w.Body)
	}
	return answer
}

func TestPlayingOverHTTP(t *testing.T) {
	s := &server{dir: t.TempDir()}
	if err := s.start(42, headless.Choice{}); err != nil {
		t.Fatal(err)
	}
	send := func(line string, status int) view {
		t.Helper()
		return post[view](t, s, "POST", "/command", line, status)
	}

	first := post[view](t, s, "GET", "/run", "", http.StatusOK)
	if !first.Between || first.Row == nil || len(first.Row.Places) != sim.Places || first.Seed != 42 {
		t.Fatalf("want a row to plan: %+v", first)
	}
	send(`{"play":"slash"}`, http.StatusUnprocessableEntity)
	send(`{}`, http.StatusUnprocessableEntity)
	send(`nonsense`, http.StatusBadRequest)

	// Doing nothing but walking and ending turns gets you killed in the end.
	v := first
	for i := 0; v.Ending == ""; i++ {
		if i > 2000 {
			t.Fatal("it never ends")
		}
		line := `{"end":true}`
		if v.Between {
			line = `{"pick":"none"}`
			for _, c := range v.Choices {
				if c.Key == "Enter" {
					b, _ := json.Marshal(c.Line)
					line = string(b)
				}
			}
		}
		v = send(line, http.StatusOK)
	}
	send(`{"end":true}`, http.StatusUnprocessableEntity)

	// What was played in the browser runs headless, and ends the same way.
	file, err := os.Open(v.File)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	r, err := headless.Run(v.File, file)
	if err != nil || r.Outcome != sim.Lost || r.Fight.Round != v.Round || v.Won || v.Health != 0 {
		t.Errorf("the recording ended differently: %+v, %v", r, err)
	}

	again := post[view](t, s, "POST", "/run", `{"again":true}`, http.StatusOK)
	if again.Seed != 42 || again.Row.Round != 1 || again.File == first.File || !slices.EqualFunc(again.Row.Hand, first.Row.Hand, func(a, b player.RowCard) bool { return a.ID == b.ID }) {
		t.Errorf("want the same run in a new file, got seed %d, %+v, %s", again.Seed, again.Row, again.File)
	}
	post[view](t, s, "POST", "/run", `{"delve":"nowhere"}`, http.StatusUnprocessableEntity)
	post[view](t, s, "POST", "/run", `{"weapon":"spoon"}`, http.StatusUnprocessableEntity)
	chosen := post[view](t, s, "POST", "/run", `{"delve":"forge","adventurer":"pip","weapon":"hammer","offhand":"torch"}`, http.StatusOK)
	if chosen.Row.ID != "forge" || chosen.Adventurer.ID != "pip" || chosen.Choice.Weapon != "hammer" {
		t.Errorf("want what was chosen, got %+v", chosen.Choice)
	}
}

func TestRummagingOnThePage(t *testing.T) {
	s := &server{dir: t.TempDir()}
	inAFight(t, s, `{"seed":1,"deck":["brace"],"belt":["fireball"],"pack":["knife","bomb","oil","hook"],"delve":{"id":"crown","row":["skeletons"]}}`)
	send := func(line string, status int) view {
		t.Helper()
		return post[view](t, s, "POST", "/command", line, status)
	}
	used := send(`{"belt":"fireball"}`, http.StatusOK) // the only enemy is the obvious target
	if used.Quick || used.Enemies[0].Health != 13 {
		t.Errorf("want the scroll used: %+v", used)
	}
	send(`{"rummage":true}`, http.StatusUnprocessableEntity)
	send(`{"end":true}`, http.StatusOK)
	found := send(`{"rummage":true}`, http.StatusOK)
	if len(found.Rummaged) != 3 || len(found.Pack) != 1 {
		t.Fatalf("want three items to choose from: %+v", found)
	}
	took := send(fmt.Sprintf(`{"take":%q}`, found.Rummaged[0].ID), http.StatusOK)
	if len(took.Rummaged) != 0 || len(took.Pack) != 3 || len(took.Aside) != 1 || took.Aside[0] != found.Rummaged[0] {
		t.Errorf("want it ready for next turn: %+v", took)
	}
}

func TestGoingBackToYourRun(t *testing.T) {
	dir := t.TempDir()
	open := func() *server {
		s := &server{dir: dir}
		if err := s.open(42); err != nil {
			t.Fatal(err)
		}
		return s
	}
	s := open()
	if v := s.view(); v.Row == nil || v.Seed != 42 || v.CanContinue {
		t.Fatalf("want a new run: %+v", v)
	}
	put := s.view().Row.Hand[0]
	post[view](t, s, "POST", "/command", fmt.Sprintf(`{"put":%q,"in":%d}`, fmt.Sprintf("%s#%d", put.ID, put.Num), put.Fits[0]), http.StatusOK)

	// Starting the game again goes back to where you were.
	s = open()
	if v := s.view(); v.Seed != 42 || v.Row.Places[put.Fits[0]-1].Card == nil {
		t.Fatalf("went back to somewhere else: %+v", v.Row)
	}

	// A crash stops everything, but offers the way back.
	s.session.Run.Delve.Row[0] = &sim.DelveCard{ID: "nonsense"} // looking this up panics
	type refusal struct {
		Error       string
		CanContinue bool
	}
	if r := post[refusal](t, s, "POST", "/command", `{"walk":true}`, http.StatusInternalServerError); !r.CanContinue || !strings.Contains(r.Error, "broke") {
		t.Fatalf("after a crash, it says %+v", r)
	}
	if v := post[view](t, s, "POST", "/run", `{"continue":true}`, http.StatusOK); v.Seed != 42 || v.Over && !v.Between || v.CanContinue {
		t.Fatalf("didn't go back: %+v", v)
	}

	// A save that can't be read is kept, in case a newer game can read it.
	if err := os.WriteFile(filepath.Join(dir, "save.json"), []byte("nonsense"), 0o644); err != nil {
		t.Fatal(err)
	}
	if v := open().view(); v.Row == nil || v.Row.Places[put.Fits[0]-1].Card != nil && !v.Row.Places[put.Fits[0]-1].Card.Fixed {
		t.Error("want a new run")
	}
	kept, _ := filepath.Glob(filepath.Join(dir, "save-from-*.json"))
	if len(kept) != 1 {
		t.Fatalf("want the old save kept, got %v", kept)
	}
	if b, _ := os.ReadFile(kept[0]); string(b) != "nonsense" {
		t.Error("the old save changed")
	}
}

func TestOtherSitesCantPlay(t *testing.T) {
	s := &server{dir: t.TempDir()}
	if err := s.start(1, headless.Choice{}); err != nil {
		t.Fatal(err)
	}
	r := httptest.NewRequest("POST", "/run", nil)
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
		inAFight(t, s, fmt.Sprintf(`{"seed":%d,"adventurer":"marta","gear":[{"id":"rusty_sword"},{"id":%q}],"delve":{"id":"crown","row":["ogre","skeletons","rats"]}}`, seed, []string{"shield", "torch"}[seed%2]))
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
	inAFight(t, s, `{"seed":1,"deck":["brace"],"belt":["fireball"],"delve":{"id":"crown","row":["skeletons"]}}`)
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

// Each key does one thing, and every button works.
func TestKeysOnThePage(t *testing.T) {
	s := &server{dir: t.TempDir()}
	inAFight(t, s, `{"seed":1,"deck":["slash"],"added":["strain"],"belt":["bomb"],"baggage":["ration","ration","waterskin"],"delve":{"id":"crown","row":["rats"]}}`)
	for _, line := range []headless.Line{{Belt: "bomb", At: new(sim.Rank)}, {Walk: true}} {
		if _, err := s.session.Play(line); err != nil {
			t.Fatal(err)
		}
	}
	got := map[string]string{}
	for _, c := range s.view().Choices {
		got[c.Name] = c.Key
		if command, err := c.Line.Command(s.session.Run); err != nil || s.session.Run.Check(command) != nil {
			t.Errorf("%s doesn't work: %v", c.Name, err)
		}
	}
	if want := map[string]string{"Go down to level 2": "Enter", "Rest": "r", "Rest, and eat a Ration": "f"}; !maps.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}
