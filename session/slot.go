// Package session owns durable player progress. Trials and replay never open it.
package session

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"

	"knifedrop/engine"
	"knifedrop/internal/checkpoint"
)

// DefaultDir is shared by both clients. A new rules version starts with
// an independent journal so older runs and their recordings stay intact.
var DefaultDir = filepath.Join("runs", folder(engine.Format))

// The first version with chapters to unlock.
const oldest = 4

func folder(version int) string { return fmt.Sprintf("core-v%d", version) }

type Slot struct {
	dir               string
	content           *engine.Content
	previous          []byte
	pending           []byte
	chapters          []string
	Run               *engine.Run
	Warning, Unlocked string
}

func (s *Slot) path(file string) string           { return filepath.Join(s.dir, file) }
func (s *Slot) lock(apply func() error) error     { return checkpoint.Exclusive(s.path("session"), apply) }
func (s *Slot) Dirty() bool                       { return s.pending != nil }
func (s *Slot) Starts(seed uint64) []engine.Start { return s.content.Starts(seed, s.chapters) }

// Open completes any interrupted publication before exposing a Continue.
// A failed read never grants permission to discard or archive an unknown file.
func Open(dir string, content *engine.Content) (*Slot, error) {
	if err := os.MkdirAll(dir, 0700); err != nil {
		return nil, err
	}
	s := &Slot{dir: dir, content: content}
	if err := s.lock(s.read); err != nil {
		return nil, err
	}
	return s, nil
}
func (s *Slot) read() error {
	var err error
	s.previous, err = optional(s.path("current.json"))
	if err != nil {
		return err
	}
	if err = s.profile(); err != nil {
		return err
	}
	if err = s.recover(); err != nil {
		return err
	}
	if s.previous == nil {
		return nil
	}
	s.Run, err = s.content.Restore(s.previous)
	if err != nil {
		s.Warning = "Different or damaged save. Starting fresh will keep a backup."
		return nil
	}
	return s.finish() // a win may have waited for the Core that it belongs to
}

// Missing bytes and an empty file are distinct revisions.
func optional(path string) ([]byte, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	return data, err
}

// Starting over archives only the exact checkpoint the title inspected.
func (s *Slot) Start(start engine.Start) error {
	if !slices.Contains(s.Starts(start.Seed), start) {
		return errors.New("locked chapter or class")
	}
	r, err := s.content.New(start)
	if err != nil {
		return err
	}
	data, err := r.Save()
	if err != nil {
		return err
	}
	return s.lock(func() error { return s.start(r, data) })
}
func (s *Slot) start(r *engine.Run, data []byte) error {
	if err := s.current(); err != nil {
		return err
	}
	if err := s.archive(); err != nil {
		return err
	}
	revision := checkpoint.Revision(s.previous)
	if err := checkpoint.Update(s.path("current.json"), &revision, data); err != nil {
		return err
	}
	s.Run, s.previous, s.Warning, s.Unlocked = r, data, "", ""
	return nil
}

func (s *Slot) archive() error {
	if s.previous == nil {
		return nil
	}
	return s.backup(s.previous)
}

func (s *Slot) backup(data []byte) error {
	f, err := os.CreateTemp(s.dir, "previous-*.json")
	if err != nil {
		return err
	}
	_, err = f.Write(data)
	return errors.Join(err, f.Sync(), f.Close())
}

func (s *Slot) current() error {
	if s.Dirty() {
		return errors.New("save pending, retry first")
	}
	b, err := optional(s.path("current.json"))
	if err != nil {
		return err
	}
	if checkpoint.Revision(b) != checkpoint.Revision(s.previous) {
		return checkpoint.ErrChanged
	}
	if _, err = os.Stat(s.path("pending.json")); err == nil {
		return checkpoint.ErrChanged
	}
	if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
}

// Decide writes the exact next snapshot (including its command) before
// publication. An error with Dirty true means only the flush needs retry.
func (s *Slot) Decide(c engine.Command) (steps []engine.Step, err error) {
	if s.Run == nil {
		return nil, engine.ErrInvalid
	}
	err = s.lock(func() error {
		if err := s.current(); err != nil {
			return err
		}
		var e error
		steps, e = s.Run.PlayRecorded(c, s.record)
		if e != nil {
			return fmt.Errorf("move refused: %w", e)
		}
		return s.flush()
	})
	return steps, err
}

type journal struct {
	Base string
	Next json.RawMessage
}

func (s *Slot) record(data []byte) error {
	blob, err := json.Marshal(journal{checkpoint.Revision(s.previous), data})
	if err != nil {
		return err
	}
	missing := ""
	if err = checkpoint.Update(s.path("pending.json"), &missing, blob); err != nil {
		return err
	}
	s.pending = blob
	return nil
}
