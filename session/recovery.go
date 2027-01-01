package session

import (
	"bytes"
	"encoding/json"
	"errors"
	"path/filepath"
	"slices"

	"knifedrop/engine"
	"knifedrop/internal/checkpoint"
)

// Recover the paid decision directly. Neither a pending pick nor the
// unlock at a win depends on executing the command a second time.
func (s *Slot) recover() error {
	b, err := optional(s.path("pending.json"))
	if err != nil || b == nil {
		return err
	}
	if s.Run, err = s.reads(b); err != nil {
		return s.drop(b)
	}
	s.pending = b
	return s.flush()
}

// Reads checks a move before anything is written over the last good save. One
// from other rules isn't damaged, but there's no run to show for it. It still
// becomes the latest save. Reading that one then says why it can't continue,
// and starting over keeps a backup.
func (s *Slot) reads(pending []byte) (*engine.Run, error) {
	var j journal
	if err := json.Unmarshal(pending, &j); err != nil {
		return nil, err
	}
	r, err := s.content.Restore(j.Next)
	if err != nil && !errors.Is(err, engine.ErrOther) {
		return nil, err
	}
	return r, s.follows(j)
}

// Follows says if a move belongs with the last save. It holds the whole run,
// so it also takes the place of a save that's damaged or missing.
func (s *Slot) follows(j journal) error {
	err := matches(j, s.previous)
	if err == nil {
		return nil
	}
	if _, bad := s.content.Restore(s.previous); bad == nil || errors.Is(bad, engine.ErrOther) {
		return err
	}
	return s.archive()
}

// Drop puts a damaged move aside, so the run goes on from the last save.
func (s *Slot) drop(damaged []byte) error {
	if err := s.backup(damaged); err != nil {
		return err
	}
	s.Warning = "A recorded move was damaged. This is your last good save."
	rev := checkpoint.Revision(damaged)
	return checkpoint.Update(s.path("pending.json"), &rev, nil)
}

func matches(j journal, current []byte) error {
	rev := checkpoint.Revision(current)
	if rev != j.Base && rev != checkpoint.Revision(j.Next) {
		return checkpoint.ErrChanged
	}
	return nil
}
func (s *Slot) Retry() error {
	if !s.Dirty() {
		return nil
	}
	return s.lock(s.flush)
}

func (s *Slot) flush() error {
	disk, err := optional(s.path("pending.json"))
	if err != nil {
		return err
	}
	rev := checkpoint.Revision(s.pending)
	if checkpoint.Revision(disk) != rev {
		return checkpoint.ErrChanged
	}
	var j journal
	if err = json.Unmarshal(disk, &j); err != nil {
		return err
	}
	base := checkpoint.Revision(s.previous)
	if err = checkpoint.Update(s.path("current.json"), &base, j.Next); err != nil {
		return err
	}
	if err = s.finish(); err != nil {
		return err
	}
	if err = checkpoint.Update(s.path("pending.json"), &rev, nil); err != nil {
		return err
	}
	s.previous, s.pending = j.Next, nil
	return nil
}

func (s *Slot) profile() error {
	b, err := optional(s.path("chapters.json"))
	// Only an empty default profile inherits previous chapter access.
	// Explicit test directories never consult the player's normal files.
	if err == nil && b == nil && s.dir == Home() {
		b, err = priorChapters(filepath.Dir(s.dir))
	}
	if err != nil || b == nil {
		return err
	}
	if err = json.Unmarshal(b, &s.chapters); err != nil {
		return err
	}
	if s.chapters == nil {
		return errors.New("invalid chapter profile")
	}
	return nil
}

// A player may have carried an unlock through a version without ever writing
// a profile there. Take the newest available profile and leave old runs alone.
func priorChapters(saves string) ([]byte, error) {
	for version := engine.Format - 1; version >= oldest; version-- {
		b, err := optional(filepath.Join(saves, folder(version), "chapters.json"))
		if b != nil || err != nil {
			return b, err
		}
	}
	return nil, nil
}

func (s *Slot) finish() error {
	if s.Run == nil || !s.Run.Finished() {
		return nil
	}
	record, err := json.Marshal(s.Run.Recording())
	if err != nil {
		return err
	}
	if err = s.keep(record); err != nil {
		return err
	}
	if err = s.profile(); err != nil {
		return err
	}
	return s.unlock(s.Run.Unlock())
}

// Keep writes the record of a finished run, unless it's already there.
func (s *Slot) keep(record []byte) error {
	old, err := optional(s.path("last-run.json"))
	if err != nil || bytes.Equal(old, record) {
		return err
	}
	return checkpoint.Update(s.path("last-run.json"), nil, record)
}

// The profile grows independently of run state, even when a previously
// completed run is replayed from an older checkpoint.
func (s *Slot) unlock(next string) error {
	if next == "" || slices.Contains(s.chapters, next) || next == s.content.First(0).Chapter {
		return nil
	}
	chapters := append(slices.Clone(s.chapters), next)
	data, err := json.Marshal(chapters)
	if err != nil {
		return err
	}
	if err = checkpoint.Update(s.path("chapters.json"), nil, data); err != nil {
		return err
	}
	s.chapters, s.Unlocked = chapters, s.content.Chapter(next)
	return nil
}
