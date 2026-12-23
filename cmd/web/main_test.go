package main

import (
	"bytes"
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
	"knifedrop/session"
	"knifedrop/sim"
)

func TestMain(m *testing.M) {
	if err := sim.Load(os.DirFS("../../assets/content")); err != nil {
		panic(err)
	}
	m.Run()
}

// inAFight starts a run that's just met some enemies.
func inAFight(t *testing.T, s *server, setup string) {
	t.Helper()
	var run headless.RunSetup
	if err := json.Unmarshal([]byte(setup), &run); err != nil {
		t.Fatal(err)
	}
	if err := s.use(session.New(s.dir, run)); err != nil {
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

// plod is the least you can do: end your turn, or press Enter.
func plod(v view) string {
	if !v.Between {
		return `{"end":true}`
	}
	i := slices.IndexFunc(v.Choices, func(c choice) bool { return c.Key == "Enter" })
	if i < 0 {
		return `{"pick":"none"}`
	}
	b, _ := json.Marshal(v.Choices[i].Line)
	return string(b)
}

// checkRecording is for a run you've lost. What was played in the browser runs
// headless, and ends the same way.
func checkRecording(t *testing.T, v view) {
	t.Helper()
	b, err := os.ReadFile(v.File)
	if err != nil {
		t.Fatal(err)
	}
	r, err := headless.Run(v.File, bytes.NewReader(b))
	if err != nil || r.Outcome != sim.Lost || r.Fight.Round != v.Round || v.Won || v.Health != 0 {
		t.Errorf("the recording ended differently: %+v, %v", r, err)
	}
}

// checkSameStart is for starting the same run again, which has its own recording.
func checkSameStart(t *testing.T, first, again view) {
	t.Helper()
	sameHand := slices.EqualFunc(again.Row.Hand, first.Row.Hand, func(a, b player.RowCard) bool { return a.ID == b.ID })
	if again.Seed != first.Seed || again.Row.Round != 1 || again.File == first.File || !sameHand {
		t.Errorf("want the same run in a new file, got seed %d, %+v, %s", again.Seed, again.Row, again.File)
	}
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
	for i := 0; v.Ending == "" && i <= 2000; i++ {
		v = send(plod(v), http.StatusOK)
	}
	if v.Ending == "" {
		t.Fatal("it never ends")
	}
	send(`{"end":true}`, http.StatusUnprocessableEntity)
	checkRecording(t, v)

	again := post[view](t, s, "POST", "/run", `{"again":true}`, http.StatusOK)
	checkSameStart(t, first, again)
}

func TestChoosingARun(t *testing.T) {
	s := &server{dir: t.TempDir()}
	if err := s.start(42, headless.Choice{}); err != nil {
		t.Fatal(err)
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

func open(t *testing.T, dir string) *server {
	t.Helper()
	s := &server{dir: dir}
	if err := s.open(42); err != nil {
		t.Fatal(err)
	}
	return s
}

// putACard starts a new run, and puts a card in the row. It returns the place,
// counting from 0.
func putACard(t *testing.T, dir string) (s *server, place int) {
	t.Helper()
	s = open(t, dir)
	if v := s.view(); v.Row == nil || v.Seed != 42 || v.CanContinue {
		t.Fatalf("want a new run: %+v", v)
	}
	put := s.view().Row.Hand[0]
	post[view](t, s, "POST", "/command", fmt.Sprintf(`{"put":%q,"in":%d}`, fmt.Sprintf("%s#%d", put.ID, put.Num), put.Fits[0]), http.StatusOK)
	return s, put.Fits[0] - 1
}

func TestGoingBackToYourRun(t *testing.T) {
	dir := t.TempDir()
	_, place := putACard(t, dir)
	if v := open(t, dir).view(); v.Seed != 42 || v.Row.Places[place].Card == nil {
		t.Fatalf("went back to somewhere else: %+v", v.Row)
	}
}

// A crash stops everything, but offers the way back.
func TestGoingBackAfterACrash(t *testing.T) {
	dir := t.TempDir()
	putACard(t, dir)
	s := open(t, dir)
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
}

// A save that can't be read is kept, in case a newer game can read it.
func TestKeepingASaveThatCannotBeRead(t *testing.T) {
	dir := t.TempDir()
	_, place := putACard(t, dir)
	if err := os.WriteFile(filepath.Join(dir, "save.json"), []byte("nonsense"), 0o644); err != nil {
		t.Fatal(err)
	}
	if v := open(t, dir).view(); v.Row == nil || v.Row.Places[place].Card != nil && !v.Row.Places[place].Card.Fixed {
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
		kept += countPromises(t, seed)
	}
	if kept < 200 {
		t.Errorf("only checked %d promises", kept)
	}
}

// countPromises plays a fight with every card it can, and counts the promises kept.
func countPromises(t *testing.T, seed uint64) (kept int) {
	t.Helper()
	s := &server{dir: t.TempDir()}
	inAFight(t, s, fmt.Sprintf(`{"seed":%d,"adventurer":"marta","gear":[{"id":"rusty_sword"},{"id":%q}],"delve":{"id":"crown","row":["ogre","skeletons","rats"]}}`, seed, []string{"shield", "torch"}[seed%2]))
	for v := s.view(); !v.Over; {
		line, aim := firstAimed(v)
		next := post[view](t, s, "POST", "/command", line, http.StatusOK)
		if aim != nil && next.Round == v.Round {
			kept++
			checkPromise(t, fmt.Sprintf("seed %d: %s", seed, line), *aim, v, next)
		}
		v = next
	}
	return kept
}

// firstAimed plays the first card you can aim at someone, at whoever is furthest
// away. If there isn't one, it ends your turn, and aims at nobody.
func firstAimed(v view) (line string, aim *player.Target) {
	i := slices.IndexFunc(v.Hand, func(c player.Card) bool { return len(c.Targets) > 0 && !c.Item })
	if i < 0 {
		return `{"end":true}`, nil
	}
	card := v.Hand[i]
	aim = &card.Targets[len(card.Targets)-1]
	return fmt.Sprintf(`{"play":%q,"at":%q}`, card.ID, aim.At), aim
}

func checkPromise(t *testing.T, what string, aim player.Target, was, now view) {
	t.Helper()
	before, _ := healthAt(was, aim.At)
	after, alive := healthAt(now, aim.At)
	if before-after != aim.Loses || alive == aim.Dies {
		t.Fatalf("%s promised %d (dies: %v), but it went from %d to %d", what, aim.Loses, aim.Dies, before, after)
	}
}

// healthAt also says whether there's anyone there.
func healthAt(v view, at sim.Rank) (int, bool) {
	i := slices.IndexFunc(v.Enemies, func(e player.Enemy) bool { return e.At == at })
	if i < 0 {
		return 0, false
	}
	return v.Enemies[i].Health, true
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

// pictured is everyone you could fight in a dungeon, and what you could find.
func pictured(plan sim.DelvePlan) (ids []string) {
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
	return ids
}

// Everything in the game has a picture, or is meant to share one.
func TestEverythingHasAPicture(t *testing.T) {
	b, err := os.ReadFile("../../assets/page/sprites.js")
	if err != nil {
		t.Fatal(err)
	}
	var ids []string
	for _, a := range sim.Adventurers() {
		ids = append(ids, string(a.ID))
	}
	for _, plan := range sim.Delves() {
		ids = append(ids, pictured(plan)...)
	}
	for _, id := range ids {
		if !strings.Contains(string(b), " "+id+": ") {
			t.Errorf("%s has no picture", id)
		}
	}
}

func checkPainted(t *testing.T, rooms []byte, id string) {
	t.Helper()
	if !regexp.MustCompile(`(?m)^  ` + id + `(\(|:)`).Match(rooms) {
		t.Errorf("%s has no room", id)
	}
}

// So does everything that could be in the row, which is painted instead.
func TestEveryRoomIsPainted(t *testing.T) {
	b, err := os.ReadFile("../../assets/page/room.js")
	if err != nil {
		t.Fatal(err)
	}
	painted := func(id string) { checkPainted(t, b, id) }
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

func playLines(t *testing.T, s *server, lines ...headless.Line) {
	t.Helper()
	for _, line := range lines {
		if _, err := s.session.Play(line); err != nil {
			t.Fatal(err)
		}
	}
}

// Each key does one thing, and every button works.
func TestKeysOnThePage(t *testing.T) {
	s := &server{dir: t.TempDir()}
	inAFight(t, s, `{"seed":1,"deck":["slash"],"added":["strain"],"belt":["bomb"],"baggage":["ration","ration","waterskin"],"delve":{"id":"crown","row":["rats"]}}`)
	playLines(t, s, headless.Line{Belt: "bomb", At: new(sim.Rank)}, headless.Line{Walk: true})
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
