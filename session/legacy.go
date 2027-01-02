package session

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"knifedrop/engine"
	"knifedrop/internal/checkpoint"
)

// legacy exists only during first installation. Read every file before
// publishing a database, without completing or dropping the old journal.
type legacy struct {
	dir               string
	content           *engine.Content
	data              image
	warning, unlocked string
}

func (l *legacy) load() (image, error) {
	var err error
	l.data.chapters, err = chapterKeys(l.dir)
	if err != nil {
		return image{}, err
	}
	l.data.current, err = optional(filepath.Join(l.dir, "current.json"))
	if err != nil {
		return image{}, err
	}
	if err = l.archives(); err != nil {
		return image{}, err
	}
	if err = l.recording(); err != nil {
		return image{}, err
	}
	if err = l.pending(); err != nil {
		return image{}, err
	}
	err = l.finish()
	return l.data, err
}

// Archive IDs are assigned in the stable order returned by ReadDir.
// A directory matching a file name is an error, never an absent backup.
func (l *legacy) archives() error {
	entries, err := os.ReadDir(l.dir)
	if err != nil {
		return err
	}
	for _, entry := range entries {
		name := entry.Name()
		if !strings.HasPrefix(name, "previous-") || !strings.HasSuffix(name, ".json") {
			continue
		}
		b, err := os.ReadFile(filepath.Join(l.dir, name))
		if err != nil {
			return err
		}
		l.keep("previous", name, b)
	}
	return nil
}

func (l *legacy) keep(kind, name string, b []byte) {
	id := int64(len(l.data.archives) + 1)
	l.data.archives = append(l.data.archives, archive{id, kind, name, b})
}

func (l *legacy) recording() error {
	b, err := optional(filepath.Join(l.dir, "last-run.json"))
	if err != nil || b == nil {
		return err
	}
	record, _, err := engine.Recorded(b)
	if err != nil || record.Start.Class == "" {
		l.keep("damaged", "last-run.json", b)
		l.warning = "The last recording was damaged. A copy is in the archive."
		return nil
	}
	l.data.last = b
	return nil
}

// A verified pending snapshot can replace a missing or damaged parent.
// Never displace unrelated progress that another Core can still understand.
func (l *legacy) pending() error {
	b, err := optional(filepath.Join(l.dir, "pending.json"))
	if err != nil || b == nil {
		return err
	}
	var j journal
	if json.Unmarshal(b, &j) != nil || !l.intact(j.Next) || !l.follows(j) {
		l.keep("rejected", "pending.json", b)
		l.warning = "A recorded move did not match this save. A copy is in the archive."
		return nil
	}
	l.data.current = j.Next
	return nil
}

func (l *legacy) intact(data []byte) bool {
	_, err := l.content.Restore(data)
	return err == nil || errors.Is(err, engine.ErrOther)
}

func (l *legacy) follows(j journal) bool {
	current := l.data.current
	if current == nil {
		return true
	}
	if !l.intact(current) {
		l.keep("damaged", "current.json", current)
		l.warning = "Recovered the recorded move. The damaged save is in the archive."
		return true
	}
	return matches(j, current) == nil
}

// A crash may have interrupted the final recording or chapter unlock.
// Derive them once from the compatible winning checkpoint. Unknown Core
// editions must wait for their own engine before awarding any progress.
func (l *legacy) finish() error {
	r, err := l.content.Restore(l.data.current)
	if err != nil || !r.Finished() {
		return nil
	}
	c, err := completion(l.data.profile, r, l.content)
	if err != nil {
		return err
	}
	l.data.last = c.record
	if c.unlock != "" {
		l.data.chapters = c.result(l.data.profile).chapters
		l.unlocked = l.content.Chapter(c.unlock)
	}
	return nil
}

func completion(p profile, r *engine.Run, content *engine.Content) (change, error) {
	b, err := json.Marshal(r.Recording())
	if err != nil {
		return change{}, err
	}
	c := change{current: p.current, record: b, unlock: p.earned(content, r.Unlock())}
	return c, nil
}

func (p profile) earned(content *engine.Content, key string) string {
	if key == "" || key == content.First(0).Chapter || slices.Contains(p.chapters, key) {
		return ""
	}
	return key
}

// Preserve an explicit empty chapter list. Only the default folder may
// inherit anything and an earlier database takes precedence over old JSON.
func chapterKeys(dir string) ([]string, error) {
	keys, err := legacyKeys(dir)
	if err == nil && keys == nil && dir == Home() {
		keys, err = schema.priorChapters(filepath.Dir(dir))
	}
	// Once the source has been selected, match the empty set returned by SQL.
	if len(keys) == 0 {
		keys = nil
	}
	return keys, err
}

// A missing profile yields nil. A deliberate empty set stops inheritance.
func legacyKeys(dir string) ([]string, error) {
	b, err := optional(filepath.Join(dir, "chapters.json"))
	if err != nil || b == nil {
		return nil, err
	}
	var keys []string
	if json.Unmarshal(b, &keys) != nil || keys == nil || slices.Contains(keys, "") {
		return nil, errors.New("invalid chapter profile")
	}
	slices.Sort(keys)
	return slices.Compact(keys), nil
}

// An earlier database is authoritative, even if it has no unlocks. Refuse
// unknown formats and never migrate another rules directory on read.
func (steps migrations) earlierChapters(dir string) ([]string, error) {
	path := filepath.Join(dir, databaseFile)
	if _, err := os.Lstat(path); errors.Is(err, os.ErrNotExist) {
		return legacyKeys(dir)
	}
	db, err := connect(path, true)
	if err != nil {
		return nil, fmt.Errorf("read older profile: %w", err)
	}
	var keys []string
	err = readTx(db, func(tx *sql.Tx) error {
		source, e := steps.source(tx)
		if e != nil {
			return e
		}
		keys, e = source.read.keys(tx)
		return e
	})
	if err = errors.Join(err, db.Close()); err != nil {
		return nil, err
	}
	if keys == nil {
		keys = []string{}
	}
	return keys, nil
}

// Missing bytes and an empty file are distinct revisions.
func optional(path string) ([]byte, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	return data, err
}

type journal struct {
	Base string
	Next json.RawMessage
}

func matches(j journal, current []byte) error {
	rev := checkpoint.Revision(current)
	if rev != j.Base && rev != checkpoint.Revision(j.Next) {
		return checkpoint.ErrChanged
	}
	return nil
}

// A player may have carried an unlock through a version without ever writing
// a profile there. Take the newest available profile and leave old runs alone.
func (steps migrations) priorChapters(saves string) ([]string, error) {
	for version := engine.Format - 1; version >= oldest; version-- {
		keys, err := steps.earlierChapters(filepath.Join(saves, folder(version)))
		if keys != nil || err != nil {
			return keys, err
		}
	}
	return nil, nil
}
