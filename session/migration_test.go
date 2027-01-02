package session

import (
	"bytes"
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"knifedrop/engine"
	"knifedrop/internal/check"
)

// A skipped release changes both the slot and chapter layout. A real
// migration supplies the logical columns used for verification and inheritance.
func reshaped() migrations {
	queries := readsV1
	queries.slot = "SELECT revision, snapshot, last_run FROM slot WHERE id=1"
	queries.chapters = "SELECT name FROM chapters ORDER BY name"
	return append(nextSchema(), migration{version: 3, read: queries, run: func(tx *sql.Tx) error {
		_, err := tx.Exec("ALTER TABLE slot RENAME COLUMN checkpoint TO snapshot; ALTER TABLE chapters RENAME COLUMN key TO name")
		return err
	}})
}

// Preserve every byte, including the recovery row, through an upgrade and
// verify the backup with the original reader. Do not allow the old writer.
func TestSkippedStructuralUpgrade(t *testing.T) {
	dir := t.TempDir()
	s := testStore(t, dir)
	_, err := s.write(fixture().profile, change{current: []byte("played")})
	check.NoError(t, err)
	_, want, err := schema.verified(s.path)
	check.NoError(t, err)
	steps := reshaped()
	check.NoError(t, steps.upgrade(s))
	check.NoError(t, steps.upgrade(s))
	check.NoError(t, steps.verifyImage(s.path, 3, want))
	backups, err := filepath.Glob(filepath.Join(dir, "before-upgrade-*.sqlite3"))
	check.NoError(t, err)
	check.FatalIf(t, len(backups) != 1, "expected one backup: %v", backups)
	check.NoError(t, schema.verifyImage(backups[0], 1, want))
	_, err = s.write(want.profile, winChange())
	check.ErrorIf(t, !errors.Is(err, ErrSchema), "old writer: %v", err)
}

// The same transformations apply to a first import. Even a successful
// DDL statement must roll back if the logical payload no longer matches.
func TestFreshStructuralInstallAndRollback(t *testing.T) {
	steps := reshaped()
	path := filepath.Join(t.TempDir(), databaseFile)
	check.NoError(t, os.WriteFile(path, nil, 0600))
	db := testConnection(t, path, false)
	check.NoError(t, steps.initialize(db, fixture()))
	check.NoError(t, steps.verifyImage(path, 3, fixture()))
	bad := append(steps, migration{version: 4, read: steps.latest(), run: func(tx *sql.Tx) error {
		_, err := tx.Exec("DELETE FROM chapters")
		return err
	}})
	err := bad.upgrade(&store{db: db, path: path})
	check.ErrorIf(t, !errors.Is(err, ErrChanged), "lost chapter was accepted: %v", err)
	check.NoError(t, steps.verifyImage(path, 3, fixture()))
}

// A player can skip both rules directories and schema releases. Read the
// old unlocks in place without initializing, upgrading or replaying old saves.
func TestChapterInheritanceAcrossSchemas(t *testing.T) {
	root := t.TempDir()
	s := testStore(t, filepath.Join(root, folder(engine.Format-2)))
	steps := reshaped()
	for _, version := range []int{1, 2, 3} {
		check.NoError(t, steps[:version].upgrade(s))
		before, err := os.ReadFile(s.path)
		check.NoError(t, err)
		keys, err := steps.priorChapters(root)
		check.NoError(t, err)
		check.ErrorIf(t, !slices.Equal(keys, []string{"vault"}), "version %d lost chapters: %v", version, keys)
		after, err := os.ReadFile(s.path)
		check.NoError(t, err)
		check.ErrorIf(t, !bytes.Equal(before, after), "changed version %d on read", version)
	}
}

// Empty chapter sets are authoritative. A foreign or future database must
// block inheritance even when a perfectly readable stale JSON file exists.
func TestPriorProfileAuthority(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, folder(engine.Format-1))
	s := testStore(t, dir)
	putFiles(t, dir, map[string][]byte{"chapters.json": []byte(`["vault"]`)})
	testStore(t, filepath.Join(root, folder(engine.Format-2)))
	_, err := s.db.Exec("DELETE FROM chapters")
	check.NoError(t, err)
	keys, err := schema.priorChapters(root)
	check.NoError(t, err)
	check.ErrorIf(t, keys == nil || len(keys) != 0, "ignored empty set: %v", keys)
	for _, pragma := range []string{"PRAGMA user_version=50", "PRAGMA user_version=1; PRAGMA application_id=99"} {
		_, err = s.db.Exec(pragma)
		check.NoError(t, err)
		_, err = schema.priorChapters(root)
		check.ErrorIf(t, !errors.Is(err, ErrSchema), "accepted %s: %v", pragma, err)
	}
}

// A compatibility export must neither promote a recovery candidate into
// current.json nor discard the original database's recovery option.
func TestExportKeepsRecoveryPrivate(t *testing.T) {
	s := fresh(t)
	step(t, s, s.Run.Choices()[0])
	damage(t, s, []byte("damaged"))
	dir := filepath.Join(t.TempDir(), "transfer")
	check.NoError(t, Export(s.dir, dir))
	copy := openTest(t, dir, s.content)
	check.ErrorIf(t, copy.CanRecover() || copy.Run != nil, "promoted earlier move")
	check.ErrorIf(t, !reopen(t, s).CanRecover(), "lost original recovery")
}
