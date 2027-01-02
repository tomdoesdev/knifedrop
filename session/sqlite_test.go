package session

import (
	"database/sql"
	"os"
	"path/filepath"
	"testing"
	"time"

	"knifedrop/internal/check"
)

// Use a real file so both the OS locks and connection settings are exercised.
func testConnection(t *testing.T, path string, ro bool) *sql.DB {
	t.Helper()
	db, err := connect(path, ro)
	check.NoError(t, err)
	t.Cleanup(func() { check.NoError(t, db.Close()) })
	return db
}

func TestConnection(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "saves #1% & café")
	check.NoError(t, os.Mkdir(dir, 0700))
	path := filepath.Join(dir, databaseFile)
	_, err := connect(path, false)
	check.FatalIf(t, err == nil, "created a missing profile")
	check.NoError(t, os.WriteFile(path, nil, 0600))
	a, b := testConnection(t, path, false), testConnection(t, path, false)
	_, err = a.Exec("CREATE TABLE sample(n INTEGER)")
	check.NoError(t, err)
	first, err := a.Begin()
	check.NoError(t, err)
	defer func() { _ = first.Rollback() }()
	start := time.Now()
	_, err = b.Begin()
	check.FatalIf(t, !Busy(err) || time.Since(start) > time.Second, "expected bounded write contention, got %v", err)
	check.NoError(t, first.Rollback())
	_, err = b.Exec("INSERT INTO sample VALUES (1)")
	check.NoError(t, err)
	ro := testConnection(t, path, true)
	_, err = ro.Exec("DELETE FROM sample")
	check.ErrorIf(t, err == nil, "export could modify a save")
	check.NoError(t, readTx(ro, func(tx *sql.Tx) error {
		var n int
		return tx.QueryRow("SELECT n FROM sample").Scan(&n)
	}))
}
