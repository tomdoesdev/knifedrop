package session

import (
	"encoding/json"
	"errors"
	"slices"

	"knifedrop/internal/checkpoint"
)

// Recover the paid decision directly. Neither a pending pick nor the
// unlock at a win depends on executing the command a second time.
func (s *Slot) recover() error {
	b, err := optional(s.path("pending.json"))
	if err != nil || b == nil {
		return err
	}
	var j journal
	if err = json.Unmarshal(b, &j); err != nil {
		return err
	}
	if err = matches(j, s.previous); err != nil {
		return err
	}
	s.Run, err = s.content.Restore(j.Next)
	if err != nil {
		return err
	}
	s.pending = b
	return s.flush()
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
	if err = checkpoint.Update(s.path("current.json"), &j.Base, j.Next); err != nil {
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
	if err == nil && b == nil && s.dir == DefaultDir {
		b, err = priorChapters()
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

// A player may have carried v4 unlocks through v5 without ever writing a
// v5 profile. Take the newest available profile and leave old runs alone.
func priorChapters() ([]byte, error) {
	for _, dir := range []string{"runs/core-v5", "runs/core-v4"} {
		b, err := optional(dir + "/chapters.json")
		if b != nil || err != nil {
			return b, err
		}
	}
	return nil, nil
}

func (s *Slot) finish() error {
	if !s.Run.Finished() {
		return nil
	}
	record, err := json.Marshal(s.Run.Recording())
	if err != nil {
		return err
	}
	if err = checkpoint.Update(s.path("last-run.json"), nil, record); err != nil {
		return err
	}
	if err = s.profile(); err != nil {
		return err
	}
	return s.unlock(s.Run.Unlock())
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
