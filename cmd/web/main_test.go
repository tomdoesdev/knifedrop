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

// endTurn does that, or first discards what it has to.
func endTurn(v view) string {
	if v.Drop == 0 {
		return `{"end":true}`
	}
	var line headless.Line
	for _, c := range v.Hand {
		if c.Spare && len(line.Drop) < v.Drop {
			line.Drop = append(line.Drop, headless.CardRef(c.ID))
		}
	}
	b, _ := json.Marshal(line)
	return string(b)
}

// plod is the least you can do: end your turn, press Enter, or take the first path.
func plod(v view) string {
	if !v.Between {
		return endTurn(v)
	}
	i := slices.IndexFunc(v.Choices, func(c choice) bool { return c.Key == "Enter" || c.Key == "1" })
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
	if again.Seed != first.Seed || again.Row.Round != 0 || len(again.Row.Map.Stops) != len(first.Row.Map.Stops) || again.File == first.File || !sameHand {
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
	if !first.Between || first.Row == nil || len(first.Row.Places) != sim.TheBoard().Places() || first.Seed != 42 {
		t.Fatalf("want a board to plan: %+v", first)
	}
	send(`{"play":"punch"}`, http.StatusUnprocessableEntity)
	send(`{}`, http.StatusUnprocessableEntity)
	send(`nonsense`, http.StatusBadRequest)

	// Doing nothing but walking and ending turns gets you killed in the end. A Striker could
	// dodge a couple of Rats forever.
	v := send(`{"remember":"heavy_hands"}`, http.StatusOK)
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
	post[view](t, s, "POST", "/run", `{"adventurer":"spoon"}`, http.StatusUnprocessableEntity)
	chosen := post[view](t, s, "POST", "/run", `{"delve":"forge","adventurer":"pip"}`, http.StatusOK)
	if chosen.Row.ID != "forge" || chosen.Adventurer.ID != "pip" {
		t.Errorf("want what was chosen, got %+v", chosen.Choice)
	}
}

func TestTheBeltOnThePage(t *testing.T) {
	s := &server{dir: t.TempDir()}
	inAFight(t, s, `{"seed":1,"deck":["brace"],"delve":{"id":"crown","row":["skeletons"],"belt":["fireball","healing_flask"]}}`)
	send := func(line string, status int) view {
		t.Helper()
		return post[view](t, s, "POST", "/command", line, status)
	}
	used := send(`{"belt":"fireball"}`, http.StatusOK) // the only enemy is the obvious target
	if used.Quick || used.Enemies[0].Health != 13 {
		t.Errorf("want the scroll used: %+v", used)
	}
	if len(used.Belt) != 1 {
		t.Errorf("want the scroll gone from the belt: %+v", used.Belt)
	}
	send(`{"belt":"healing_flask"}`, http.StatusUnprocessableEntity) // one quick action a turn
	send(`{"end":true}`, http.StatusOK)
	if again := send(`{"belt":"healing_flask"}`, http.StatusOK); len(again.Belt) != 1 || again.Belt[0].Uses != 2 {
		t.Errorf("want two uses left: %+v", again.Belt)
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

// putACard starts a new run, and puts a card on the board. It returns the place,
// counting from 0.
func putACard(t *testing.T, dir string) (s *server, place int) {
	t.Helper()
	s = open(t, dir)
	if v := s.view(); v.Row == nil || v.Seed != 42 || v.CanContinue {
		t.Fatalf("want a new run: %+v", v)
	}
	post[view](t, s, "POST", "/command", `{"remember":"striker"}`, http.StatusOK)
	post[view](t, s, "POST", "/command", `{"go":1}`, http.StatusOK)
	hand := s.view().Row.Hand
	empty := slices.IndexFunc(s.view().Row.Places, func(p player.Spot) bool { return p.Card == nil })
	put := hand[slices.IndexFunc(hand, func(c player.RowCard) bool { return slices.Contains(c.Fits, empty+1) })]
	post[view](t, s, "POST", "/command", fmt.Sprintf(`{"put":%q,"in":%d}`, fmt.Sprintf("%s#%d", put.ID, put.Num), empty+1), http.StatusOK)
	return s, empty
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
	inAFight(t, s, fmt.Sprintf(`{"seed":%d,"adventurer":"marta","talents":["bare_hands",%q,"worked_up"],"delve":{"id":"crown","row":["ogre","skeletons","rats"]}}`, seed, []string{"heavy_hands", "striker"}[seed%2]))
	for v := s.view(); !v.Over; {
		line, aim := firstAimed(v)
		was := standing(s)
		next := post[view](t, s, "POST", "/command", line, http.StatusOK)
		if aim != nil && next.Round == v.Round {
			kept++
			checkPromise(t, fmt.Sprintf("seed %d: %s", seed, line), *aim, was, standing(s))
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
		return endTurn(v), nil
	}
	card := v.Hand[i]
	aim = &card.Targets[len(card.Targets)-1]
	return fmt.Sprintf(`{"play":%q,"at":%q}`, card.ID, aim.At), aim
}

// standing is everyone you're fighting.
func standing(s *server) []sim.Enemy { return slices.Clone(s.session.Run.Fight.Enemies) }

// checkPromise follows whoever you aimed at, because a card can move them.
func checkPromise(t *testing.T, what string, aim player.Target, was, now []sim.Enemy) {
	t.Helper()
	i := slices.IndexFunc(was, func(e sim.Enemy) bool { return e.At == aim.At })
	before, after := was[i].Health, 0
	j := slices.IndexFunc(now, func(e sim.Enemy) bool { return e.Subject() == was[i].Subject() })
	if j >= 0 {
		after = now[j].Health
	}
	if before-after != aim.Loses || (j < 0) != aim.Dies {
		t.Fatalf("%s promised %d (dies: %v), but it went from %d to %d", what, aim.Loses, aim.Dies, before, after)
	}
}

func TestHits(t *testing.T) {
	s := &server{dir: t.TempDir()}
	inAFight(t, s, `{"seed":3,"deck":["brace"],"delve":{"id":"crown","row":["skeletons"],"belt":["fireball"]}}`)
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

// pictured is everyone you could fight in a dungeon, and what you could find to use
// in a fight. Other tools are only ever cards.
func pictured(plan sim.DelvePlan) (ids []string) {
	cards := []sim.DelveCardID{plan.Keeper}
	for _, level := range plan.Levels {
		cards = append(cards, slices.Concat(level.Deck, plan.Pack)...)
	}
	for _, card := range cards {
		for _, id := range slices.Concat(card.Kind().Enemies...) {
			ids = append(ids, string(id))
		}
	}
	for _, tool := range plan.Finds {
		for _, item := range tool.Kind().InFight {
			ids = append(ids, string(item))
		}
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

// rowRooms is every card on the board that has a room of its own.
func rowRooms() []string {
	var ids []string
	for _, k := range sim.DelveCards() {
		if len(k.Enemies) == 0 && k.Kind != sim.Tool {
			ids = append(ids, string(k.ID))
		}
	}
	return ids
}

// placesToPaint is everywhere else: stops on the map, and dungeons.
func placesToPaint() []string {
	var ids []string
	for _, s := range sim.Stops() {
		ids = append(ids, string(s.ID))
	}
	for _, d := range sim.Delves() {
		ids = append(ids, d.ID)
	}
	return ids
}

// So does everything that could be on the board or on the map, which is painted instead.
func TestEveryRoomIsPainted(t *testing.T) {
	b, err := os.ReadFile("../../assets/page/room.js")
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range append(rowRooms(), placesToPaint()...) {
		checkPainted(t, b, id)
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
	inAFight(t, s, `{"seed":1,"deck":["punch"],"added":["strain"],"baggage":["ration","ration"],"delve":{"id":"crown","row":["rats"],"belt":["bomb"],"path":["camp","vault"]}}`)
	playLines(t, s, headless.Line{Belt: "bomb", At: new(sim.Rank)}, headless.Line{Walk: true})
	got := map[string]string{}
	for _, c := range s.view().Choices {
		got[c.Name] = c.Key
		if command, err := c.Line.Command(s.session.Run); err != nil || s.session.Run.Check(command) != nil {
			t.Errorf("%s doesn't work: %v", c.Name, err)
		}
	}
	if want := map[string]string{"Vault, 1 round": "1", "Rest": "r", "Rest, and eat a Ration": "f"}; !maps.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

// Moving the Ogre closes a gap, and brings its danger into the chest shown on the page.
func TestBoardPreview(t *testing.T) {
	s := &server{dir: t.TempDir()}
	start := headless.RunSetup{Seed: 1, Delve: headless.DelveSetup{ID: "crown", Row: []string{"loose_floor", "rats", "chest", "", "ogre", "", "unknown_memory"}}}
	if err := s.use(session.New(s.dir, start)); err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := s.session.Close(); err != nil {
			t.Error(err)
		}
	}()
	before := post[view](t, s, "GET", "/run", "", http.StatusOK).Row
	after := post[view](t, s, "POST", "/command", `{"put":"ogre","in":4}`, http.StatusOK).Row
	if f := before.Ahead.Fights[1]; !f.Rested || f.Gap != "" || before.Places[3].Rest == "" || before.Ahead.Prizes[0].Danger != 2 {
		t.Errorf("with a gap: %+v", before.Ahead)
	}
	if f := after.Ahead.Fights[1]; !f.Tired || f.Danger != 4 || f.Gap == "" || after.Places[4].Rest != "" {
		t.Errorf("without a gap: %+v", after.Ahead)
	}
}
