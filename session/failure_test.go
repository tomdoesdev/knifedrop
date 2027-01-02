package session

import (
	"bytes"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	sqlite3 "modernc.org/sqlite/lib"

	"knifedrop/internal/check"
)

// Force a real SQLITE_FULL without filling the machine's volume. The
// connection must be usable for another move after SQLite rolls back.
func TestFullDatabase(t *testing.T) {
	s := testStore(t, t.TempDir())
	var pages int
	check.NoError(t, s.db.QueryRow("PRAGMA page_count").Scan(&pages))
	_, err := s.db.Exec(fmt.Sprintf("PRAGMA max_page_count=%d", pages))
	check.NoError(t, err)
	c := winChange()
	c.current = bytes.Repeat([]byte("x"), 256*1024)
	_, err = s.write(fixture().profile, c)
	check.FatalIf(t, databaseCode(err) != sqlite3.SQLITE_FULL, "expected SQLITE_FULL: %v", err)
	check.NoError(t, schema.verifyImage(s.path, 1, fixture()))
	_, err = s.write(fixture().profile, winChange())
	check.NoError(t, err)
}

// A reader can allow BEGIN IMMEDIATE and all writes, then prevent COMMIT.
// Confirm the old revision through a fresh connection before retrying.
func TestBusyCommit(t *testing.T) {
	s := testStore(t, t.TempDir())
	reader := testConnection(t, s.path, true)
	old := fixture().profile
	check.NoError(t, readTx(reader, func(tx *sql.Tx) error {
		_, err := schema.latest().profile(tx)
		check.NoError(t, err)
		got, err := s.write(old, winChange())
		check.ErrorIf(t, !Busy(err) || errors.Is(err, ErrUncertain) || !got.same(old), "failed rollback: %v", err)
		return nil
	}))
	check.NoError(t, schema.verifyImage(s.path, 1, fixture()))
	_, err := s.write(old, winChange())
	check.NoError(t, err)
	check.NoError(t, schema.verifyImage(s.path, 1, committed("win")))
}

// A rejected write is safe to repeat. An inaccessible read-back after
// a lost acknowledgement must instead require a reload.
func TestFailedConfirmation(t *testing.T) {
	s := testStore(t, t.TempDir())
	ro := store{db: testConnection(t, s.path, true), path: s.path}
	old := fixture().profile
	_, err := ro.write(old, winChange())
	check.FatalIf(t, databaseCode(err) != sqlite3.SQLITE_READONLY, "expected SQLITE_READONLY: %v", err)
	check.NoError(t, schema.verifyImage(s.path, 1, fixture()))
	ro.path = filepath.Join(t.TempDir(), databaseFile)
	_, err = ro.reconcile(old, winChange().result(old), os.ErrPermission)
	check.ErrorIf(t, !errors.Is(err, ErrUncertain), "unconfirmed move is retryable: %v", err)
}

// Never rebuild a broken or foreign database from leftover JSON.
func TestIncompleteDatabase(t *testing.T) {
	for _, query := range []string{"DROP TABLE recent", "DROP TABLE archive", "DELETE FROM slot", "PRAGMA application_id=99", "PRAGMA user_version=123"} {
		dir := t.TempDir()
		s := testStore(t, dir)
		_, err := s.db.Exec(query)
		check.NoError(t, err)
		check.NoError(t, s.Close())
		before, err := os.ReadFile(s.path)
		check.NoError(t, err)
		_, err = openStore(dir, nil)
		check.ErrorIf(t, !errors.Is(err, ErrSchema), "accepted %s: %v", query, err)
		after, err := os.ReadFile(s.path)
		check.NoError(t, err)
		check.ErrorIf(t, !bytes.Equal(before, after), "rewrote database after %s", query)
	}
}
