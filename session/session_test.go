package session

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"math/rand/v2"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"

	"knifedrop/headless"
	"knifedrop/player"
	"knifedrop/sim"
)

func TestMain(m *testing.M) {
	if err := sim.Load(os.DirFS("../assets/content"), os.DirFS("../scenarios/content")); err != nil {
		panic(err)
	}
	m.Run()
}

var marta = headless.Choice{Delve: "debug_dungeon", Adventurer: "debug_marta"}

func TestRecordingsAreNeverOverwritten(t *testing.T) {
	dir := t.TempDir()
	names := map[string]bool{}
	for range 5 { // fast enough to share a timestamp
		file, err := newFile(dir, 42)
		if err != nil {
			t.Fatal(err)
		}
		mustClose(t, file)
		names[file.Name()] = true
	}
	if len(names) != 5 {
		t.Errorf("only %d different names: %v", len(names), names)
	}
}

func start(t *testing.T, dir string, seed uint64, c headless.Choice) *Session {
	t.Helper()
	s, err := Start(dir, seed, c)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func mustClose(t *testing.T, c io.Closer) {
	t.Helper()
	if err := c.Close(); err != nil {
		t.Fatal(err)
	}
}

func do(t *testing.T, s *Session, c sim.Command) {
	t.Helper()
	if _, err := s.Do(c); err != nil {
		t.Fatal(err)
	}
}

// fight sets out whatever would start one, and walks into it.
func fight(t *testing.T, s *Session) {
	t.Helper()
	for range 200 {
		if !s.Run.Between() {
			return
		}
		cmd := fightMove(s)
		do(t, s, cmd)
	}
	t.Fatal("there was never a fight")
}

func fightMove(s *Session) sim.Command {
	legal := s.Run.Legal()
	i := slices.IndexFunc(legal, func(c sim.Command) bool {
		return c.Kind == sim.SelectSlot && s.Run.Delve.Row[c.Place-1].Kind().Kind == sim.Monsters
	})
	if i < 0 {
		i = slices.IndexFunc(legal, func(c sim.Command) bool { return c.Kind >= sim.WalkOn && c.Kind != sim.UndoPick })
	}
	return legal[i]
}

func weaken(r *sim.Run) {
	for i := range r.Fight.Enemies {
		r.Fight.Enemies[i].Health = 1
	}
}

func win(t *testing.T, s *Session) {
	t.Helper()
	for !s.Run.Between() {
		weaken(s.Run)
		legal := s.Run.Legal()
		best := legal[0] // ends your turn
		for _, c := range legal {
			if c.Kind == sim.PlayCard && s.Run.Fight.Hand[c.Index].Kind().Targeted {
				best = c
			}
		}
		do(t, s, best)
	}
}

func TestCarryingOn(t *testing.T) {
	dir := t.TempDir()
	if CanContinue(dir) {
		t.Fatal("there's nothing to carry on with yet")
	}
	s := start(t, dir, 7, marta)
	fight(t, s)
	do(t, s, sim.Command{Kind: sim.EndTurn})
	before := s.Run.Health
	mustClose(t, s)
	s, err := Continue(dir)
	if err != nil {
		t.Fatal(err)
	}
	if s.Run.Number != 1 || s.Run.Fight.Round != 2 || s.Run.Health != before || s.Seed != 7 || s.Choice != marta || len(s.Opening) != 0 {
		t.Errorf("want the second turn of the first fight, got fight %d, round %d, %d health, %+v", s.Run.Number, s.Run.Fight.Round, s.Run.Health, s.Choice)
	}
	s.Run.Lasting = append(s.Run.Lasting, sim.ForTheRun("debug_grudge")) // so the fight ends
	win(t, s)
	health := s.Run.Health
	mustClose(t, s)
	if s, err = Continue(dir); err != nil || !s.Run.Between() || s.Run.Number != 1 || s.Run.Health != health {
		t.Fatalf("want to be in the board after the first fight: %v", err)
	}
	fight(t, s)
	die(t, s)
	if CanContinue(dir) {
		t.Error("you can carry on after dying")
	}
	checkRecording(t, s)
}

func die(t *testing.T, s *Session) {
	t.Helper()
	for range 500 {
		do(t, s, s.Run.Legal()[0]) // which is ending your turn, unless you have to discard first
		if s.Run.Outcome != sim.Ongoing {
			return
		}
	}
	t.Fatal("you never died")
}

// checkRecording is for a run you've lost. It has to end with how that went.
func checkRecording(t *testing.T, s *Session) {
	t.Helper()
	file, err := os.ReadFile(s.File)
	if err != nil {
		t.Fatal(err)
	}
	again, err := headless.Run("recording", bytes.NewReader(file))
	if err != nil || again.Outcome != sim.Lost || again.Number != s.Run.Number {
		t.Errorf("the recording went differently: %v", err)
	}
	wrong := strings.Replace(string(file), `"outcome":"lost"`, `"outcome":"won"`, 1)
	if _, err := headless.Run("recording", strings.NewReader(wrong)); err == nil {
		t.Error("a recording that ends differently should say so")
	}
}

// Every card you move is saved, so quitting never costs you any of it.
func TestCarryingOnInTheRow(t *testing.T) {
	dir := t.TempDir()
	s := start(t, dir, 7, headless.Choice{})
	luck := rand.New(rand.NewPCG(7, 1))
	for step := 0; step < 60 && s.Run.Between(); step++ {
		legal := s.Run.Legal()
		do(t, s, legal[luck.IntN(len(legal))])
		again, err := Continue(dir)
		if err != nil {
			t.Fatalf("step %d: %v", step, err)
		}
		// As JSON, because an empty list can come back as nil.
		was, _ := json.Marshal(s.Run.Delve)
		now, _ := json.Marshal(again.Run.Delve)
		if a, b := again.Run, s.Run; !bytes.Equal(was, now) || a.Between() != b.Between() || a.Threat != b.Threat {
			t.Fatalf("step %d: came back to %s, want %s", step, now, was)
		}
		mustClose(t, again)
	}
	mustClose(t, s)
}

func TestSavesThatCannotBeRead(t *testing.T) {
	dir := t.TempDir()
	mustClose(t, start(t, dir, 7, marta))
	path := filepath.Join(dir, saveFile)
	b, _ := os.ReadFile(path)
	for text, want := range map[string]string{
		"{": "save.json: unexpected end",
		regexp.MustCompile(`"version":\d+`).ReplaceAllString(string(b), `"version":1`): "save.json: this save is version 1",
	} {
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
		checkUnreadable(t, dir, text, want)
	}
}

// checkUnreadable is for a save that says what's wrong with it, and that's kept.
func checkUnreadable(t *testing.T, dir, text, want string) {
	t.Helper()
	if _, err := Continue(dir); err == nil || !strings.Contains(err.Error(), want) {
		t.Errorf("got %v, want it to mention %s", err, want)
	}
	if now, _ := os.ReadFile(filepath.Join(dir, saveFile)); string(now) != text {
		t.Error("trying to read a save changed it")
	}
	aside, err := SetAside(dir)
	if kept, _ := os.ReadFile(aside); err != nil || string(kept) != text || CanContinue(dir) {
		t.Errorf("want it moved out of the way: %v", err)
	}
}

// If a save fails, what you did still happened, even when it has nothing to tell you about. So
// whoever's showing the run has to know that it moved on.
func TestAFailedSaveIsNotARefusal(t *testing.T) {
	dir := t.TempDir()
	s := start(t, dir, 7, marta)
	do(t, s, sim.Command{Kind: sim.TakePath, Num: 1})
	s.saves = filepath.Join(dir, "nowhere", saveFile)
	legal := s.Run.Legal()
	put := legal[slices.IndexFunc(legal, func(c sim.Command) bool { return c.Kind == sim.ReplaceSlot })]
	events, err := s.Do(put)
	if len(events) > 0 || !errors.Is(err, ErrUnsaved) {
		t.Errorf("got %v and %v, want nothing but a warning", events, err)
	}
	if card := s.Run.Delve.Selection().Line[0]; card == nil || card.Num != put.Num {
		t.Error("the card should have moved")
	}
	if _, err := s.Do(sim.Command{Kind: sim.EndTurn}); err == nil || errors.Is(err, ErrUnsaved) {
		t.Errorf("got %v, want it refused", err)
	}
	mustClose(t, s)
}

// If the rules break, the turn is half finished, so nothing after it counts.
func TestACrashStopsTheSession(t *testing.T) {
	dir := t.TempDir()
	s := start(t, dir, 7, marta)
	fight(t, s)
	save, _ := os.ReadFile(filepath.Join(dir, saveFile))
	s.Run.Fight.Enemies[0].ID = "nonsense" // looking this up panics, once it's their turn
	round := s.Run.Fight.Round
	_, err := s.Do(sim.Command{Kind: sim.EndTurn})
	if err == nil || s.Crashed == nil || !strings.Contains(err.Error(), "no such enemy: nonsense") || !strings.Contains(err.Error(), s.File) {
		t.Fatalf("got %v, want it to say what broke, and where it's recorded", err)
	}
	if _, again := s.Do(sim.Command{Kind: sim.EndTurn}); again != s.Crashed || s.Run.Fight.Round != round {
		t.Errorf("it carried on: %v", again)
	}
	if now, _ := os.ReadFile(filepath.Join(dir, saveFile)); !bytes.Equal(now, save) {
		t.Error("the crash changed the save")
	}
	if back, err := Continue(dir); err != nil || back.Run.Fight.Round != 1 {
		t.Errorf("want to be able to go back: %v", err)
	}
}

// A session can begin where any file ends, and its own recording can be carried on
// with in the same way.
func TestCarryingOnFromAFile(t *testing.T) {
	dir := t.TempDir()
	text := `{"note":"walking"}
{"start":{"seed":7,"adventurer":"debug_marta"}}
{"go":1}`
	first, err := Replay(dir, "file", strings.NewReader(text))
	if err != nil {
		t.Fatal(err)
	}
	do(t, first, first.Run.Legal()[0])
	b, _ := os.ReadFile(first.File)
	second, err := Replay(dir, "recording", bytes.NewReader(b))
	if err != nil {
		t.Fatalf("%v in\n%s", err, b)
	}
	was, _ := json.Marshal(first.Run.Delve)
	if now, _ := json.Marshal(second.Run.Delve); second.Seed != 7 || !bytes.Equal(was, now) {
		t.Errorf("seed %d, got %s, want %s", second.Seed, now, was)
	}
	broken, err := Replay(dir, "file", strings.NewReader(text+"\n"+`{"rest":true}`))
	if err == nil || broken == nil || broken.Run.Delve.Round == 0 {
		t.Errorf("want to see where it went wrong, got %v, %v", broken, err)
	}
	if _, err := broken.Do(broken.Run.Legal()[0]); !errors.Is(err, errNoRecording) {
		t.Errorf("got %v, want to only be able to look at it", err)
	}
}

// Players never get the cards that are for testing, unless they open a file that needs them.
func TestDebugCardsStayOutOfTheGame(t *testing.T) {
	t.Chdir("..")
	t.Cleanup(func() { mustLoad(t, LoadDebugContent()) })
	real, debug := filepath.Join(t.TempDir(), "real"), filepath.Join(t.TempDir(), "debug")
	mustLoad(t, os.WriteFile(real, []byte(`{"play":"a"}`), 0o644))
	mustLoad(t, os.WriteFile(debug, []byte(`{"play":"debug_hit"}`), 0o644))
	mustLoad(t, LoadContent())
	version := sim.Current().Version()
	for file, want := range map[string]bool{"": false, real: false, debug: true} {
		mustLoad(t, LoadContentFor(file))
		if got := slices.ContainsFunc(sim.EveryCard(), isDebug); got != want {
			t.Errorf("%q: there are debug cards: %v", file, got)
		}
		if sim.Current().Version() != version {
			t.Errorf("%q: debug cards shouldn't stop anyone's save from loading", file)
		}
	}
	if err := LoadContentFor("nobody"); err == nil {
		t.Error("there's no such file")
	}
}

func isDebug(id sim.CardID) bool { return strings.HasPrefix(string(id), "debug_") }

func mustLoad(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

// A run you've cheated in can still be saved and played back, or it'd be no use for finding what went wrong.
func TestCheatsAreSavedAndRecorded(t *testing.T) {
	dir := t.TempDir()
	s := start(t, dir, 7, marta)
	cheat := func(c sim.Cheat) { do(t, s, sim.Command{Kind: sim.Cheating, Cheat: &c}) }
	cheat(sim.Cheat{Do: sim.CheatCard, ID: "debug_star_hit", To: 2})
	cheat(sim.Cheat{Do: sim.CheatImbue, ID: "debug_heavy", Num: s.Run.Cards[len(s.Run.Cards)-1].Num})
	cheat(sim.Cheat{Do: sim.CheatStars, To: 3, Num: s.Run.Cards[len(s.Run.Cards)-1].Num})
	fight(t, s)
	cheat(sim.Cheat{Do: sim.CheatHealth, To: 9})
	cheat(sim.Cheat{Do: sim.CheatCard, ID: "debug_shield"})
	before := s.View()
	mustClose(t, s)
	file, err := os.ReadFile(s.File)
	if err != nil {
		t.Fatal(err)
	}
	replayed, err := headless.Run("recording", bytes.NewReader(file))
	if err != nil {
		t.Fatal(err)
	}
	saved, err := Continue(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer mustClose(t, saved)
	for how, got := range map[string]player.View{"saved": saved.View(), "played back": player.Look(replayed)} {
		if got.Health != 9 || !reflect.DeepEqual(got.Hand, before.Hand) || !reflect.DeepEqual(got.Own, before.Own) {
			t.Errorf("%s, it went differently: %d health, holding %v", how, got.Health, got.Hand)
		}
	}
}
