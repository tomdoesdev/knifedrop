package session

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"knifedrop/internal/checkpoint"
)

// Serialize first installation with older game versions while we inspect
// their files. All subsequent arbitration is SQLite's responsibility.
func openStore(dir string, seed func() (image, error)) (*store, error) {
	if err := os.MkdirAll(dir, 0700); err != nil {
		return nil, err
	}
	path := filepath.Join(dir, databaseFile)
	_, err := os.Lstat(path)
	if errors.Is(err, os.ErrNotExist) {
		err = checkpoint.Exclusive(filepath.Join(dir, "session"), func() error { return bootstrap(path, seed) })
	}
	if err != nil {
		return nil, err
	}
	db, err := connect(path, false)
	if err != nil {
		return nil, err
	}
	s := &store{db: db, path: path}
	if err = schema.upgrade(s); err != nil {
		return nil, errors.Join(err, s.Close())
	}
	return s, nil
}

// A name left by an interrupted installation is never a live profile.
// Linking the finished file also refuses to replace an unexpected winner.
func bootstrap(path string, seed func() (image, error)) error {
	if _, err := os.Lstat(path); !errors.Is(err, os.ErrNotExist) {
		return err
	}
	data, err := seed()
	if err != nil {
		return err
	}
	f, err := os.CreateTemp(filepath.Dir(path), ".install-*")
	if err != nil {
		return err
	}
	defer func() { _ = os.Remove(f.Name()) }()
	if err = f.Close(); err != nil {
		return err
	}
	if err = createDatabase(f.Name(), data); err != nil {
		return err
	}
	return os.Link(f.Name(), path)
}

func createDatabase(path string, data image) error {
	db, err := connect(path, false)
	if err != nil {
		return err
	}
	if err = errors.Join(schema.initialize(db, data), db.Close()); err != nil {
		return err
	}
	return schema.verifyImage(path, len(schema), data)
}

// Export writes a legacy-compatible interchange copy to a new directory.
// It never upgrades a profile or includes the private recovery history.
func Export(dir, destination string) error {
	db, err := connect(filepath.Join(dir, databaseFile), true)
	if err != nil {
		return err
	}
	var data image
	err = inspect(db, func(tx *sql.Tx) error {
		var e error
		data, e = schema.latest().interchange(tx)
		return e
	})
	if err = errors.Join(err, db.Close()); err != nil {
		return err
	}
	return data.export(destination)
}

// No archived name supplied by a legacy file becomes an output path.
// Chapter-only exports are valid, even before a fresh run has started.
func (data image) export(dir string) error {
	chapters := data.chapters
	if chapters == nil {
		chapters = []string{}
	}
	profile, err := json.Marshal(chapters)
	if err != nil {
		return err
	}
	files := map[string][]byte{"current.json": data.current, "last-run.json": data.last, "chapters.json": profile}
	for _, a := range data.archives {
		files[fmt.Sprintf("previous-%d.json", a.id)] = a.data
	}
	return publishExport(dir, files)
}

// Publish a complete directory in one rename. A failed write must not
// leave an apparent rollback copy containing only part of the profile.
func publishExport(dir string, files map[string][]byte) error {
	dir = filepath.Clean(dir)
	if _, err := os.Lstat(dir); !errors.Is(err, os.ErrNotExist) {
		if err == nil {
			return fmt.Errorf("%s: %w", dir, os.ErrExist)
		}
		return err
	}
	parent := filepath.Dir(dir)
	if err := os.MkdirAll(parent, 0700); err != nil {
		return err
	}
	tmp, err := os.MkdirTemp(parent, ".export-*")
	if err != nil {
		return err
	}
	defer func() { _ = os.RemoveAll(tmp) }()
	if err = writeExport(tmp, files); err != nil {
		return err
	}
	return os.Rename(tmp, dir)
}

func writeExport(dir string, files map[string][]byte) error {
	for name, b := range files {
		if b != nil {
			if err := os.WriteFile(filepath.Join(dir, name), b, 0600); err != nil {
				return err
			}
		}
	}
	return nil
}
