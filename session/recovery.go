package session

import (
	"database/sql"
	"errors"

	"knifedrop/engine"
)

// A damaged checkpoint is different from a damaged database. Only offer
// a recovery choice from an intact, compatible, unfinished run.
func (s *Slot) findRecovery() error {
	s.Warning = "This save is damaged. Starting over keeps a copy."
	var prior []archive
	err := inspect(s.store.db, func(tx *sql.Tx) error {
		var e error
		prior, e = copies(tx, schema.latest().recent)
		return e
	})
	if err != nil {
		return err
	}
	for _, a := range prior {
		r, err := s.content.Restore(a.data)
		if err == nil && !r.Finished() {
			s.recovery = a.data
			s.Warning = "This save is damaged. Recover an earlier decision or start over. Both keep a copy."
			break
		}
	}
	return nil
}

func (s *Slot) CanRecover() bool { return s.recovery != nil }

// Recover requires an explicit title-screen choice. Archive the damaged
// bytes and retain the latest chapter access and completed recording.
func (s *Slot) Recover() error {
	if !s.CanRecover() {
		return errors.New("no earlier decision to recover")
	}
	r, err := s.content.Restore(s.recovery)
	if err != nil {
		return err
	}
	if r.Finished() {
		return engine.ErrInvalid
	}
	return s.replace(r, s.recovery, "damaged")
}
