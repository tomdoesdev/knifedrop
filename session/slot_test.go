package session

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"testing/fstest"

	"knifedrop/engine"
	"knifedrop/internal/check"
)

func openTest(t testing.TB, dir string, p *engine.Content) *Slot {
	t.Helper()
	s, err := Open(dir, p)
	check.NoError(t, err)
	t.Cleanup(func() { check.NoError(t, s.Close()) })
	return s
}

func fresh(t *testing.T) *Slot {
	t.Helper()
	p, err := engine.Load(os.DirFS("../testdata/core"))
	check.NoError(t, err)
	s := openTest(t, t.TempDir(), p)
	check.NoError(t, s.Start(p.First(7)))
	return s
}

func reopen(t *testing.T, s *Slot) *Slot {
	t.Helper()
	return openTest(t, s.dir, s.content)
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

// A busy database refuses the entire move. Retrying the same command
// after rollback must produce exactly one decision, even on another connection.
func TestWriteFailures(t *testing.T) {
	s := fresh(t)
	other := reopen(t, s)
	tx, err := other.store.db.Begin()
	check.NoError(t, err)
	defer func() { _ = tx.Rollback() }()
	cmd := s.Run.Choices()[0]
	old := s.Run.View()
	steps, err := s.Decide(cmd)
	check.ErrorIf(t, !Busy(err) || len(steps) != 0 || !reflect.DeepEqual(old, s.Run.View()), "refusal advanced state: %v", err)
	check.NoError(t, tx.Rollback())
	step(t, s, cmd)
	check.ErrorIf(t, s.Run.View().Number != old.Number+1, "duplicate payment")
	_, err = other.Decide(cmd)
	check.ErrorIf(t, !errors.Is(err, ErrChanged), "stale move accepted: %v", err)
}

func TestOtherWindowAndReadError(t *testing.T) {
	s := fresh(t)
	other := reopen(t, s)
	step(t, s, s.Run.Choices()[0])
	err := other.Start(other.content.First(8))
	check.ErrorIf(t, !errors.Is(err, ErrChanged), "second window replaced a newer run")
	dir := t.TempDir()
	check.NoError(t, os.Mkdir(filepath.Join(dir, "current.json"), 0700))
	_, err = Open(dir, s.content)
	check.ErrorIf(t, err == nil, "read error ignored")
}

// The old game could stop between publishing the win and the unlock.
// Import reconciles that case once. Reopening must not touch the revision.
func TestRecoverWinAndStartFresh(t *testing.T) {
	dir, p, _ := legacyVictory(t)
	s := openTest(t, dir, p)
	check.ErrorIf(t, s.Unlocked == "" || len(s.Starts(9)) != 4, "lost unlock")
	again := reopen(t, s)
	check.ErrorIf(t, again.revision != s.revision, "rewrote a finished run")
	verifyFresh(t, again)
}

func TestWinWaitsForItsOwnCore(t *testing.T) {
	dir, p, src := legacyVictory(t)
	newer, err := engine.Load(fstest.MapFS{"core.lua": {Data: append(src, ' ')}})
	check.NoError(t, err)
	after := openTest(t, dir, newer)
	check.ErrorIf(t, after.Unlocked != "" || after.Warning == "", "expected only a warning")
	back := openTest(t, dir, p)
	check.ErrorIf(t, back.Unlocked == "" || len(back.Starts(9)) != 4, "lost unlock")
	check.ErrorIf(t, reopen(t, back).Unlocked != "", "duplicate announcement")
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
func damage(t *testing.T, s *Slot, b []byte) {
	t.Helper()
	_, err := s.store.db.Exec("UPDATE slot SET checkpoint=?", b)
	check.NoError(t, err)
}

func TestDamagedSlotBetweenWindows(t *testing.T) {
	s := fresh(t)
	bad := []byte("damaged")
	damage(t, s, bad)
	stale, other := reopen(t, s), reopen(t, s)
	check.ErrorIf(t, stale.Warning == "" || stale.Run != nil, "corruption not signaled")
	check.NoError(t, other.Start(s.content.First(11)))
	err := stale.Start(s.content.First(12))
	check.ErrorIf(t, !errors.Is(err, ErrChanged), "stale restart: %v", err)
	check.ErrorIf(t, !bytes.Equal(onlyBackup(t, s), bad) || reopen(t, s).Run.Recording().Start.Seed != 11, "wrong backup or overwritten run")
}

func TestExplicitRecovery(t *testing.T) {
	s := fresh(t)
	before := s.Run.View()
	step(t, s, s.Run.Choices()[0])
	damage(t, s, []byte("bad"))
	broken := reopen(t, s)
	check.FatalIf(t, !broken.CanRecover() || broken.Run != nil, "expected explicit recovery")
	check.NoError(t, broken.Recover())
	check.ErrorIf(t, broken.CanRecover() || !reflect.DeepEqual(before, reopen(t, s).Run.View()), "incorrect recovery")
	check.ErrorIf(t, string(onlyBackup(t, s)) != "bad", "lost damaged state")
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
	s := openTest(t, DefaultDir, p)
	check.ErrorIf(t, !reflect.DeepEqual(s.chapters, []string{"vault"}), "lost latest unlock")
}

func TestEveryOldFolderKeepsItsChapters(t *testing.T) {
	for n := oldest; n < engine.Format; n++ {
		saves := t.TempDir()
		folder := filepath.Join(saves, fmt.Sprintf("core-v%d", n))
		check.NoError(t, os.MkdirAll(folder, 0700))
		check.NoError(t, os.WriteFile(filepath.Join(folder, "chapters.json"), []byte(`["vault"]`), 0600))
		b, err := schema.priorChapters(saves)
		check.NoError(t, err)
		check.ErrorIf(t, !reflect.DeepEqual(b, []string{"vault"}), "forgot %s", folder)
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
	s := openTest(t, DefaultDir, p)
	if s.Run != nil || s.Warning != "" || !reflect.DeepEqual(s.chapters, []string{"vault"}) {
		t.Fatal("expected only the unlock", s)
	}
	check.NoError(t, s.Start(p.First(7)))
	data, err := os.ReadFile("runs/core-v4/current.json")
	check.NoError(t, err)
	check.ErrorIf(t, string(data) != "old run", "touched the old checkpoint")
	trial := openTest(t, "test", p)
	check.ErrorIf(t, len(trial.chapters) != 0, "trial inherited private progress")
}

// The packaged Mac app keeps every version side by side in its own folder.
func TestPackagedChapterAccess(t *testing.T) {
	saves := t.TempDir()
	check.NoError(t, os.MkdirAll(filepath.Join(saves, "core-v9"), 0700))
	check.NoError(t, os.WriteFile(filepath.Join(saves, "core-v9", "chapters.json"), []byte(`["vault"]`), 0600))
	b, err := schema.priorChapters(saves)
	check.NoError(t, err)
	check.ErrorIf(t, !reflect.DeepEqual(b, []string{"vault"}), "lost the unlock")
}

// The game stopped between recording a move and saving it. Changing the rules
// before the next start must never lock the player out.
func TestInterruptedMoveAfterAnUpdate(t *testing.T) {
	s, pending := interrupted(t)
	src, err := os.ReadFile("../testdata/core/core.lua")
	check.NoError(t, err)
	newer, err := engine.Load(fstest.MapFS{"core.lua": {Data: append(src, "\n-- updated"...)}})
	check.NoError(t, err)
	after := openTest(t, s.dir, newer)
	check.ErrorIf(t, after.Run != nil || after.Warning == "", "expected only a warning: %+v", after)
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
		good, err := os.ReadFile(filepath.Join(s.dir, "current.json"))
		check.NoError(t, err)
		damaged := damage(pending)
		check.FatalIf(t, bytes.Equal(damaged, pending), "%s: nothing was damaged", name)
		check.NoError(t, os.WriteFile(filepath.Join(s.dir, "pending.json"), damaged, 0600))
		after := reopen(t, s)
		check.FatalIf(t, after.Run == nil || after.Warning == "" || after.Run.View().Number != 1, "%s: expected the last save and a warning", name)
		now, err := os.ReadFile(filepath.Join(s.dir, "current.json"))
		check.NoError(t, err)
		check.ErrorIf(t, !bytes.Equal(now, good), "%s: the good save changed", name)
		check.ErrorIf(t, !bytes.Equal(onlyBackup(t, s), damaged), "%s: lost the damaged move", name)
		step(t, after, after.Run.Choices()[0])
		check.ErrorIf(t, reopen(t, s).Warning != "", "%s: warned twice", name)
	}
}

// The legacy fixture is created before the first database open.
func interrupted(t *testing.T) (*Slot, []byte) {
	t.Helper()
	p, b, next := oldMove(t)
	dir := t.TempDir()
	pending := pendingBytes(t, b, next)
	putFiles(t, dir, map[string][]byte{"current.json": b, "pending.json": pending})
	return &Slot{dir: dir, content: p}, pending
}

func onlyBackup(t *testing.T, s *Slot) []byte {
	t.Helper()
	_, data, err := schema.verified(filepath.Join(s.dir, databaseFile))
	check.NoError(t, err)
	check.FatalIf(t, len(data.archives) != 1, "expected one backup, got %d", len(data.archives))
	return data.archives[0].data
}

// A one-hit boss makes recovery fixtures independent of game balance.
func winContent(t *testing.T) (*engine.Content, []byte) {
	t.Helper()
	src, err := os.ReadFile("../testdata/core/core.lua")
	check.NoError(t, err)
	data := []byte(strings.NewReplacer("hp=60", "hp=1", "hp=15", "hp=1", `cost="high"`, `cost="any"`, `name="Guard",`, `name="Guard",damage=10,`).Replace(string(src)))
	p, err := engine.Load(fstest.MapFS{"core.lua": {Data: data}})
	check.NoError(t, err)
	return p, data
}

// Restarting with the same seed recreates the same bytes. A command from
// the previous game must still fail, even when it would be legal again.
func TestSameSeedRestart(t *testing.T) {
	s := fresh(t)
	other := reopen(t, s)
	check.NoError(t, s.Start(s.content.First(7)))
	check.FatalIf(t, !bytes.Equal(s.current, other.current) || s.revision == other.revision, "restart did not advance the revision")
	_, err := other.Decide(other.Run.Choices()[0])
	check.ErrorIf(t, !errors.Is(err, ErrChanged) || other.Run.MoveCount() != 0, "stale selection accepted: %v", err)
	check.ErrorIf(t, !reopen(t, s).profile.same(s.profile) || !bytes.Equal(onlyBackup(t, s), other.current), "changed the new run or its archive")
}

// Distinct decisions from the same turn cannot both win. This exercises
// the live engine callback, including its unpublished command history.
func TestCompetingDecisions(t *testing.T) {
	s := fresh(t)
	other := reopen(t, s)
	step(t, s, s.Run.Choices()[0])
	_, err := other.Decide(other.Run.Choices()[1])
	check.ErrorIf(t, !errors.Is(err, ErrChanged) || other.Run.MoveCount() != 0, "advanced a stale game: %v", err)
	check.ErrorIf(t, !reopen(t, s).profile.same(s.profile), "overwrote the first decision")
}

// Import is one way. Continued play and restarts leave every legacy byte
// in place. A profile without JSON never starts publishing JSON either.
func TestNoLegacyWrites(t *testing.T) {
	p, old, next := oldMove(t)
	original := map[string][]byte{"current.json": old, "pending.json": pendingBytes(t, old, next), "chapters.json": []byte("[]")}
	for _, files := range []map[string][]byte{original, {}} {
		dir := t.TempDir()
		putFiles(t, dir, files)
		s := openTest(t, dir, p)
		check.NoError(t, s.Start(p.First(7)))
		step(t, s, s.Run.Choices()[0])
		check.NoError(t, s.Start(p.First(8)))
		unchangedSources(t, dir, files)
		names, err := filepath.Glob(filepath.Join(dir, "*.json"))
		check.NoError(t, err)
		check.ErrorIf(t, len(names) != len(files), "wrote extra JSON: %v", names)
	}
}
