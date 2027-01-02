package session

import (
	"bytes"
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"knifedrop/internal/check"
)

// Keep these tests independent of the game format. The store preserves
// arbitrary bytes, including archives it cannot restore.
func fixture() image {
	return image{profile: profile{revision: 4, current: []byte("playing"), last: []byte("previous"), chapters: []string{"vault"}},
		archives: []archive{{1, "abandoned", "previous-a.json", []byte("ignored")}}}
}

func testStore(t *testing.T, dir string) *store {
	t.Helper()
	s, err := openStore(dir, func() (image, error) { return fixture(), nil })
	check.NoError(t, err)
	t.Cleanup(func() { check.NoError(t, s.Close()) })
	return s
}

func TestStoreTransactions(t *testing.T) {
	dir := t.TempDir()
	a, b := testStore(t, dir), testStore(t, dir)
	old, err := b.read()
	check.NoError(t, err)
	after, err := a.write(old, change{current: []byte("won"), record: []byte("win"), unlock: "tomb"})
	check.NoError(t, err)
	_, err = b.write(old, change{current: []byte("lost")})
	check.ErrorIf(t, !errors.Is(err, ErrChanged), "stale transaction: %v", err)
	actual, err := b.read()
	check.NoError(t, err)
	check.ErrorIf(t, !actual.same(after) || len(actual.chapters) != 2, "incomplete victory: %v", actual)
	ack := errors.New("lost reply")
	_, err = b.reconcile(old, after, ack)
	check.NoError(t, err)
	_, err = a.write(after, change{current: []byte("won"), replacement: "restart"})
	check.NoError(t, err)
	_, err = b.reconcile(old, after, ack)
	check.ErrorIf(t, !errors.Is(err, ErrChanged), "same bytes from different revision: %v", err)
}

// Abort after the checkpoint update. Both the recording and the unlock
// must stay at the old revision, even when the final statement fails.
func TestLateFailure(t *testing.T) {
	s := testStore(t, t.TempDir())
	_, err := s.db.Exec("CREATE TRIGGER fail BEFORE INSERT ON chapters BEGIN SELECT RAISE(ABORT,'disk full'); END")
	check.NoError(t, err)
	old := fixture().profile
	_, err = s.write(old, change{current: []byte("won"), record: []byte("win"), unlock: "next"})
	check.ErrorIf(t, err == nil, "trigger ignored")
	check.NoError(t, schema.verifyImage(s.path, 1, fixture()))
	_, err = s.reconcile(old, profile{}, os.ErrPermission)
	check.ErrorIf(t, !errors.Is(err, os.ErrPermission), "lost original error: %v", err)
}

func TestExportSnapshot(t *testing.T) {
	dir := t.TempDir()
	dest := filepath.Join(dir, "snapshot")
	err := Export(dir, dest)
	check.FatalIf(t, err == nil, "export created a database")
	s := testStore(t, dir)
	check.NoError(t, Export(dir, dest))
	check.ErrorIf(t, Export(dir, dest) == nil, "overwrote an existing export")
	for name, want := range map[string]string{"current.json": "playing", "last-run.json": "previous", "previous-1.json": "ignored", "chapters.json": `["vault"]`} {
		data, err := os.ReadFile(filepath.Join(dest, name))
		check.NoError(t, err)
		check.ErrorIf(t, string(data) != want, "wrong %s: %s", name, data)
	}
	check.NoError(t, schema.verifyImage(s.path, 1, fixture()))
}

// A failed file in the set must leave no importable partial directory.
func TestFailedExport(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "backups", "snapshot")
	err := publishExport(dir, map[string][]byte{"current.json": {1}, "missing/name": {2}})
	check.FatalIf(t, err == nil, "published an incomplete export")
	_, err = os.Stat(dir)
	check.ErrorIf(t, !errors.Is(err, os.ErrNotExist), "partial export visible: %v", err)
	check.NoError(t, fixture().export(dir))
}

func TestStoreHistory(t *testing.T) {
	s := testStore(t, t.TempDir())
	p := fixture().profile
	for i := range 4 {
		var err error
		p, err = s.write(p, change{current: []byte{byte(i)}})
		check.NoError(t, err)
	}
	_, im, err := schema.verified(s.path)
	check.NoError(t, err)
	check.FatalIf(t, len(im.recent) != 2 || !bytes.Equal(im.recent[0].data, []byte{2}), "wrong history: %v", im.recent)
	_, err = s.write(p, change{current: []byte("new"), replacement: "restart"})
	check.NoError(t, err)
	_, im, err = schema.verified(s.path)
	check.NoError(t, err)
	check.ErrorIf(t, len(im.recent) != 0 || len(im.archives) != 2 || !bytes.Equal(im.archives[1].data, p.current), "incorrect restart")
}

func winChange() change {
	return change{current: []byte("won"), record: []byte("record"), unlock: "next"}
}

// Exercise a future index upgrade without inventing a second release.
func nextSchema() migrations {
	return migrations{schema[0], {version: 2, read: readsV1, run: func(tx *sql.Tx) error {
		_, err := tx.Exec("CREATE INDEX by_kind ON archive(kind)")
		return err
	}}}
}

func TestUpgradeAndRollback(t *testing.T) {
	dir := t.TempDir()
	s := testStore(t, dir)
	failed := append(nextSchema(), migration{version: 3, read: readsV1, run: func(tx *sql.Tx) error {
		_, err := tx.Exec("ALTER TABLE missing ADD COLUMN name TEXT")
		return err
	}})
	check.ErrorIf(t, failed.upgrade(s) == nil, "missing table ignored")
	check.NoError(t, schema.verifyImage(s.path, 1, fixture()))
	check.NoError(t, nextSchema().upgrade(s))
	check.NoError(t, nextSchema().upgrade(s))
	check.NoError(t, nextSchema().verifyImage(s.path, 2, fixture()))
	backups, err := filepath.Glob(filepath.Join(dir, "before-upgrade-*"))
	check.NoError(t, err)
	check.FatalIf(t, len(backups) != 2, "unexpected backups: %v", backups)
	check.NoError(t, schema.verifyImage(backups[0], 1, fixture()))
	var indexes int
	check.NoError(t, s.db.QueryRow("SELECT count(*) FROM sqlite_schema WHERE type='index' AND name='by_kind'").Scan(&indexes))
	check.ErrorIf(t, indexes != 1, "missing migrated index")
	restoreBackup(t, backups[0])
	_, err = s.write(fixture().profile, winChange())
	check.ErrorIf(t, !errors.Is(err, ErrSchema), "old writer accepted: %v", err)
	check.ErrorIf(t, !errors.Is(schema.upgrade(s), ErrSchema), "downgraded profile")
}

func TestUpgradeConflict(t *testing.T) {
	s := testStore(t, t.TempDir())
	_, err := s.write(fixture().profile, winChange())
	check.NoError(t, err)
	err = nextSchema().install(s, 1, fixture())
	check.ErrorIf(t, !errors.Is(err, ErrChanged), "used stale backup: %v", err)
	_, _, err = schema.backup(s.db, s.path)
	check.ErrorIf(t, err == nil, "backed up inside a regular file")
}

func TestRefuseUnknownProfile(t *testing.T) {
	for _, payload := range []string{"", "damaged"} {
		dir := t.TempDir()
		path := filepath.Join(dir, databaseFile)
		check.NoError(t, os.WriteFile(path, []byte(payload), 0600))
		_, err := openStore(dir, nil)
		check.ErrorIf(t, err == nil, "replaced unknown file")
		got, err := os.ReadFile(path)
		check.NoError(t, err)
		check.ErrorIf(t, string(got) != payload, "changed unreadable profile")
	}
}

// An installation that skips a release must reach the same schema and
// payload as a fresh database. Catch missing and duplicated step numbers.
func TestMigrationSequence(t *testing.T) {
	for _, number := range []int{1, 2, 3} {
		path := filepath.Join(t.TempDir(), databaseFile)
		check.NoError(t, os.WriteFile(path, nil, 0600))
		db := testConnection(t, path, false)
		steps := nextSchema()
		steps[1].version = number
		err := steps.initialize(db, fixture())
		if number != 2 {
			check.ErrorIf(t, err == nil, "accepted step %d", number)
			continue
		}
		check.NoError(t, err)
		check.NoError(t, nextSchema().verifyImage(path, 2, fixture()))
	}
}

// When two openers have already taken an identical backup the second
// must observe the upgrade, without trying to apply the index twice.
func TestParallelUpgrade(t *testing.T) {
	dir := t.TempDir()
	a, b := testStore(t, dir), testStore(t, dir)
	done := make(chan error, 2)
	for _, s := range []*store{a, b} {
		go func() { done <- nextSchema().install(s, 1, fixture()) }()
	}
	for range 2 {
		check.NoError(t, <-done)
	}
	check.NoError(t, nextSchema().verifyImage(a.path, 2, fixture()))
}
