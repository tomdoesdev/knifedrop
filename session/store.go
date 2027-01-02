package session

import (
	"database/sql"
	"errors"
	"fmt"
	"reflect"
	"slices"
)

// A profile is one consistent view of the live rows. Only exports and
// upgrades need to read the unbounded collection of abandoned runs.
type profile struct {
	revision      int64
	current, last []byte
	chapters      []string
}

type archive struct {
	id           int64
	kind, source string
	data         []byte
}

type image struct {
	profile
	archives []archive
	recent   []archive
}

// Keep transaction order deterministic for backups and comparisons. Chapter
// access is a set. Neither the UI nor the engine uses insertion order.
func loadProfile(tx *sql.Tx) (p profile, err error) {
	err = tx.QueryRow("SELECT revision, checkpoint, last_run FROM slot WHERE id=1").Scan(&p.revision, &p.current, &p.last)
	if err != nil {
		return p, err
	}
	rows, err := tx.Query("SELECT key FROM chapters ORDER BY key")
	if err != nil {
		return p, err
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var key string
		if err = rows.Scan(&key); err != nil {
			return p, err
		}
		p.chapters = append(p.chapters, key)
	}
	return p, rows.Err()
}

func copies(tx *sql.Tx, query string) ([]archive, error) {
	rows, err := tx.Query(query)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var all []archive
	for rows.Next() {
		var a archive
		if err = rows.Scan(&a.id, &a.kind, &a.source, &a.data); err != nil {
			return nil, err
		}
		all = append(all, a)
	}
	return all, rows.Err()
}

const pastRuns = "SELECT id, kind, source, payload FROM archive ORDER BY id"
const previousMoves = "SELECT revision, 'recent', '', checkpoint FROM recent ORDER BY revision DESC"

func loadImage(tx *sql.Tx) (data image, err error) {
	if data.profile, err = loadProfile(tx); err != nil {
		return data, err
	}
	if data.archives, err = copies(tx, pastRuns); err != nil {
		return data, err
	}
	data.recent, err = copies(tx, previousMoves)
	return data, err
}

// seed runs only in a new, private database. No partial import is visible.
func (data image) seed(tx *sql.Tx) error {
	_, err := tx.Exec("INSERT INTO slot(id,revision,checkpoint,last_run) VALUES(1,?,?,?)", data.revision, data.current, data.last)
	if err != nil {
		return err
	}
	for _, key := range data.chapters {
		if _, err = tx.Exec("INSERT INTO chapters(key) VALUES(?)", key); err != nil {
			return err
		}
	}
	for _, a := range data.archives {
		if _, err = tx.Exec("INSERT INTO archive(id,kind,source,payload) VALUES(?,?,?,?)", a.id, a.kind, a.source, a.data); err != nil {
			return err
		}
	}
	return nil
}

// ErrChanged means the inspected run is stale, even if a second window
// restarted with the same seed and produced identical bytes.
var ErrChanged = errors.New("another window changed this profile")

// ErrUncertain requires a fresh read before the player can act again.
var ErrUncertain = errors.New("could not confirm the save. Reload before continuing")

type store struct {
	db   *sql.DB
	path string
}

func (s *store) Close() error { return s.db.Close() }

func (s *store) read() (p profile, err error) {
	err = inspect(s.db, func(tx *sql.Tx) error {
		var e error
		p, e = loadProfile(tx)
		return e
	})
	return p, err
}

// A replacement archives the inspected slot. Ordinary decisions keep
// only two older states, and finishing clears them to prevent undoing a loss.
type change struct {
	current, record     []byte
	unlock, replacement string
}

func (c change) result(p profile) profile {
	p.current = c.current
	p.revision++
	if c.record != nil {
		p.last = c.record
	}
	if c.unlock != "" && !slices.Contains(p.chapters, c.unlock) {
		p.chapters = append(slices.Clone(p.chapters), c.unlock)
		slices.Sort(p.chapters)
	}
	return p
}

func (c change) retain(tx *sql.Tx, old profile) error {
	if c.replacement != "" && old.current != nil {
		_, err := tx.Exec("INSERT INTO archive(kind,source,payload) VALUES(?, '', ?)", c.replacement, old.current)
		if err != nil {
			return err
		}
	}
	if c.replacement != "" || c.record != nil {
		_, err := tx.Exec("DELETE FROM recent")
		return err
	}
	if _, err := tx.Exec("INSERT INTO recent VALUES(?,?)", old.revision, old.current); err != nil {
		return err
	}
	_, err := tx.Exec("DELETE FROM recent WHERE revision < ?", old.revision-1)
	return err
}

func (c change) apply(tx *sql.Tx, old profile) error {
	result, err := tx.Exec(`UPDATE slot SET revision=revision+1, checkpoint=?, last_run=coalesce(?,last_run)
 WHERE id=1 AND revision=? AND checkpoint IS ?`, c.current, c.record, old.revision, old.current)
	if err != nil {
		return err
	}
	count, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if count != 1 {
		return ErrChanged
	}
	if c.unlock != "" {
		if _, err = tx.Exec("INSERT INTO chapters(key) VALUES(?) ON CONFLICT(key) DO NOTHING", c.unlock); err != nil {
			return err
		}
	}
	return c.retain(tx, old)
}

// write is the only way to advance an initialized profile. A failed commit
// may have succeeded on disk. Resolve that uncertainty without replaying.
func (s *store) write(old profile, c change) (profile, error) {
	tx, err := s.db.Begin()
	if err != nil {
		return old, err
	}
	defer func() { _ = tx.Rollback() }()
	if err = currentSchema(tx); err != nil {
		return old, err
	}
	if err = c.apply(tx, old); err != nil {
		return old, err
	}
	next := c.result(old)
	if err = tx.Commit(); err != nil {
		return s.reconcile(old, next, err)
	}
	return next, nil
}

// Never trust a connection that failed to acknowledge a commit.
func (s *store) reconcile(old, next profile, cause error) (profile, error) {
	db, err := connect(s.path, true)
	if err != nil {
		return old, errors.Join(ErrUncertain, cause, err)
	}
	reader := store{db: db}
	actual, err := reader.read()
	if err = errors.Join(err, db.Close()); err != nil {
		return old, errors.Join(ErrUncertain, cause, err)
	}
	switch {
	case actual.same(next):
		return actual, nil
	case actual.same(old):
		return old, fmt.Errorf("save failed: %w", cause)
	default:
		return old, ErrChanged
	}
}

func (p profile) same(q profile) bool {
	// An empty, damaged checkpoint must never compare equal to a missing one.
	return reflect.DeepEqual(p, q)
}
