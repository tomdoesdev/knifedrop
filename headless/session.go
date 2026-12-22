package headless

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"time"

	"knifedrop/sim"
)

const idolAfter = 2 // the fight you find the idol after, in a whole run

// Session is a run someone is playing. Everything they do is saved to a file
// that Run can play back.
type Session struct {
	Run     *sim.Run
	Opening []sim.Event // what happened as the first fight began
	File    string      // where it's being saved
	file    *os.File
	save    *json.Encoder
}

// Choice is what you pick before a run.
type Choice struct {
	Fight      int              `json:"fight"` // 0 for the whole run, or one fight counting from 1. After the last is the practice one
	Adventurer sim.AdventurerID `json:"adventurer"`
	Weapon     string           `json:"weapon"`
	Offhand    string           `json:"offhand"`
	Idol       bool             `json:"idol"` // carry the golden idol
}

// Setup writes a choice out in full, so old recordings survive changes to the
// gear and fights they used.
func (c Choice) Setup(seed uint64) (RunSetup, error) {
	named := func(gear []sim.Gear, id string) int {
		return slices.IndexFunc(gear, func(g sim.Gear) bool { return g.ID == id })
	}
	weapon, offhand := named(sim.Weapons, c.Weapon), named(sim.Offhands, c.Offhand)
	if weapon < 0 || offhand < 0 || !c.Adventurer.Known() || c.Fight < 0 || c.Fight > len(sim.Encounters)+1 {
		return RunSetup{}, fmt.Errorf("there's no such choice: %+v", c)
	}
	s := RunSetup{
		Adventurer: c.Adventurer,
		Seed:       seed,
		Health:     sim.StartingHealth,
		Deck:       sim.Deck(sim.Weapons[weapon], sim.Offhands[offhand]),
		Satchel:    sim.StartingSatchel,
		Belt:       c.Adventurer.Adventurer().Belt,
		Baggage:    slices.Clone(sim.StartingRations),
	}
	if c.Idol {
		s.Baggage = append(s.Baggage, sim.Idol)
	}
	encounters := sim.Encounters
	switch {
	case c.Fight > len(encounters):
		encounters = []sim.Encounter{sim.Practice}
	case c.Fight > 0:
		encounters = encounters[c.Fight-1 : c.Fight]
	default:
		s.IdolAfter = idolAfter
	}
	for _, encounter := range encounters {
		var enemies []EnemySetup
		for _, e := range encounter.Enemies {
			enemies = append(enemies, EnemySetup{ID: e.ID, At: e.At})
		}
		s.Fights = append(s.Fights, enemies)
	}
	return s, nil
}

// NewSession starts a run, and saves it in dir.
func NewSession(dir string, setup RunSetup) (*Session, error) {
	r, opening, err := StartRun(setup)
	if err != nil {
		return nil, err
	}
	file, err := newFile(dir, setup.Seed)
	if err != nil {
		return nil, err
	}
	s := &Session{Run: r, Opening: opening, File: file.Name(), file: file, save: json.NewEncoder(file)}
	if err := s.save.Encode(Line{Run: &setup}); err != nil {
		return nil, errors.Join(err, file.Close())
	}
	return s, nil
}

// Do applies a command. A refused command changes nothing, and isn't saved.
func (s *Session) Do(c sim.Command) ([]sim.Event, error) {
	if err := s.Run.Check(c); err != nil {
		return nil, err
	}
	// Saved first, so if the command crashes the game, it's in the recording.
	if err := s.save.Encode(Record(s.Run.Fight, c)); err != nil {
		return nil, fmt.Errorf("saving the run: %w", err)
	}
	return s.Run.Apply(c)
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
