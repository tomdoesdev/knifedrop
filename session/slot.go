// Package session owns durable player progress. Trials and replay never open it.
package session

import (
	"bytes"
	"errors"
	"fmt"
	"path/filepath"
	"slices"

	"knifedrop/engine"
)

// Rules versions have independent saves. A database schema change leaves
// the engine version and the player's current directory alone.
var DefaultDir = filepath.Join("runs", folder(engine.Format))

const oldest = 4

func folder(version int) string { return fmt.Sprintf("core-v%d", version) }

// Slot owns the database connection and the last inspected revision.
// Call Close when leaving the game or replacing the profile.
type Slot struct {
	dir     string
	content *engine.Content
	store   *store
	profile
	Run               *engine.Run
	recovery          []byte
	Warning, Unlocked string
}

func (s *Slot) Close() error                      { return s.store.Close() }
func (s *Slot) Starts(seed uint64) []engine.Start { return s.content.Starts(seed, s.chapters) }

// Open imports only on first installation. A failed database read can
// never authorize a reset or a fallback to pre-migration files.
func Open(dir string, content *engine.Content) (*Slot, error) {
	l := legacy{dir: dir, content: content}
	db, err := openStore(dir, l.load)
	if err != nil {
		return nil, fmt.Errorf("open player progress: %w", err)
	}
	s := &Slot{dir: dir, content: content, store: db, Warning: l.warning, Unlocked: l.unlocked}
	if err = s.read(); err != nil {
		return nil, errors.Join(err, s.Close())
	}
	return s, nil
}

func (s *Slot) read() error {
	p, err := s.store.read()
	if err != nil {
		return fmt.Errorf("read player progress: %w", err)
	}
	s.profile = p
	if p.current == nil {
		return nil
	}
	r, err := s.content.Restore(p.current)
	if errors.Is(err, engine.ErrOther) {
		s.Warning = "This save needs different rules or content. Starting over keeps a copy."
		return nil
	}
	if err != nil {
		return s.findRecovery()
	}
	s.Run = r
	if !r.Finished() {
		return nil
	}
	return s.finishImport()
}

// A legacy win can first become readable when its original Core returns.
// Already complete wins, including every new win, require no write.
func (s *Slot) finishImport() error {
	c, err := completion(s.profile, s.Run, s.content)
	if err != nil {
		return err
	}
	if c.unlock == "" && bytes.Equal(c.record, s.last) {
		return nil
	}
	return s.publish(c)
}

// Start archives exactly the run seen on the title screen in the same
// transaction that installs its replacement.
func (s *Slot) Start(start engine.Start) error {
	if !slices.Contains(s.Starts(start.Seed), start) {
		return errors.New("locked chapter or class")
	}
	r, err := s.content.New(start)
	if err != nil {
		return err
	}
	b, err := r.Save()
	if err != nil {
		return err
	}
	return s.replace(r, b, "restart")
}

func (s *Slot) replace(r *engine.Run, b []byte, why string) error {
	if err := s.publish(change{current: b, replacement: why}); err != nil {
		return err
	}
	s.Run, s.recovery, s.Warning = r, nil, ""
	return nil
}

// Decide leaves luck, choices and history unchanged until the whole
// transaction succeeds. No second save operation follows a visible move.
func (s *Slot) Decide(c engine.Command) ([]engine.Step, error) {
	if s.Run == nil {
		return nil, engine.ErrInvalid
	}
	return s.Run.PlayRecorded(c, func(next engine.Snapshot) error {
		return s.publish(change{current: next.Data, record: next.Recording, unlock: s.earned(s.content, next.Unlock)})
	})
}

func (s *Slot) publish(c change) error {
	next, err := s.store.write(s.profile, c)
	if err != nil {
		return err
	}
	s.profile = next
	s.Unlocked = ""
	if c.unlock != "" {
		s.Unlocked = s.content.Chapter(c.unlock)
	}
	return nil
}
