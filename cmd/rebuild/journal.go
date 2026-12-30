package main

import (
	"encoding/json"
	"errors"
	"knifedrop/engine"
	"os"
	"path/filepath"
)

// journal owns a private slot. All rules, including what can resume, live
// in the engine. A finished checkpoint is a summary, never a live Continue.
type journal struct {
	dir     string
	saved   *engine.Run
	warning string
}

func openJournal(dir string, content *engine.Content) (journal, error) {
	j := journal{dir: dir}
	if err := os.MkdirAll(dir, 0700); err != nil {
		return j, err
	}
	b, err := os.ReadFile(filepath.Join(dir, "current.json"))
	if errors.Is(err, os.ErrNotExist) {
		return j, nil
	}
	if err != nil {
		return j, err
	}
	r, err := content.Restore(b)
	if err != nil {
		j.warning = "Different or damaged save. Starting fresh will keep a backup."
		return j, nil
	}
	j.remember(r)
	return j, nil
}
func (j *journal) remember(r *engine.Run) {
	j.saved = r
	if r.Finished() {
		j.saved = nil
	}
}

// A recording and the snapshot of its last decision live in one atomic
// file. Archive the previous slot before the first save of a new run.
func (j *journal) store(r *engine.Run, fresh bool) error {
	path := filepath.Join(j.dir, "current.json")
	if fresh {
		if err := archive(path); err != nil {
			return err
		}
	}
	b, err := r.Save()
	if err != nil {
		return err
	}
	if err := replace(path, b); err != nil {
		return err
	}
	j.warning = ""
	j.remember(r)
	return j.writeResult(r)
}
func (j *journal) writeResult(r *engine.Run) error {
	if r.Finished() {
		data, err := json.MarshalIndent(r.Recording(), "", "  ")
		if err != nil {
			return err
		}
		return replace(filepath.Join(j.dir, "last-run.json"), data)
	}
	return nil
}

func archive(path string) error {
	b, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	f, err := os.CreateTemp(filepath.Dir(path), "previous-*.json")
	if err != nil {
		return err
	}
	_, err = f.Write(b)
	return errors.Join(err, f.Close())
}
func replace(path string, b []byte) error {
	f, err := os.CreateTemp(filepath.Dir(path), ".saving-*")
	if err != nil {
		return err
	}
	defer func() { _ = os.Remove(f.Name()) }() // best effort if the rename fails
	_, err = f.Write(b)
	if err = errors.Join(err, f.Sync(), f.Close()); err != nil {
		return err
	}
	return os.Rename(f.Name(), path)
}
