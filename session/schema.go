package session

import (
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
)

// Storage evolves independently of engine.Format. Never renumber a
// released step. Installations that skip releases run every missing step.
const applicationID = 0x4b445250 // KDRP

type migration struct {
	version int
	run     func(*sql.Tx) error
}
type migrations []migration

var schema = migrations{{1, firstSchema}}

// Only the engine interprets the payloads. STRICT keeps a malformed
// checkpoint distinct from a missing one, even for an empty legacy file.
func firstSchema(tx *sql.Tx) error {
	_, err := tx.Exec(`
 CREATE TABLE slot (
  id INTEGER PRIMARY KEY CHECK(id=1),
  revision INTEGER NOT NULL CHECK(revision>=0),
  checkpoint BLOB, last_run BLOB
 ) STRICT;
 CREATE TABLE chapters(key TEXT PRIMARY KEY) STRICT;
 CREATE TABLE archive(
  id INTEGER PRIMARY KEY, kind TEXT NOT NULL, source TEXT NOT NULL, payload BLOB NOT NULL
 ) STRICT;
 CREATE TABLE recent(revision INTEGER PRIMARY KEY, checkpoint BLOB NOT NULL) STRICT;`)
	return err
}

var ErrSchema = errors.New("unrecognized or unsupported save database")

// Check inside the transaction. Another build may have upgraded this
// profile since the window opened.
func version(tx *sql.Tx) (int, error) {
	var id, v int
	if err := tx.QueryRow("SELECT * FROM pragma_application_id, pragma_user_version").Scan(&id, &v); err != nil {
		return 0, err
	}
	if id != applicationID || v < 1 {
		return 0, ErrSchema
	}
	return v, nil
}

func currentSchema(tx *sql.Tx) error {
	v, err := version(tx)
	if err != nil {
		return err
	}
	if v != len(schema) {
		return fmt.Errorf("%w (schema %d, expected %d)", ErrSchema, v, len(schema))
	}
	return nil
}

func inspect(db *sql.DB, read func(*sql.Tx) error) error {
	return readTx(db, func(tx *sql.Tx) error {
		if err := currentSchema(tx); err != nil {
			return err
		}
		return read(tx)
	})
}

func (steps migrations) apply(tx *sql.Tx, from int) error {
	for i, step := range steps[from:] {
		if step.version != from+i+1 {
			return fmt.Errorf("missing migration %d", from+i+1)
		}
		if err := step.apply(tx); err != nil {
			return err
		}
	}
	return nil
}

// A step and its version number always commit or roll back together.
func (step migration) apply(tx *sql.Tx) error {
	if err := step.run(tx); err != nil {
		return fmt.Errorf("migration %d: %w", step.version, err)
	}
	_, err := tx.Exec(fmt.Sprintf("PRAGMA user_version=%d", step.version))
	return err
}

// Initialize only a fresh, private staging file, never a file selected
// because the database already in the player's folder failed to open.
func (steps migrations) initialize(db *sql.DB, data image) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err = tx.Exec(fmt.Sprintf("PRAGMA application_id=%d", applicationID)); err != nil {
		return err
	}
	if err = steps.apply(tx, 0); err != nil {
		return err
	}
	if err = data.seed(tx); err != nil {
		return err
	}
	return tx.Commit()
}

// Integrity and payload comparisons run only at import or upgrade. An
// ordinary Continue should never have to read the whole archive.
func verified(path string) (v int, data image, err error) {
	db, err := connect(path, true)
	if err != nil {
		return 0, data, err
	}
	err = readTx(db, func(tx *sql.Tx) error {
		var result string
		if e := tx.QueryRow("PRAGMA integrity_check").Scan(&result); e != nil {
			return e
		}
		if result != "ok" {
			return fmt.Errorf("database integrity check: %s", result)
		}
		var e error
		if v, e = version(tx); e != nil {
			return e
		}
		data, e = loadImage(tx)
		return e
	})
	return v, data, errors.Join(err, db.Close())
}

func verifyImage(path string, target int, want image) error {
	v, got, err := verified(path)
	if err != nil {
		return err
	}
	if v != target || !reflect.DeepEqual(got, want) {
		return errors.New("database verification failed")
	}
	return nil
}

// VACUUM INTO takes a consistent snapshot even if another window is active.
// Only verified snapshots get a rollback name. A crash during the copy
// leaves a staging file rather than a misleading partial backup.
func backup(db *sql.DB, dir string) (int, image, error) {
	f, err := os.CreateTemp(dir, ".backup-*")
	if err != nil {
		return 0, image{}, err
	}
	defer func() { _ = os.Remove(f.Name()) }()
	if err = f.Close(); err != nil {
		return 0, image{}, err
	}
	if _, err = db.Exec("VACUUM INTO ?", f.Name()); err != nil {
		return 0, image{}, err
	}
	v, data, err := verified(f.Name())
	if err != nil {
		return 0, image{}, err
	}
	name := fmt.Sprintf("before-upgrade-v%d-r%d-%s.sqlite3", v, data.revision, strings.TrimPrefix(filepath.Base(f.Name()), ".backup-"))
	return v, data, os.Link(f.Name(), filepath.Join(dir, name))
}

// Check the live tables once on open without reading historical payloads.
// A damaged installation must fail before the game offers New or Continue.
func installedVersion(tx *sql.Tx) (int, error) {
	v, err := version(tx)
	if err != nil || v != 1 {
		return v, err
	}
	var tables int
	err = tx.QueryRow(`SELECT count(*) FROM sqlite_schema WHERE type='table'
 AND name IN ('slot','chapters','archive','recent')`).Scan(&tables)
	if err != nil {
		return 0, err
	}
	if tables != 4 {
		return 0, fmt.Errorf("%w: missing progress tables", ErrSchema)
	}
	var id int
	if err = tx.QueryRow("SELECT id FROM slot WHERE id=1").Scan(&id); errors.Is(err, sql.ErrNoRows) {
		return 0, fmt.Errorf("%w: missing save slot", ErrSchema)
	}
	return v, err
}

// No migration runs until a verified copy of that exact revision exists.
func (steps migrations) upgrade(s *store) error {
	var v int
	err := readTx(s.db, func(tx *sql.Tx) error {
		var e error
		v, e = installedVersion(tx)
		return e
	})
	if err != nil || v == len(steps) {
		return err
	}
	if v > len(steps) {
		return fmt.Errorf("%w: schema %d needs a newer game", ErrSchema, v)
	}
	from, before, err := backup(s.db, filepath.Dir(s.path))
	if err != nil {
		return err
	}
	return steps.install(s, from, before)
}

// Opening a profile can wait longer than one frame for a competing upgrade.
// Bound the wait to ten driver timeouts and never retry a migration step.
func beginUpgrade(db *sql.DB) (*sql.Tx, error) {
	for range 9 {
		tx, err := db.Begin()
		if !Busy(err) {
			return tx, err
		}
	}
	return db.Begin()
}

// Recheck under the write lock. Another upgrader may already have won.
// A newer decision after our backup requires a fresh snapshot on reopen.
func (steps migrations) install(s *store, from int, before image) error {
	tx, err := beginUpgrade(s.db)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	v, err := version(tx)
	if err != nil || v == len(steps) {
		return err
	}
	if v != from || v > len(steps) {
		return ErrSchema
	}
	if err = steps.upgradeRows(tx, from, before); err != nil {
		return err
	}
	if err = tx.Commit(); err != nil {
		return err
	}
	return verifyImage(s.path, len(steps), before)
}

// Migrations may reshape the tables but must preserve the game payloads.
func (steps migrations) upgradeRows(tx *sql.Tx, from int, before image) error {
	if err := unchanged(tx, before); err != nil {
		return err
	}
	if err := steps.apply(tx, from); err != nil {
		return err
	}
	return unchanged(tx, before)
}

func unchanged(tx *sql.Tx, before image) error {
	after, err := loadImage(tx)
	if err != nil {
		return err
	}
	if !reflect.DeepEqual(before, after) {
		return ErrChanged
	}
	return nil
}
