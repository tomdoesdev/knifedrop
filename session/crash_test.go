package session

import (
	"database/sql"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"knifedrop/internal/check"
)

// Run a real second process. Exiting inside the transaction skips rollback,
// database close and lock cleanup, just as killing the game would.
func interrupt(t *testing.T, dir, kind, point string) {
	t.Helper()
	cmd := exec.Command(os.Args[0], "-test.run=^TestInterruptedProcess$")
	cmd.Env = append(os.Environ(), "KNIFEDROP_CRASH_TEST="+dir, "KNIFEDROP_CRASH_KIND="+kind, "KNIFEDROP_CRASH_POINT="+point)
	output, err := cmd.CombinedOutput()
	// A distinct status proves the child reached the intended boundary.
	exit, ok := errors.AsType[*exec.ExitError](err)
	check.FatalIf(t, !ok || exit.ExitCode() != 19, "child: %v %s", err, output)
}

func TestInterruptedProcess(t *testing.T) {
	dir := os.Getenv("KNIFEDROP_CRASH_TEST")
	if dir == "" {
		t.Skip("only runs as a child process")
	}
	kind, point := os.Getenv("KNIFEDROP_CRASH_KIND"), os.Getenv("KNIFEDROP_CRASH_POINT")
	switch kind {
	case "import":
		interruptImport(t, dir, point)
	case "upgrade":
		s := testStore(t, dir)
		steps := append(nextSchema(), migration{version: 3, read: readsV1, run: func(*sql.Tx) error {
			os.Exit(19)
			return nil
		}})
		check.NoError(t, steps.upgrade(s))
	default:
		interruptWrite(t, testStore(t, dir), crashChange(kind), point)
	}
}

func crashChange(kind string) change {
	switch kind {
	case "decision":
		return change{current: []byte("paid")}
	case "restart":
		return change{current: []byte("new"), replacement: "restart"}
	default:
		return winChange()
	}
}

func interruptWrite(t *testing.T, s *store, c change, point string) {
	if point == "before" {
		os.Exit(19)
	}
	tx, err := s.db.Begin()
	check.NoError(t, err)
	check.NoError(t, c.apply(tx, fixture().profile))
	if point == "after" {
		check.NoError(t, tx.Commit())
	}
	os.Exit(19)
}

// Verify all rows, including the paid move's recovery copy and the
// restart's archive. The old and new revisions are the only valid states.
func TestCrashBoundary(t *testing.T) {
	for _, kind := range []string{"decision", "restart", "win"} {
		for _, point := range []string{"before", "during", "after"} {
			t.Run(kind+"/"+point, func(t *testing.T) {
				dir := t.TempDir()
				check.NoError(t, testStore(t, dir).Close())
				interrupt(t, dir, kind, point)
				s := testStore(t, dir)
				want := fixture()
				if point == "after" {
					want = committed(kind)
				}
				check.NoError(t, schema.verifyImage(s.path, 1, want))
			})
		}
	}
}

func committed(kind string) image {
	want := fixture()
	switch kind {
	case "decision":
		want.recent = []archive{{want.revision, "recent", "", want.current}}
	case "restart":
		want.archives = append(want.archives, archive{2, "restart", "", want.current})
	}
	want.profile = crashChange(kind).result(want.profile)
	return want
}

// Kill the importer after the staging transaction commits, then after
// installation. Both launches must select the very same pending move.
func interruptImport(t *testing.T, dir, point string) {
	p, _, _ := oldMove(t)
	l := legacy{dir: dir, content: p}
	if point == "staged" {
		data, err := l.load()
		check.NoError(t, err)
		f, err := os.CreateTemp(dir, ".install-*")
		check.NoError(t, err)
		check.NoError(t, f.Close())
		check.NoError(t, createDatabase(f.Name(), data))
	} else {
		_, err := openStore(dir, l.load)
		check.NoError(t, err)
	}
	os.Exit(19)
}

func TestInterruptedImport(t *testing.T) {
	p, before, next := oldMove(t)
	files := map[string][]byte{"current.json": before, "pending.json": pendingBytes(t, before, next)}
	for _, point := range []string{"staged", "published"} {
		dir := t.TempDir()
		putFiles(t, dir, files)
		interrupt(t, dir, "import", point)
		_, err := os.Stat(filepath.Join(dir, databaseFile))
		check.FatalIf(t, errors.Is(err, os.ErrNotExist) != (point == "staged"), "wrong installation state at %s: %v", point, err)
		slot := openTest(t, dir, p)
		check.NoError(t, schema.verifyImage(slot.store.path, 1, image{profile: profile{current: next}}))
		unchangedSources(t, dir, files)
	}
}

// Interrupt after the index and its schema version changed, but before
// commit. The older binary must still be able to load the whole profile.
func TestInterruptedUpgrade(t *testing.T) {
	dir := t.TempDir()
	check.NoError(t, testStore(t, dir).Close())
	interrupt(t, dir, "upgrade", "during")
	s := testStore(t, dir)
	check.NoError(t, schema.verifyImage(s.path, 1, fixture()))
	check.NoError(t, nextSchema().upgrade(s))
	check.NoError(t, nextSchema().verifyImage(s.path, 2, fixture()))
}

// Rehearse rollback into a clean folder. Never replace a live database.
func restoreBackup(t *testing.T, path string) {
	t.Helper()
	b, err := os.ReadFile(path)
	check.NoError(t, err)
	dir := t.TempDir()
	putFiles(t, dir, map[string][]byte{databaseFile: b})
	s := testStore(t, dir)
	check.NoError(t, schema.verifyImage(s.path, 1, fixture()))
	_, err = s.write(fixture().profile, winChange())
	check.NoError(t, err)
	check.NoError(t, schema.verifyImage(s.path, 1, committed("win")))
	check.NoError(t, schema.verifyImage(path, 1, fixture()))
}
