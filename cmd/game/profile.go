package main

import (
	"bytes"
	"errors"
	"log"
	"os"

	"knifedrop/engine"
	"knifedrop/session"
)

// The window holds presentation state only. The session does the locking,
// recovery, chapter profile and saving.
type profile struct {
	dir string
	*session.Slot
}

func openProfile(dir string, content *engine.Content) (profile, error) {
	s, err := session.Open(dir, content)
	if err != nil {
		return profile{}, err
	}
	return profile{dir: dir, Slot: s}, nil
}

// The session already owns the live run. Derive Continue when needed so
// finishing a run or replacing a slot cannot leave a stale title action.
func (j profile) continuing() *engine.Run {
	if j.Slot == nil || j.Run == nil || j.Run.Finished() {
		return nil
	}
	return j.Run
}

// Recovery is an explicit alternative to continuing a valid checkpoint.
func (j profile) resumeLabel() string {
	if j.Slot != nil && j.CanRecover() {
		return "Recover earlier"
	}
	if j.continuing() != nil {
		return "Continue"
	}
	return ""
}

func (j *profile) close() error {
	if j.Slot == nil {
		return nil
	}
	return j.Close()
}

func (a *app) starts() []engine.Start {
	if a.slot.Slot == nil {
		return a.content.Starts(a.seed, nil)
	}
	return a.slot.Starts(a.seed)
}
func (a *app) start() engine.Start {
	options := a.starts()
	return options[a.origin%len(options)]
}
func (a *app) fresh() error {
	if a.slot.Slot == nil {
		j, err := openProfile(a.slot.dir, a.content)
		if err != nil {
			return err
		}
		a.slot = j
	}
	return a.slot.Start(a.start())
}

// verify compares a direct restore with replay from the initial seed. It
// never opens the player's profile or writes a save.
func verify(content *engine.Content, path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	original, err := content.Restore(data)
	if err != nil {
		return err
	}
	rec := original.Recording()
	other, err := content.Replay(rec)
	if err != nil {
		return err
	}
	encoded, err := other.Save()
	if err != nil {
		return err
	}
	if !bytes.Equal(data, encoded) {
		return errors.New("replay and checkpoint disagree")
	}
	v := other.View()
	log.Printf("Verified seed %d, %d commands, %s, %d HP, %d wins", rec.Start.Seed, len(rec.Commands), v.Decision, v.HP, v.Wins)
	return nil
}
