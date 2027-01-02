package session

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"modernc.org/sqlite"
	sqlite3 "modernc.org/sqlite/lib"
)

const databaseFile = "progress.sqlite3"

// A profile can be open in two windows. Let SQLite serialize brief writes,
// but don't stall the game loop waiting for a window that may be suspended.
const busyMillis = 50

// Use a file URI so punctuation in a chosen folder can't become a driver
// option. Even a writer may only open a file we have already created.
func connect(path string, readOnly bool) (*sql.DB, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	name := filepath.ToSlash(abs)
	if !strings.HasPrefix(name, "/") { // drive letter on Windows
		name = "/" + name
	}
	opts := fmt.Sprintf("mode=rw&_txlock=immediate&_synchronous=EXTRA&_busy_timeout=%d", busyMillis)
	if readOnly {
		opts = fmt.Sprintf("mode=ro&_busy_timeout=%d", busyMillis)
	}
	uri := url.URL{Scheme: "file", Path: name, RawQuery: opts}
	db, err := sql.Open("sqlite", uri.String())
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	if err = checkConnection(db, readOnly); err != nil {
		return nil, errors.Join(err, db.Close())
	}
	return db, nil
}

// All replacement connections inherit these options via the URI. Don't
// change the persistent journal mode of an unrecognized database on open.
func checkConnection(db *sql.DB, readOnly bool) error {
	var journal string
	var sync, busy int
	err := db.QueryRow("SELECT * FROM pragma_journal_mode, pragma_synchronous, pragma_busy_timeout").Scan(&journal, &sync, &busy)
	if err != nil {
		return err
	}
	if journal != "delete" || busy != busyMillis || !readOnly && sync != 3 {
		return fmt.Errorf("unexpected save settings (journal %s, sync %d, timeout %d)", journal, sync, busy)
	}
	return nil
}

// SQLite uses the low byte for the primary result code even when the
// driver reports an extended error, such as a read-only journal.
func databaseCode(err error) int {
	if e, ok := errors.AsType[*sqlite.Error](err); ok {
		return e.Code() & 255
	}
	return 0
}

// Busy reports transient SQLite contention. A changed profile needs a
// reload instead, even if the lock has since been released.
func Busy(err error) bool {
	code := databaseCode(err)
	return code == sqlite3.SQLITE_BUSY || code == sqlite3.SQLITE_LOCKED
}

// Explain gives the window a short diagnosis. Keep the original error
// for scripts, logs and deciding whether a move is safe to repeat.
func Explain(err error) string {
	if errors.Is(err, os.ErrPermission) {
		return "Check permissions on the save folder."
	}
	if errors.Is(err, ErrUncertain) {
		return ErrUncertain.Error()
	}
	if Busy(err) {
		return "Another window is using this save. Try again shortly."
	}
	switch databaseCode(err) {
	case sqlite3.SQLITE_FULL:
		return "The disk is full. Free some space and try again."
	case sqlite3.SQLITE_READONLY, sqlite3.SQLITE_PERM:
		return "The save is read-only. Check permissions on the save folder."
	case sqlite3.SQLITE_CORRUPT, sqlite3.SQLITE_NOTADB:
		return "Cannot read the save database. Keep it and restore a backup in a separate folder."
	case sqlite3.SQLITE_IOERR, sqlite3.SQLITE_CANTOPEN:
		return "Cannot access the save. Check the drive and folder permissions."
	}
	return err.Error()
}

// readTx keeps the slot, profile and any requested archives at one revision.
// Finish reading before doing any engine work or writing an export.
func readTx(db *sql.DB, read func(*sql.Tx) error) (err error) {
	tx, err := db.BeginTx(context.Background(), &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, tx.Rollback()) }()
	return read(tx)
}
