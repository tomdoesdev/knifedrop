package play

import (
	"errors"
	"fmt"
	"io/fs"
	"slices"

	"knifedrop/engine"
)

// Copy reads a run from the real game, and plays it once to see if it still
// leads to the same place. A difference is only a warning, because a bug is
// often why someone needs the run. The past ends before a move that isn't
// possible any more.
func (s *Setup) Copy(files fs.FS, save []byte, past *[]engine.Command) (warning string, err error) {
	rec, print, err := engine.Recorded(save)
	if err != nil || rec.Start.Class == "" {
		return "", fmt.Errorf("this isn’t a save that kdh can read. Use current.json or last-run.json%s", reason(err))
	}
	s.Seed, s.Class, s.Chapter = rec.Start.Seed, rec.Start.Class, rec.Start.Chapter
	*past = rec.Commands
	t, err := s.Open(files)
	if err != nil {
		return "", fmt.Errorf("this save doesn’t fit the %s content: %w. It may need another -pack, or the content has changed since", s.Pack, err)
	}
	made := 0
	err = t.Follow(rec.Commands, func(engine.Command, string) error { made++; return nil })
	if errors.Is(err, errGone) {
		*past = rec.Commands[:made]
		return fmt.Sprintf("the rules or the content have changed since this save, and %v. The run stops before that move", err), nil
	}
	if err != nil {
		return "", err
	}
	warning = older(rec, t.run.Recording())
	if now, err := t.run.Fingerprint(); print != "" && now != print && warning == "" {
		return "this run doesn’t lead to where the save is, so the rules have changed since", err
	}
	return warning, nil
}

func reason(err error) string {
	if err == nil {
		return ""
	}
	return ": " + err.Error()
}

func older(was, now engine.Recording) string {
	if was.Version != now.Version {
		return fmt.Sprintf("this save is from rules number %d, and these are number %d. The run can turn out differently", was.Version, now.Version)
	}
	if was.Core != now.Core {
		return "the content has changed since this save. The run can turn out differently"
	}
	return ""
}

var errGone = errors.New("isn’t possible any more")

// Follow makes moves that were played before.
func (t *Table) Follow(past []engine.Command, keep Recorder) error {
	for i, c := range past {
		before := t.run.View()
		if !slices.Contains(t.offers(before), c) {
			return fmt.Errorf("move %d of %d %w", i+1, len(past), errGone)
		}
		if _, err := t.make(before, c, keep); err != nil {
			return err
		}
	}
	return nil
}
