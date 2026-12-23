package headless

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"knifedrop/sim"
)

var wholeRun = Choice{Adventurer: "marta", Weapon: "hammer", Offhand: "shield"}

func TestRecordingsAreNeverOverwritten(t *testing.T) {
	dir := t.TempDir()
	names := map[string]bool{}
	for range 5 { // fast enough to share a timestamp
		file, err := newFile(dir, 42)
		if err != nil {
			t.Fatal(err)
		}
		file.Close()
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

func do(t *testing.T, s *Session, c sim.Command) {
	t.Helper()
	if _, err := s.Do(c); err != nil {
		t.Fatal(err)
	}
}

func win(t *testing.T, s *Session) {
	t.Helper()
	for !s.Run.Between() {
		for i := range s.Run.Fight.Enemies {
			s.Run.Fight.Enemies[i].Health = 1
		}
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
	s := start(t, dir, 7, wholeRun)
	do(t, s, sim.Command{Kind: sim.EndTurn})
	s.Close()
	s, err := Continue(dir)
	if err != nil {
		t.Fatal(err)
	}
	if s.Run.Number != 1 || s.Run.Fight.Round != 1 || s.Run.Health != 50 || s.Seed != 7 || s.Choice != wholeRun || len(s.Opening) == 0 {
		t.Errorf("want the first fight from its start, got fight %d, round %d, %d health, %+v", s.Run.Number, s.Run.Fight.Round, s.Run.Health, s.Choice)
	}
	win(t, s)
	health := s.Run.Health
	s.Close()
	if s, err = Continue(dir); err != nil || !s.Run.Between() || s.Run.Number != 1 || s.Run.Health != health {
		t.Fatalf("want to be resting after the first fight: %v", err)
	}
	do(t, s, sim.Command{Kind: sim.NextFight})
	s.Close()

	// Practising is separate, and leaves the run where it was.
	practice := wholeRun
	practice.Fight = 6
	if p := start(t, dir, 1, practice); p.Saving() {
		t.Error("a practice fight shouldn't replace your run")
	}
	if s, err = Continue(dir); err != nil || s.Run.Number != 2 || s.Run.Between() {
		t.Fatalf("want to be in the second fight: %v", err)
	}

	// Once it's over, there's nothing to go back to.
	for s.Run.Outcome == sim.Ongoing {
		do(t, s, sim.Command{Kind: sim.EndTurn})
	}
	if CanContinue(dir) {
		t.Error("you can carry on after dying")
	}

	// Its recording starts from the save, and ends with how it went.
	file, err := os.ReadFile(s.File)
	if err != nil {
		t.Fatal(err)
	}
	again, err := Run("recording", bytes.NewReader(file))
	if err != nil || again.Outcome != sim.Lost || again.Number != 2 {
		t.Errorf("the recording went differently: %v", err)
	}
	wrong := strings.Replace(string(file), `"outcome":"lost"`, `"outcome":"won"`, 1)
	if _, err := Run("recording", strings.NewReader(wrong)); err == nil {
		t.Error("a recording that ends differently should say so")
	}
}

// Every step of exploring is saved, so quitting never costs you any of it.
func TestCarryingOnExploring(t *testing.T) {
	dir := t.TempDir()
	s := start(t, dir, 7, Choice{Fight: PracticeFight() + 1, Adventurer: "marta", Weapon: "rusty_sword", Offhand: "shield"})
	for range 40 {
		way, err := s.Run.Explore()
		if err != nil {
			break // it's met someone
		}
		do(t, s, sim.Command{Kind: sim.Step, Dir: way})
		again, err := Continue(dir)
		if err != nil {
			t.Fatalf("turn %d: %v", s.Run.Dungeon.Turn, err)
		}
		// As JSON, because an empty list can come back as nil.
		was, _ := json.Marshal(s.Run.Dungeon)
		now, _ := json.Marshal(again.Run.Dungeon)
		if a, b := again.Run, s.Run; !bytes.Equal(was, now) || a.Between() != b.Between() || a.Attention != b.Attention || len(a.Baggage) != len(b.Baggage) {
			t.Fatalf("turn %d: came back to %s, want %s", s.Run.Dungeon.Turn, now, was)
		}
		next, _ := s.Run.Explore()
		if way, _ := again.Run.Explore(); way != next {
			t.Fatalf("turn %d: after coming back you'd go %q, not %q", s.Run.Dungeon.Turn, way, next)
		}
		again.Close()
	}
	s.Close()
}

func TestSavesThatCannotBeRead(t *testing.T) {
	dir := t.TempDir()
	start(t, dir, 7, wholeRun).Close()
	path := filepath.Join(dir, saveFile)
	b, _ := os.ReadFile(path)
	for text, want := range map[string]string{
		"{": "save.json: unexpected end",
		strings.Replace(string(b), `"version":1`, `"version":2`, 1): "save.json: this save is version 2",
	} {
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
		if _, err := Continue(dir); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("got %v, want it to mention %s", err, want)
		}
		if now, _ := os.ReadFile(path); string(now) != text {
			t.Error("trying to read a save changed it")
		}
	}
}

// If the rules break, the turn is half finished, so nothing after it counts.
func TestACrashStopsTheSession(t *testing.T) {
	dir := t.TempDir()
	s := start(t, dir, 7, wholeRun)
	save, _ := os.ReadFile(filepath.Join(dir, saveFile))
	s.Do(sim.Command{Kind: sim.Rummage})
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
		b, _ := json.Marshal(Line{Run: &RunSetup{Seed: 1, Content: content, Fights: [][]EnemySetup{{{ID: "skeleton"}}}}})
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
	text := `{"note":"exploring"}
{"start":{"seed":7,"dungeon":"cellars"}}
{"explore":true,"far":true}`
	first, err := Replay(dir, "file", strings.NewReader(text))
	if err != nil {
		t.Fatal(err)
	}
	do(t, first, sim.Command{Kind: sim.Wait})
	b, _ := os.ReadFile(first.File)
	second, err := Replay(dir, "recording", bytes.NewReader(b))
	if err != nil {
		t.Fatalf("%v in\n%s", err, b)
	}
	was, _ := json.Marshal(first.Run.Dungeon)
	if now, _ := json.Marshal(second.Run.Dungeon); second.Seed != 7 || !bytes.Equal(was, now) {
		t.Errorf("seed %d, got %s, want %s", second.Seed, now, was)
	}
	broken, err := Replay(dir, "file", strings.NewReader(text+"\n"+`{"stairs":true}`))
	if err == nil || broken == nil || broken.Run.Dungeon.Turn == 0 {
		t.Errorf("want to see where it went wrong, got %v, %v", broken, err)
	}
}
