package headless

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"knifedrop/sim"
)

// Session is a fight someone is playing. Everything they do is saved to a file
// that Run can play back.
type Session struct {
	Fight *sim.Fight
	File  string // where it's being saved
	file  *os.File
	save  *json.Encoder
}

// NewSession starts the prototype's fight, and saves it in dir.
func NewSession(dir string, seed uint64) (*Session, error) {
	// Written out in full, so old recordings survive changes to the starting deck.
	setup := Setup{
		Seed:      seed,
		Health:    sim.StartingHealth,
		MaxHealth: sim.StartingHealth,
		Deck:      sim.StartingDeck,
		Enemies:   []EnemySetup{{ID: sim.Skeleton, At: sim.Square{}}},
	}
	f, err := Start(setup)
	if err != nil {
		return nil, err
	}
	file, err := newFile(dir, seed)
	if err != nil {
		return nil, err
	}
	s := &Session{Fight: f, File: file.Name(), file: file, save: json.NewEncoder(file)}
	if err := s.save.Encode(Line{Setup: &setup}); err != nil {
		return nil, errors.Join(err, file.Close())
	}
	return s, nil
}

// Do applies a command. A refused command changes nothing, and isn't saved.
func (s *Session) Do(c sim.Command) ([]sim.Event, error) {
	if err := s.Fight.Check(c); err != nil {
		return nil, err
	}
	// Saved first, so if the command crashes the game, it's in the recording.
	if err := s.save.Encode(Record(s.Fight, c)); err != nil {
		return nil, fmt.Errorf("saving the fight: %w", err)
	}
	return s.Fight.Apply(c)
}

func (s *Session) Close() error { return s.file.Close() }

// newFile never reuses a file, so one fight can't wipe the recording of another.
func newFile(dir string, seed uint64) (*os.File, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	base := fmt.Sprintf("%s-seed-%d", time.Now().Format("2006-01-02-150405"), seed)
	for n := 1; ; n++ {
		name := base + ".jsonl"
		if n > 1 {
			name = fmt.Sprintf("%s-%d.jsonl", base, n)
		}
		file, err := os.OpenFile(filepath.Join(dir, name), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
		if !errors.Is(err, os.ErrExist) {
			return file, err
		}
	}
}
