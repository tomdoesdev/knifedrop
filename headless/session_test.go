package headless

import (
	"bytes"
	"encoding/json"
	"io"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"knifedrop/sim"
)

var hammer = Choice{Delve: "forge", Adventurer: "marta", Weapon: "hammer", Offhand: "shield"}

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

func start(t *testing.T, dir string, seed uint64, c Choice) *Session {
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
		legal := s.Run.Legal()
		i := slices.IndexFunc(legal, func(c sim.Command) bool {
			d := s.Run.Delve
			card := d.Find(c.Num)
			return c.Kind == sim.PlaceCard && d.Row[c.Place-1] == nil && card.Kind().Kind == sim.Monsters && slices.Contains(d.Hand, card)
		})
		if i < 0 {
			i = slices.IndexFunc(legal, func(c sim.Command) bool { return c.Kind >= sim.WalkOn })
		}
		do(t, s, legal[i])
	}
	t.Fatal("there was never a fight")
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
	s := start(t, dir, 7, hammer)
	fight(t, s)
	before := s.Run.Health
	do(t, s, sim.Command{Kind: sim.EndTurn})
	mustClose(t, s)
	s, err := Continue(dir)
	if err != nil {
		t.Fatal(err)
	}
	if s.Run.Number != 1 || s.Run.Fight.Round != 1 || s.Run.Health != before || s.Seed != 7 || s.Choice != hammer || len(s.Opening) == 0 {
		t.Errorf("want the first fight from its start, got fight %d, round %d, %d health, %+v", s.Run.Number, s.Run.Fight.Round, s.Run.Health, s.Choice)
	}
	win(t, s)
	health := s.Run.Health
	mustClose(t, s)
	if s, err = Continue(dir); err != nil || !s.Run.Between() || s.Run.Number != 1 || s.Run.Health != health {
		t.Fatalf("want to be in the row after the first fight: %v", err)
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
	for s.Run.Outcome == sim.Ongoing {
		do(t, s, sim.Command{Kind: sim.EndTurn})
	}
}

// checkRecording is for a run you've lost. It has to end with how that went.
func checkRecording(t *testing.T, s *Session) {
	t.Helper()
	file, err := os.ReadFile(s.File)
	if err != nil {
		t.Fatal(err)
	}
	again, err := Run("recording", bytes.NewReader(file))
	if err != nil || again.Outcome != sim.Lost || again.Number != s.Run.Number {
		t.Errorf("the recording went differently: %v", err)
	}
	wrong := strings.Replace(string(file), `"outcome":"lost"`, `"outcome":"won"`, 1)
	if _, err := Run("recording", strings.NewReader(wrong)); err == nil {
		t.Error("a recording that ends differently should say so")
	}
}

// Every card you move is saved, so quitting never costs you any of it.
func TestCarryingOnInTheRow(t *testing.T) {
	dir := t.TempDir()
	s := start(t, dir, 7, Choice{})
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
	mustClose(t, start(t, dir, 7, hammer))
	path := filepath.Join(dir, saveFile)
	b, _ := os.ReadFile(path)
	for text, want := range map[string]string{
		"{": "save.json: unexpected end",
		strings.Replace(string(b), `"version":2`, `"version":1`, 1): "save.json: this save is version 1",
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

// If the rules break, the turn is half finished, so nothing after it counts.
func TestACrashStopsTheSession(t *testing.T) {
	dir := t.TempDir()
	s := start(t, dir, 7, hammer)
	fight(t, s)
	save, _ := os.ReadFile(filepath.Join(dir, saveFile))
	do(t, s, sim.Command{Kind: sim.Rummage})
	s.Run.Fight.Bag[0].ID = "nonsense" // looking this up panics, after it's left your pack
	round := s.Run.Fight.Round
	_, err := s.Do(sim.Command{Kind: sim.TakeItem})
	if err == nil || s.Crashed == nil || !strings.Contains(err.Error(), "no such card: nonsense") || !strings.Contains(err.Error(), s.File) {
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

func TestOldRecordingsSayWhyTheyMightFail(t *testing.T) {
	line := func(content string) string {
		b, _ := json.Marshal(Line{Run: &RunSetup{Seed: 1, Content: content, Delve: DelveSetup{ID: "crown"}}})
		return string(b) + "\n" + `{"play":"daze"}`
	}
	for content, want := range map[string]bool{"": false, sim.ContentVersion: false, "older": true} {
		_, err := Run("x", strings.NewReader(line(content)))
		if err == nil || strings.Contains(err.Error(), "have changed since") != want {
			t.Errorf("%q: got %v", content, err)
		}
	}
}

// A session can begin where any file ends, and its own recording can be carried on
// with in the same way.
func TestCarryingOnFromAFile(t *testing.T) {
	dir := t.TempDir()
	text := `{"note":"walking"}
{"start":{"seed":7}}
{"walk":true}`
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
}
