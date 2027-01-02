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
	read    readQueries
}
type migrations []migration

var schema = migrations{{version: 1, run: firstSchema, read: readsV1}}

func (steps migrations) latest() readQueries { return steps[len(steps)-1].read }

// Select the reader inside the same transaction as the data. Old layouts
// are only allowed for verification and read-only chapter inheritance.
func (steps migrations) source(tx *sql.Tx) (migration, error) {
	v, err := version(tx)
	if err != nil {
		return migration{}, err
	}
	if v > len(steps) {
		return migration{}, fmt.Errorf("%w: schema %d needs a newer game", ErrSchema, v)
	}
	step := steps[v-1]
	if step.version != v {
		return migration{}, fmt.Errorf("%w: missing migration %d", ErrSchema, v)
	}
	return step, nil
}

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
	// Seed in the original layout so fresh installs and upgraded profiles
	// pass through exactly the same data transformations.
	if err = steps[:1].apply(tx, 0); err != nil {
		return err
	}
	if err = data.seed(tx); err != nil {
		return err
	}
	if err = steps.apply(tx, 1); err != nil {
		return err
	}
	return tx.Commit()
}

// Integrity and payload comparisons run only at import or upgrade. An
// ordinary Continue should never have to read the whole archive.
func (steps migrations) verified(path string) (v int, data image, err error) {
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
		source, e := steps.source(tx)
		if e != nil {
			return e
		}
		v = source.version
		data, e = source.read.image(tx)
		return e
	})
	return v, data, errors.Join(err, db.Close())
}

func (steps migrations) verifyImage(path string, target int, want image) error {
	v, got, err := steps.verified(path)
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
func (steps migrations) backup(db *sql.DB, dir string) (int, image, error) {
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
	v, data, err := steps.verified(f.Name())
	if err != nil {
		return 0, image{}, err
	}
	name := fmt.Sprintf("before-upgrade-v%d-r%d-%s.sqlite3", v, data.revision, strings.TrimPrefix(filepath.Base(f.Name()), ".backup-"))
	return v, data, os.Link(f.Name(), filepath.Join(dir, name))
}

// Validate the layout without loading the archive on every Continue.
// The slot must exist. Other tables may be empty, but must be readable.
func (steps migrations) installedVersion(tx *sql.Tx) (int, error) {
	source, err := steps.source(tx)
	if err != nil {
		return 0, err
	}
	q := source.read
	var present int
	if err = tx.QueryRow("SELECT EXISTS (" + q.slot + ")").Scan(&present); err != nil || present == 0 {
		return 0, errors.Join(ErrSchema, err)
	}
	for _, query := range []string{q.chapters, q.archives, q.recent} {
		if err = tx.QueryRow(query + " LIMIT 0").Scan(); !errors.Is(err, sql.ErrNoRows) {
			return 0, errors.Join(ErrSchema, err)
		}
	}
	return source.version, nil
}

// No migration runs until a verified copy of that exact revision exists.
func (steps migrations) upgrade(s *store) error {
	var v int
	err := readTx(s.db, func(tx *sql.Tx) error {
		var e error
		v, e = steps.installedVersion(tx)
		return e
	})
	if err != nil || v == len(steps) {
		return err
	}
	from, before, err := steps.backup(s.db, filepath.Dir(s.path))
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
	return steps.verifyImage(s.path, len(steps), before)
}

// Migrations may reshape the tables but must preserve the game payloads.
func (steps migrations) upgradeRows(tx *sql.Tx, from int, before image) error {
	if err := steps[from-1].read.unchanged(tx, before); err != nil {
		return err
	}
	if err := steps.apply(tx, from); err != nil {
		return err
	}
	return steps.latest().unchanged(tx, before)
}

func (q readQueries) unchanged(tx *sql.Tx, before image) error {
	after, err := q.image(tx)
	if err != nil {
		return err
	}
	if !reflect.DeepEqual(before, after) {
		return ErrChanged
	}
	return nil
}
