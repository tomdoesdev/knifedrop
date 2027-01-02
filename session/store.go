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

// Each released schema supplies queries with the same logical column
// order. Only migrations and old chapter directories need older readers.
type readQueries struct {
	slot, chapters, archives, recent string
}

var readsV1 = readQueries{
	slot:     "SELECT revision, checkpoint, last_run FROM slot WHERE id=1",
	chapters: "SELECT key FROM chapters ORDER BY key",
	archives: "SELECT id, kind, source, payload FROM archive ORDER BY id",
	recent:   "SELECT revision, 'recent', '', checkpoint FROM recent ORDER BY revision DESC",
}

// Stable ordering makes an exact comparison possible across table layouts.
func (q readQueries) profile(tx *sql.Tx) (p profile, err error) {
	err = tx.QueryRow(q.slot).Scan(&p.revision, &p.current, &p.last)
	if err != nil {
		return p, err
	}
	p.chapters, err = q.keys(tx)
	return p, err
}

// Chapter inheritance needs no access to the old checkpoint or recording.
func (q readQueries) keys(tx *sql.Tx) ([]string, error) {
	rows, err := tx.Query(q.chapters)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var keys []string
	for rows.Next() {
		var key string
		if err = rows.Scan(&key); err != nil {
			return nil, err
		}
		if key == "" {
			return nil, errors.New("invalid chapter profile")
		}
		keys = append(keys, key)
	}
	return keys, rows.Err()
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

// JSON interchange contains the profile and archived runs. Reading live
// recovery history is reserved for a full image or explicit recovery.
func (q readQueries) interchange(tx *sql.Tx) (data image, err error) {
	if data.profile, err = q.profile(tx); err != nil {
		return data, err
	}
	data.archives, err = copies(tx, q.archives)
	return data, err
}

func (q readQueries) image(tx *sql.Tx) (data image, err error) {
	if data, err = q.interchange(tx); err != nil {
		return data, err
	}
	data.recent, err = copies(tx, q.recent)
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
		p, e = schema.latest().profile(tx)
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
