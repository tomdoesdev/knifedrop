package play

import (
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"knifedrop/internal/check"
	"knifedrop/internal/checkpoint"
)

var setup = Setup{Pack: "test", Seed: 7, Class: "pugilist", Chapter: "gaol"}

func created(t *testing.T, s Setup, moves string) (dir, path string) {
	t.Helper()
	dir = filepath.Join(t.TempDir(), "logs")
	l, err := Create(os.DirFS(project), dir, "try", s)
	check.NoError(t, err)
	check.NoError(t, l.Play("stdin", []byte(moves), io.Discard, l.Keep))
	check.NoError(t, l.Close())
	return dir, filepath.Join(dir, "try.jsonl")
}

const opening = `{"enter":2}
{"play":"jab","on":1}
{"end":true}`

// Going on with a log gives the run that there'd be without one.
func TestLogGoesOn(t *testing.T) {
	dir, _ := created(t, setup, opening)
	l, err := Continue(os.DirFS(project), dir, "try")
	check.NoError(t, err)
	s := setup
	table, err := s.Open(os.DirFS(project))
	check.NoError(t, err)
	check.NoError(t, table.Play("stdin", []byte(opening), io.Discard, nil))
	check.ErrorIf(t, save(t, l.Table) != save(t, table), "the runs differ")
	check.NoError(t, l.Play("stdin", []byte(`{"end":true}`), io.Discard, l.Keep))
	check.NoError(t, l.Close())
	l, err = Continue(os.DirFS(project), dir, "try")
	check.NoError(t, err)
	check.ErrorIf(t, l.run.View().Number != 5, "at decision %d", l.run.View().Number)
}

func TestLogKeepsItsScene(t *testing.T) {
	s := setup
	s.Lua = `{enemies={{id="bow",hp=5}}, hand={"jab"}, faces={6,6,6,6}}`
	dir, _ := created(t, s, `{"end":true}`)
	l, err := Continue(os.DirFS(project), dir, "try")
	check.NoError(t, err)
	check.ErrorIf(t, l.run.View().Combat.Foes[0].HP != 5, "%s", l.Position())
}

func TestLogNames(t *testing.T) {
	dir, _ := created(t, setup, opening)
	for _, name := range []string{"", "../run", "a/b", `a\b`, ".x", "x.jsonl"} {
		_, err := Create(os.DirFS(project), dir, name, setup)
		check.ErrorIf(t, err == nil || !strings.Contains(err.Error(), "name of a log"), "%q: %v", name, err)
	}
	_, err := Create(os.DirFS(project), dir, "try", setup)
	check.ErrorIf(t, err == nil || !strings.Contains(err.Error(), "already a log"), "%v", err)
	_, err = Continue(os.DirFS(project), dir, "other")
	check.ErrorIf(t, err == nil || !strings.Contains(err.Error(), "no log called"), "%v", err)
}

// While one program plays a log, no other one can.
func TestLogHasOnePlayer(t *testing.T) {
	dir, path := created(t, setup, opening)
	a, err := Continue(os.DirFS(project), dir, "try")
	check.NoError(t, err)
	_, err = Continue(os.DirFS(project), dir, "try")
	busy, ok := errors.AsType[*Busy](err)
	check.ErrorIf(t, !ok || busy.Program != os.Getpid(), "%v", err)
	_, err = Create(os.DirFS(project), dir, "try", setup)
	check.ErrorIf(t, err == nil || !strings.Contains(err.Error(), "already a log"), "%v", err)
	check.NoError(t, Replay(os.DirFS(project), dir, "try", io.Discard))
	check.NoError(t, a.Close())

	// A log that can't go on doesn't stay locked.
	good, err := os.ReadFile(path)
	check.NoError(t, err)
	check.NoError(t, os.WriteFile(path, good[:len(good)-1], 0o600))
	_, err = Continue(os.DirFS(project), dir, "try")
	check.ErrorIf(t, err == nil || !strings.Contains(err.Error(), "cut off"), "%v", err)
	check.NoError(t, os.WriteFile(path, good, 0o600))
	a, err = Continue(os.DirFS(project), dir, "try")
	check.NoError(t, err)
	check.NoError(t, a.Close())
}

// Each log has a lock, and so has each write. They may never be the same file.
func TestAnyNameWorks(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"writing", "window", "game"} {
		l, err := Create(os.DirFS(project), dir, name, setup)
		check.FatalIf(t, err != nil, "%s: %v", name, err)
		_, err = l.Line([]byte(`{"enter":2}`))
		check.NoError(t, err)
		check.NoError(t, l.Close())
	}
}

// A move counts if the file has it, whatever went wrong then. Otherwise it
// never happened, and the same move works later.
func TestLogThatCannotBeWritten(t *testing.T) {
	dir, _ := created(t, setup, opening)
	l, err := Continue(os.DirFS(project), dir, "try")
	check.NoError(t, err)
	// Give a rejected append room to reuse the backing array.
	l.text = slices.Grow(l.text, 1024)
	committed := string(l.text)
	before, broken := save(t, l.Table), errors.New("the disk is gone")
	l.publish = func(string, string, []byte) error { return broken }
	_, err = l.Line([]byte(`{"end":true}`))
	check.ErrorIf(t, !errors.Is(err, broken) || save(t, l.Table) != before || string(l.text) != committed || !l.Current(), "%v", err)

	l.publish = func(path, expected string, data []byte) error {
		return errors.Join(checkpoint.Update(path, expected, data), broken)
	}
	reply, err := l.Line([]byte(`{"end":true}`))
	check.ErrorIf(t, err != nil || len(reply.Steps) == 0 || !l.Current(), "%v", err)
	l.publish = checkpoint.Update
	_, err = l.Line([]byte(`{"end":true}`))
	check.ErrorIf(t, err != nil || l.run.View().Number != 6, "%v, at decision %d", err, l.run.View().Number)
	check.NoError(t, l.Close())
	l, err = Continue(os.DirFS(project), dir, "try")
	check.NoError(t, err)
	check.ErrorIf(t, l.run.View().Number != 6, "at decision %d", l.run.View().Number)
}

// A move from the window and a typed one leave the same log.
func TestBothWaysGiveTheSameLog(t *testing.T) {
	dir, path := created(t, setup, opening)
	typed, err := os.ReadFile(path)
	check.NoError(t, err)
	s := setup
	table, err := s.Open(os.DirFS(project))
	check.NoError(t, err)
	check.NoError(t, table.Play("stdin", []byte(opening), io.Discard, nil))
	l, err := Create(os.DirFS(project), dir, "clicked", setup)
	check.NoError(t, err)
	for _, c := range table.run.Recording().Commands {
		reply, err := l.Make(c)
		check.ErrorIf(t, err != nil || reply.Command != c, "%v, %v", reply.Command, err)
	}
	clicked, err := os.ReadFile(filepath.Join(dir, "clicked.jsonl"))
	check.NoError(t, err)
	check.ErrorIf(t, string(clicked) != string(typed), "the logs differ:\n%s\n%s", clicked, typed)
}

// Simulate an external replacement while the writer holds its lease.
// A newer revision wins even when it contains exactly the proposed move.
func TestLogRejectsStaleWriter(t *testing.T) {
	_, newer := created(t, setup, opening+"\n"+`{"end":true}`)
	want, err := os.ReadFile(newer)
	check.NoError(t, err)
	for _, line := range []string{`{"play":"guard"}`, `{"end":true}`} {
		dir, path := created(t, setup, opening)
		l, err := Continue(os.DirFS(project), dir, "try")
		check.NoError(t, err)
		before := save(t, l.Table)
		check.NoError(t, os.WriteFile(path, want, 0600))
		_, err = l.Line([]byte(line))
		check.ErrorIf(t, err == nil || !strings.Contains(err.Error(), "something else has used this log"), "%s: %v", line, err)
		check.ErrorIf(t, !l.Same(want) || save(t, l.Table) != before, "stale writer changed the run")
		check.NoError(t, l.Close())
	}
}

// The window may inspect a live log while the owner plays. A closed handle
// must not be able to append even before its successor changes the file.
func TestLogInspectionDuringPlay(t *testing.T) {
	files := os.DirFS(project)
	scene := setup
	scene.Lua = `{enemies={{id="warrior"}},gear={"ring"},hand={"jab"}}`
	dir, _ := created(t, scene, "")
	l, err := Continue(files, dir, "try")
	check.NoError(t, err)
	first, err := LogOpening(files, dir, "try")
	check.NoError(t, err)
	check.ErrorIf(t, first == "" || first != l.Opening() || !l.Current(), "wrong opening: %q", first)
	_, err = l.Line([]byte(`{"end":true}`))
	check.NoError(t, err)
	later, err := LogOpening(files, dir, "try")
	check.NoError(t, err)
	check.ErrorIf(t, later != "" || !l.Current(), "opening repeated: %q", later)
	check.NoError(t, l.Close())
	other, err := Continue(files, dir, "try")
	check.NoError(t, err)
	_, err = l.Line([]byte(`{"end":true}`))
	check.ErrorIf(t, !errors.Is(err, os.ErrClosed) || !other.Current(), "closed writer: %v", err)
	check.NoError(t, other.Close())
	check.NoError(t, Replay(files, dir, "try", io.Discard))
}

func TestLogRefusesEdits(t *testing.T) {
	dir, path := created(t, setup, opening)
	good, err := os.ReadFile(path)
	check.NoError(t, err)
	for swap, why := range map[string]string{
		`"end":true>"end": true`:                       "someone has edited",
		`"kind":"log">"kind":"test"`:                   "not a log",
		`"seed":7>"seed":8`:                            "way a run starts",
		"\"after\":\"> \"after\":\"0":                  "isn’t the one in the log",
		`"chapter":"gaol">"chapter":"gaol","lua":"{}"`: "scene has changed",
		"{\"at\":3,\"end\">\n{\"at\":3,\"end\"":        "isn’t a move",
		`"end":true>"look":"hand"`:                     "doesn’t go with",
	} {
		from, to, _ := strings.Cut(swap, ">")
		check.FatalIf(t, !strings.Contains(string(good), from), "the log has no %s:\n%s", from, good)
		check.NoError(t, os.WriteFile(path, []byte(strings.Replace(string(good), from, to, 1)), 0o600))
		_, err := Continue(os.DirFS(project), dir, "try")
		check.ErrorIf(t, err == nil || !strings.Contains(err.Error(), why), "%s: %v, want %q", swap, err, why)
	}
	check.NoError(t, os.WriteFile(path, good[:len(good)-1], 0o600))
	_, err = Continue(os.DirFS(project), dir, "try")
	check.ErrorIf(t, err == nil || !strings.Contains(err.Error(), "cut off"), "%v", err)
}

// A harmless change still replays, with a warning. One that changes the run
// says at which move.
func TestReplayAfterAChange(t *testing.T) {
	dir, _ := created(t, setup, opening)
	for swap, why := range map[string]string{">-- A note.\n": "", `name="Cut", damage=7>name="Cut", damage=8`: "line 4"} {
		from, to, _ := strings.Cut(swap, ">")
		files := changedPack(t, from, to)
		_, err := Continue(files, dir, "try")
		check.ErrorIf(t, err == nil || !strings.Contains(err.Error(), "the content or the scene has changed"), "%v", err)
		var out strings.Builder
		err = Replay(files, dir, "try", &out)
		check.ErrorIf(t, !strings.HasPrefix(out.String(), "Warning"), "%s", out.String())
		check.ErrorIf(t, (why == "") != (err == nil) || err != nil && !strings.Contains(err.Error(), why), "%s: %v", swap, err)
	}
}

func changedPack(t *testing.T, from, to string) fs.FS {
	t.Helper()
	data, err := os.ReadFile(project + "/testdata/core/core.lua")
	check.NoError(t, err)
	return fstest.MapFS{"testdata/core/core.lua": {Data: []byte(strings.Replace(string(data), from, to, 1))}}
}
