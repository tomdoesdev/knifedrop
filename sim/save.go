package sim

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"slices"
)

// saveVersion goes up whenever an old save would be read wrongly.
const saveVersion = 1

var (
	ErrNothingToSave = errors.New("the run is over, so there's nothing to save")
	ErrSingleFight   = errors.New("a fight that was set up by hand can't be saved")
)

// Save is a run, as plain data. It's always between two fights: saving in the
// middle of one gives you how things stood just before it, and since a fight is
// the same every time, starting it again picks up from there.
type Save struct {
	Version int    `json:"version"`
	Content string `json:"content"` // which cards and enemies it was made with

	Seed     uint64 `json:"seed"`
	Fight    int    `json:"fight"`    // the last one you finished
	Fighting bool   `json:"fighting"` // you'd started the next one
	You      Person `json:"you"`

	Rested   bool `json:"rested,omitempty"`
	IdolHere bool `json:"idol_here,omitempty"`
	Answered int  `json:"answered"`

	Fights    [][]savedEnemy `json:"fights"`
	IdolAfter int            `json:"idol_after,omitempty"`
}

type savedEnemy struct {
	ID     EnemyID `json:"id"`
	At     Square  `json:"at"`
	Health int     `json:"health"`
	Step   int     `json:"step,omitempty"` // from 1, or 0 to leave it to luck
}

// snapshot is the run between fights. It shares nothing with the real one.
func (r *Run) snapshot() *Save {
	s := &Save{
		Version: saveVersion, Content: ContentVersion, Seed: r.seed, Fight: r.Number, You: *r.Person.clone(),
		Rested: r.Rested, IdolHere: r.IdolHere, Answered: r.answered, IdolAfter: r.idolAfter,
	}
	for _, fight := range r.fights {
		var enemies []savedEnemy
		for _, e := range fight {
			saved := savedEnemy{ID: e.ID, At: e.At, Health: e.Health}
			if e.stepSet {
				saved.Step = e.step + 1
			}
			enemies = append(enemies, saved)
		}
		s.Fights = append(s.Fights, enemies)
	}
	return s
}

// Save is everything needed to carry on later.
func (r *Run) Save() (Save, error) {
	switch {
	case r.fights == nil:
		return Save{}, ErrSingleFight
	case r.Outcome != Ongoing:
		return Save{}, ErrNothingToSave
	case r.Between():
		return *r.snapshot(), nil
	}
	s := *r.before
	s.You = *s.You.clone()
	s.Fighting = true
	return s, nil
}

// Continue carries on from a save. If you were in a fight, it starts again, and
// the events say how it began.
func (s Save) Continue() (*Run, []Event, error) {
	if err := s.check(); err != nil {
		return nil, nil, err
	}
	you := s.You.clone()
	r := &Run{
		Person: you, Number: s.Fight, Outcome: Ongoing, Rested: s.Rested, IdolHere: s.IdolHere,
		seed: s.Seed, answered: s.Answered, idolAfter: s.IdolAfter,
		Fight: &Fight{Person: you, Outcome: Won, Applied: map[Slot]CardID{}}, // all that matters is that you won it
	}
	for _, fight := range s.Fights {
		var enemies []Enemy
		for _, saved := range fight {
			e := NewEnemy(saved.ID, saved.At)
			e.Health = saved.Health
			if saved.Step != 0 {
				if err := e.SetStep(saved.Step); err != nil {
					return nil, nil, err
				}
			}
			enemies = append(enemies, e)
		}
		r.fights = append(r.fights, enemies)
	}
	if s.Fighting {
		r.nextFight()
	}
	return r, r.takeEvents(), nil
}

// check looks for anything this version of the game doesn't have. Numbers that
// have changed since are fine, because a save holds how things stand, and not
// how they got there.
func (s Save) check() error {
	if s.Version != saveVersion {
		return fmt.Errorf("this save is version %d, but this game reads version %d", s.Version, saveVersion)
	}
	if s.Fight < 0 || s.Fight >= len(s.Fights) || s.Fight == 0 && !s.Fighting {
		return fmt.Errorf("this save is after fight %d of %d, which can't be right", s.Fight, len(s.Fights))
	}
	if who := s.You.Adventurer; who != "" && !who.Known() {
		return fmt.Errorf("this save needs an adventurer called %q", who)
	}
	cards := slices.Concat(s.You.Pack, s.You.Belt, s.You.Baggage)
	for _, g := range s.You.Worn {
		cards = append(cards, g.Cards...)
	}
	for _, c := range cards {
		if !c.ID.Known() {
			return fmt.Errorf("this save needs a card called %q", c.ID)
		}
	}
	for _, l := range s.You.Lasting {
		if !l.Aura.Known() {
			return fmt.Errorf("this save needs an aura called %q", l.Aura)
		}
	}
	for _, e := range slices.Concat(s.Fights...) {
		if !e.ID.Known() {
			return fmt.Errorf("this save needs an enemy called %q", e.ID)
		}
	}
	return nil
}

// ContentVersion changes whenever the Lua files do. A recording repeats commands,
// so it might go differently with another one.
var ContentVersion = contentVersion()

func contentVersion() string {
	h := sha256.New()
	err := fs.WalkDir(contentFiles, ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		text, err := contentFiles.ReadFile(path)
		fmt.Fprintf(h, "%s %d\n%s", path, len(text), text)
		return err
	})
	if err != nil {
		panic(err) // they're built in
	}
	return hex.EncodeToString(h.Sum(nil))[:12]
}
