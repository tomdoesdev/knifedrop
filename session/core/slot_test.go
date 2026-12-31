package core

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"testing/fstest"

	"knifedrop/engine"
	"knifedrop/internal/check"
	"knifedrop/internal/checkpoint"
)

func fresh(t *testing.T) *Slot {
	t.Helper()
	p, err := engine.Load(os.DirFS("../../assets/core"))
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
	src, err := os.ReadFile("../../assets/core/core.lua")
	check.NoError(t, err)
	data := strings.NewReplacer("hp=60", "hp=1", "hp=15", "hp=1", `cost="high"`, `cost="any"`, `name="Guard",`, `name="Guard",damage=10,`).Replace(string(src))
	p, err := engine.Load(fstest.MapFS{"core.lua": {Data: []byte(data)}})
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
	if s.Run.View().Active.Kind != "boss" {
		t.Fatal("failed to reach boss")
	}
	unblock := block(t, s, "chapters.json")
	_, err = s.Decide(next(t, s.Run))
	check.ErrorIf(t, err == nil || !s.Dirty() || s.Run.View().Decision != engine.Victory, "missing interrupted win: decision %s, error %v", s.Run.View().Decision, err)
	unblock()
	s = reopen(t, s)
	check.ErrorIf(t, s.Unlocked == "" || len(s.Starts(9)) != 4, "lost unlock")
	verifyFresh(t, reopen(t, s))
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
	p, err := engine.Load(os.DirFS("../../assets/core"))
	check.NoError(t, err)
	t.Chdir(t.TempDir())
	for dir, profile := range map[string]string{"runs/core-v4": "[]", "runs/core-v5": `["vault"]`} {
		check.NoError(t, os.MkdirAll(dir, 0700))
		check.NoError(t, os.WriteFile(dir+"/chapters.json", []byte(profile), 0600))
	}
	s, err := Open(DefaultDir, p)
	check.NoError(t, err)
	check.ErrorIf(t, !reflect.DeepEqual(s.chapters, []string{"vault"}), "lost latest unlock")
}

// Older runs have different rules. Only durable chapter access carries over.
func TestDefaultProfileKeepsEarlierChapters(t *testing.T) {
	p, err := engine.Load(os.DirFS("../../assets/core"))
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
