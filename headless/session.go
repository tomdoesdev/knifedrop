package headless

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime/debug"
	"slices"
	"time"

	"knifedrop/sim"
)

const idolAfter = 2 // the fight you find the idol after, in a whole run

// Session is a run someone is playing. Everything they do is recorded in a file
// that Run can play back.
type Session struct {
	Run     *sim.Run
	Opening []sim.Event // what happened as it began
	File    string      // where it's being recorded
	Crashed error       // set if the rules broke. Nothing more can be done with it

	Seed   uint64
	Choice Choice // what it was started with, if it was a choice

	file   *os.File
	record *json.Encoder
	saves  string // where it's saved, to carry on later, or nothing
}

// savedRun is a whole run, waiting to be carried on.
type savedRun struct {
	Choice Choice   `json:"choice"`
	Run    sim.Save `json:"run"`
}

const saveFile = "save.json"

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
	weapon, armed := sim.FindGear(c.Weapon)
	offhand, held := sim.FindGear(c.Offhand)
	if !armed || !held || weapon.Slot != sim.Weapon || offhand.Slot != sim.Offhand || !c.Adventurer.Known() || c.Fight < 0 || c.Fight > len(sim.Encounters)+1 {
		return RunSetup{}, fmt.Errorf("there's no such choice: %+v", c)
	}
	s := RunSetup{
		Adventurer: c.Adventurer,
		Seed:       seed,
		Health:     sim.StartingHealth,
		Content:    sim.ContentVersion,
		Satchel:    sim.StartingSatchel,
		Belt:       c.Adventurer.Adventurer().Belt,
		Baggage:    slices.Clone(sim.StartingRations),
	}
	for _, g := range sim.Outfit(weapon, offhand) {
		s.Gear = append(s.Gear, GearSetup{g.ID, g.Cards})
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

// NewSession starts a run, and records it in dir.
func NewSession(dir string, setup RunSetup) (*Session, error) {
	r, opening, err := StartRun(setup)
	if err != nil {
		return nil, err
	}
	s := &Session{Run: r, Opening: opening, Seed: setup.Seed}
	return s, s.begin(dir, Line{Run: &setup})
}

// Start begins what was chosen. A whole run is also saved, so you can carry on
// with it later. That replaces the last one, but practising a single fight
// doesn't.
func Start(dir string, seed uint64, choice Choice) (*Session, error) {
	setup, err := choice.Setup(seed)
	if err != nil {
		return nil, err
	}
	s, err := NewSession(dir, setup)
	if err != nil {
		return nil, err
	}
	s.Choice = choice
	if len(setup.Fights) > 1 {
		s.saves = filepath.Join(dir, saveFile)
	}
	return s, s.save()
}

// CanContinue says whether there's a run to carry on with.
func CanContinue(dir string) bool {
	_, err := os.Stat(filepath.Join(dir, saveFile))
	return err == nil
}

// Continue carries on with the run that was saved.
func Continue(dir string) (*Session, error) {
	path := filepath.Join(dir, saveFile)
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var saved savedRun
	if err := json.Unmarshal(b, &saved); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	r, opening, err := saved.Run.Continue()
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	s := &Session{Run: r, Opening: opening, Seed: saved.Run.Seed, Choice: saved.Choice, saves: path}
	return s, s.begin(dir, Line{Load: &saved.Run})
}

// begin opens the recording, and writes how the run started.
func (s *Session) begin(dir string, first Line) error {
	file, err := newFile(dir, s.Seed)
	if err != nil {
		return err
	}
	s.file, s.File, s.record = file, file.Name(), json.NewEncoder(file)
	if err := s.record.Encode(first); err != nil {
		return errors.Join(err, file.Close())
	}
	return nil
}

// Do applies a command. A refused command changes nothing, and isn't recorded.
func (s *Session) Do(c sim.Command) (events []sim.Event, err error) {
	if s.Crashed != nil {
		return nil, s.Crashed
	}
	if err := s.Run.Check(c); err != nil {
		return nil, err
	}
	// Recorded first, so if the command crashes the game, it's in there.
	if err := s.record.Encode(Record(s.Run.Fight, c)); err != nil {
		return nil, fmt.Errorf("recording the run: %w", err)
	}
	defer func() {
		// The turn could be half finished, so nothing after this can be trusted.
		if broke := recover(); broke != nil {
			s.Crashed = fmt.Errorf("the game broke in the middle of that: %v. It's recorded in %s", broke, s.File)
			fmt.Fprintf(os.Stderr, "%v\n%s", s.Crashed, debug.Stack())
			events, err = nil, s.Crashed
		}
	}()
	events, err = s.Run.Apply(c)
	if err != nil {
		return nil, err
	}
	if s.Run.Outcome != sim.Ongoing {
		if err := s.record.Encode(Line{Expect: ending(s.Run)}); err != nil {
			return events, fmt.Errorf("recording the run: %w", err)
		}
	}
	if s.Run.Outcome != sim.Ongoing || s.Run.Between() || c.Kind == sim.NextFight {
		return events, s.save()
	}
	return events, nil
}

// ending is how the run finished, so a recording can tell if it ever goes
// differently.
func ending(r *sim.Run) *Expect {
	return &Expect{Round: &r.Fight.Round, Run: &ExpectRun{
		Outcome: r.Outcome, Fight: &r.Number, Health: &r.Health, Fatigue: &r.Fatigue, Attention: &r.Attention,
	}}
}

// save happens at the start and end of every fight, and as you rest. Once the
// run is over, there's nothing left to go back to.
func (s *Session) save() error {
	if s.saves == "" {
		return nil
	}
	if s.Run.Outcome != sim.Ongoing {
		if err := os.Remove(s.saves); err != nil && !errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("removing the finished run: %w", err)
		}
		return nil
	}
	run, err := s.Run.Save()
	if err != nil {
		return err
	}
	b, err := json.Marshal(savedRun{s.Choice, run})
	if err != nil {
		return err
	}
	// Written next to the old one and then swapped, so quitting halfway through
	// can't leave you with neither.
	if err := os.WriteFile(s.saves+".new", b, 0o644); err != nil {
		return fmt.Errorf("saving the run: %w", err)
	}
	if err := os.Rename(s.saves+".new", s.saves); err != nil {
		return fmt.Errorf("saving the run: %w", err)
	}
	return nil
}

// Saving says whether this is the run you'd carry on with.
func (s *Session) Saving() bool { return s.saves != "" }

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
