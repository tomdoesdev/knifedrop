package session

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"knifedrop/engine"
	"knifedrop/internal/check"
	"knifedrop/internal/checkpoint"
)

func fresh(t *testing.T) *Slot {
	t.Helper()
	p, err := engine.Load(os.DirFS("../testdata/core"))
	check.NoError(t, err)
	s, err := Open(t.TempDir(), p)
	check.NoError(t, err)
	check.NoError(t, s.Start(p.First(7)))
	return s
}
func reopen(t *testing.T, s *Slot) *Slot {
	t.Helper()
	other, err := Open(s.dir, s.content)
	check.NoError(t, err)
	return other
}
func block(t *testing.T, s *Slot, file string) func() {
	t.Helper()
	path := s.path(file + ".new")
	check.NoError(t, os.Mkdir(path, 0700))
	return func() { check.NoError(t, os.Remove(path)) }
}
func step(t *testing.T, s *Slot, c engine.Command) {
	t.Helper()
	_, err := s.Decide(c)
	check.NoError(t, err)
	before, err := s.Run.Save()
	check.NoError(t, err)
	after, err := reopen(t, s).Run.Save()
	check.NoError(t, err)
	check.ErrorIf(t, !bytes.Equal(before, after), "resume changed state")
}

func TestWriteFailures(t *testing.T) {
	s := fresh(t)
	cmd := s.Run.Choices()[0]
	old := s.Run.View()
	unblock := block(t, s, "pending.json")
	steps, err := s.Decide(cmd)
	check.ErrorIf(t, err == nil || len(steps) != 0 || !reflect.DeepEqual(old, s.Run.View()), "recording refusal advanced state")
	unblock()
	unblock = block(t, s, "current.json")
	_, err = s.Decide(cmd)
	check.ErrorIf(t, err == nil || !s.Dirty() || s.Run.View().Number != old.Number+1, "save failure lost move")
	unblock()
	check.NoError(t, s.Retry())
	check.NoError(t, s.Retry())
	check.ErrorIf(t, !reflect.DeepEqual(reopen(t, s).Run.View(), s.Run.View()), "retry repeated the command")
}
func TestOtherWindowAndReadError(t *testing.T) {
	s := fresh(t)
	other := reopen(t, s)
	step(t, s, s.Run.Choices()[0])
	err := other.Start(other.content.First(8))
	check.ErrorIf(t, !errors.Is(err, checkpoint.ErrChanged), "second window replaced a newer run")
	dir := t.TempDir()
	check.NoError(t, os.Mkdir(filepath.Join(dir, "current.json"), 0700))
	_, err = Open(dir, s.content)
	check.ErrorIf(t, err == nil, "read error ignored")
}

// Reach a real win quickly using a tiny authored variant. A failed profile
// publication after the winning save must recover the unlock just once.
func TestRecoverWinAndStartFresh(t *testing.T) {
	s, _ := interruptedWin(t, "chapters.json")
	s = reopen(t, s)
	check.ErrorIf(t, s.Unlocked == "" || len(s.Starts(9)) != 4, "lost unlock")
	verifyFresh(t, reopen(t, s))
}

// The winning move can be waiting when Core changes. Going back to the same
// Core has to give the player what they won.
func TestWinWaitsForItsOwnCore(t *testing.T) {
	s, src := interruptedWin(t, "current.json")
	newer, err := engine.Load(fstest.MapFS{"core.lua": {Data: append(slices.Clone(src), "\n-- updated"...)}})
	check.NoError(t, err)
	after, err := Open(s.dir, newer)
	check.NoError(t, err)
	check.ErrorIf(t, after.Unlocked != "" || after.Warning == "", "expected only a warning")
	back := reopen(t, s)
	check.ErrorIf(t, back.Unlocked == "" || len(back.Starts(9)) != 4, "lost unlock")
	check.ErrorIf(t, reopen(t, s).Unlocked != "", "duplicate announcement")
}

// InterruptedWin beats the boss while one file can't be written.
func interruptedWin(t *testing.T, file string) (*Slot, []byte) {
	t.Helper()
	src, err := os.ReadFile("../testdata/core/core.lua")
	check.NoError(t, err)
	data := []byte(strings.NewReplacer("hp=60", "hp=1", "hp=15", "hp=1", `cost="high"`, `cost="any"`, `name="Guard",`, `name="Guard",damage=10,`).Replace(string(src)))
	p, err := engine.Load(fstest.MapFS{"core.lua": {Data: data}})
	check.NoError(t, err)
	s, err := Open(t.TempDir(), p)
	check.NoError(t, err)
	check.NoError(t, s.Start(p.First(7)))
	for range 48 {
		v := s.Run.View()
		if v.Decision == engine.Fight && v.Active.Kind == "boss" {
			break
		}
		step(t, s, next(t, s.Run))
	}
	check.FatalIf(t, s.Run.View().Active.Kind != "boss", "failed to reach boss")
	unblock := block(t, s, file)
	_, err = s.Decide(next(t, s.Run))
	check.ErrorIf(t, err == nil || !s.Dirty() || s.Run.View().Decision != engine.Victory, "missing interrupted win: decision %s, error %v", s.Run.View().Decision, err)
	unblock()
	return s, data
}

func verifyFresh(t *testing.T, s *Slot) {
	check.ErrorIf(t, s.Unlocked != "", "duplicate announcement")
	check.NoError(t, s.Start(engine.Start{Chapter: "vault", Class: "shaman", Seed: 8}))
	v := s.Run.View()
	check.ErrorIf(t, v.Number != 1 || v.Phase != 1 || v.Wins != 0 || v.HP != v.MaxHP || v.Chapter != "The Vault", "old build leaked")
	check.NoError(t, s.Start(s.content.First(10)))
	check.ErrorIf(t, s.Run.View().Chapter != "The Gaol", "previous chapter lost")
}

func next(t *testing.T, r *engine.Run) engine.Command {
	t.Helper()
	v := r.View()
	if v.Decision == engine.Table {
		return room(t, r)
	}
	for _, c := range r.Choices() {
		if c.Action == "play" && c.Target != 0 || c.Action == "claim" || c.Action == "rest" {
			return c
		}
	}
	return r.Choices()[0]
}
func room(t *testing.T, r *engine.Run) engine.Command {
	t.Helper()
	v := r.View()
	for _, kind := range []string{"portal", "boss", "camp", "event", "chest", "fight"} {
		for _, room := range v.Stacks {
			if room.Kind == kind {
				return engine.Command{Number: v.Number, Action: "enter", Source: room.ID}
			}
		}
	}
	t.Fatal("no available room")
	return engine.Command{}
}

// A failed Continue is tied to the bytes actually inspected. If another
// window has already recovered, an old warning cannot rename its new run.
func TestDamagedSlotBetweenWindows(t *testing.T) {
	slot := fresh(t)
	damaged := []byte("broken")
	check.NoError(t, os.WriteFile(slot.path("current.json"), damaged, 0600))
	stale, freshWindow := reopen(t, slot), reopen(t, slot)
	check.ErrorIf(t, stale.Warning == "" || stale.Run != nil, "corruption not signaled")
	check.NoError(t, freshWindow.Start(slot.content.First(11)))
	if err := stale.Start(slot.content.First(12)); !errors.Is(err, checkpoint.ErrChanged) {
		t.Fatal(err)
	}
	paths, err := filepath.Glob(slot.path("previous-*.json"))
	check.NoError(t, err)
	if len(paths) != 1 {
		t.Fatal(paths)
	}
	b, err := os.ReadFile(paths[0])
	check.NoError(t, err)
	if !bytes.Equal(b, damaged) || reopen(t, slot).Run.Recording().Start.Seed != 11 {
		t.Fatal("wrong backup or overwritten run")
	}
}

// The latest chapter profile takes precedence over earlier unlocks.
func TestNewestChapterAccess(t *testing.T) {
	p, err := engine.Load(os.DirFS("../testdata/core"))
	check.NoError(t, err)
	t.Chdir(t.TempDir())
	for dir, profile := range map[string]string{"runs/core-v4": "[]", "runs/core-v8": "[]", "runs/core-v9": `["vault"]`} {
		check.NoError(t, os.MkdirAll(dir, 0700))
		check.NoError(t, os.WriteFile(dir+"/chapters.json", []byte(profile), 0600))
	}
	s, err := Open(DefaultDir, p)
	check.NoError(t, err)
	check.ErrorIf(t, !reflect.DeepEqual(s.chapters, []string{"vault"}), "lost latest unlock")
}

func TestEveryOldFolderKeepsItsChapters(t *testing.T) {
	for n := oldest; n < engine.Format; n++ {
		saves := t.TempDir()
		folder := filepath.Join(saves, fmt.Sprintf("core-v%d", n))
		check.NoError(t, os.MkdirAll(folder, 0700))
		check.NoError(t, os.WriteFile(filepath.Join(folder, "chapters.json"), []byte(`["vault"]`), 0600))
		b, err := priorChapters(saves)
		check.NoError(t, err)
		check.ErrorIf(t, string(b) != `["vault"]`, "forgot %s", folder)
	}
}

// Older runs have different rules. Only durable chapter access carries over.
func TestDefaultProfileKeepsEarlierChapters(t *testing.T) {
	p, err := engine.Load(os.DirFS("../testdata/core"))
	check.NoError(t, err)
	t.Chdir(t.TempDir())
	check.NoError(t, os.MkdirAll("runs/core-v4", 0700))
	check.NoError(t, os.WriteFile("runs/core-v4/chapters.json", []byte(`["vault"]`), 0600))
	check.NoError(t, os.WriteFile("runs/core-v4/current.json", []byte("old run"), 0600))
	s, err := Open(DefaultDir, p)
	check.NoError(t, err)
	if s.Run != nil || s.Warning != "" || !reflect.DeepEqual(s.chapters, []string{"vault"}) {
		t.Fatal("expected only the unlock", s)
	}
	check.NoError(t, s.Start(p.First(7)))
	data, err := os.ReadFile("runs/core-v4/current.json")
	check.NoError(t, err)
	check.ErrorIf(t, string(data) != "old run", "touched the old checkpoint")
	trial, err := Open("test", p)
	check.NoError(t, err)
	check.ErrorIf(t, len(trial.chapters) != 0, "trial inherited private progress")
}

// The packaged Mac app keeps every version side by side in its own folder.
func TestPackagedChapterAccess(t *testing.T) {
	saves := t.TempDir()
	check.NoError(t, os.MkdirAll(filepath.Join(saves, "core-v9"), 0700))
	check.NoError(t, os.WriteFile(filepath.Join(saves, "core-v9", "chapters.json"), []byte(`["vault"]`), 0600))
	b, err := priorChapters(saves)
	check.NoError(t, err)
	check.ErrorIf(t, string(b) != `["vault"]`, "lost the unlock")
}

// The game stopped between recording a move and saving it. Changing the rules
// before the next start must never lock the player out.
func TestInterruptedMoveAfterAnUpdate(t *testing.T) {
	s, pending := interrupted(t)
	src, err := os.ReadFile("../testdata/core/core.lua")
	check.NoError(t, err)
	newer, err := engine.Load(fstest.MapFS{"core.lua": {Data: append(src, "\n-- updated"...)}})
	check.NoError(t, err)
	after, err := Open(s.dir, newer)
	check.NoError(t, err)
	check.ErrorIf(t, after.Run != nil || after.Warning == "" || after.Dirty(), "expected only a warning: %+v", after)
	check.NoError(t, after.Start(newer.First(9)))
	var j journal
	check.NoError(t, json.Unmarshal(pending, &j))
	check.ErrorIf(t, !bytes.Equal(onlyBackup(t, s), j.Next), "the backup isn't the latest move")
}

// Damage can leave the file readable, or not. The last good save stays either
// way, and the damaged move is kept beside it.
func TestDamagedMoveIsUndone(t *testing.T) {
	for name, damage := range map[string]func([]byte) []byte{
		"unreadable": func([]byte) []byte { return []byte("broken") },
		"one number": func(b []byte) []byte { return bytes.Replace(b, []byte(`"HP":5`), []byte(`"HP":4`), 1) },
		"which save": func(b []byte) []byte { return bytes.Replace(b, []byte(`"Base":"`), []byte(`"Base":"0`), 1) },
		"no state":   func([]byte) []byte { return []byte(`{}`) },
	} {
		s, pending := interrupted(t)
		good, err := os.ReadFile(s.path("current.json"))
		check.NoError(t, err)
		damaged := damage(pending)
		check.FatalIf(t, bytes.Equal(damaged, pending), "%s: nothing was damaged", name)
		check.NoError(t, os.WriteFile(s.path("pending.json"), damaged, 0600))
		after := reopen(t, s)
		check.FatalIf(t, after.Run == nil || after.Warning == "" || after.Run.View().Number != 1, "%s: expected the last save and a warning", name)
		now, err := os.ReadFile(s.path("current.json"))
		check.NoError(t, err)
		check.ErrorIf(t, !bytes.Equal(now, good), "%s: the good save changed", name)
		check.ErrorIf(t, !bytes.Equal(onlyBackup(t, s), damaged), "%s: lost the damaged move", name)
		step(t, after, after.Run.Choices()[0])
		check.ErrorIf(t, reopen(t, s).Warning != "", "%s: warned twice", name)
	}
}

// A move holds the whole run, so it can stand in for a save that's damaged.
func TestMoveReplacesDamagedSave(t *testing.T) {
	for name, damage := range map[string]func(string) error{
		"unreadable": func(path string) error { return os.WriteFile(path, []byte("broken"), 0600) },
		"empty":      func(path string) error { return os.WriteFile(path, nil, 0600) },
		"missing":    os.Remove,
	} {
		s, _ := interrupted(t)
		check.NoError(t, damage(s.path("current.json")))
		after := reopen(t, s)
		check.FatalIf(t, after.Run == nil || after.Run.View().Number != 2 || after.Dirty(), "%s: lost the move", name)
		if name == "unreadable" {
			check.ErrorIf(t, string(onlyBackup(t, s)) != "broken", "no copy of the damaged save")
		}
		step(t, after, after.Run.Choices()[0])
	}
}

// Opening a finished run has nothing new to write.
func TestFinishedRunOpensWithoutWriting(t *testing.T) {
	s, _ := interruptedWin(t, "chapters.json")
	s = reopen(t, s)
	before, err := os.Stat(s.path("last-run.json"))
	check.NoError(t, err)
	reopen(t, s)
	after, err := os.Stat(s.path("last-run.json"))
	check.NoError(t, err)
	check.ErrorIf(t, !os.SameFile(before, after), "wrote the same record again")
}

func interrupted(t *testing.T) (*Slot, []byte) {
	t.Helper()
	s := fresh(t)
	unblock := block(t, s, "current.json")
	_, err := s.Decide(s.Run.Choices()[0])
	check.ErrorIf(t, err == nil || !s.Dirty(), "the save should have failed")
	unblock()
	pending, err := os.ReadFile(s.path("pending.json"))
	check.NoError(t, err)
	return s, pending
}

func onlyBackup(t *testing.T, s *Slot) []byte {
	t.Helper()
	paths, err := filepath.Glob(s.path("previous-*.json"))
	check.NoError(t, err)
	check.FatalIf(t, len(paths) != 1, "backups: %v", paths)
	b, err := os.ReadFile(paths[0])
	check.NoError(t, err)
	return b
}
