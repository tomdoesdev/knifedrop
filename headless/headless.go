// Package headless runs fights from JSON Lines files, with no screen or typing.
// The format is described in docs/tech.md.
package headless

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"

	"knifedrop/sim"
)

// Run plays a file from start to finish, stopping at the first line that goes
// wrong. The run is returned as it stood, if it got as far as starting.
func Run(name string, file io.Reader) (*sim.Run, error) {
	var r *sim.Run
	content := "" // what it was recorded with
	input := bufio.NewScanner(file)
	input.Buffer(nil, 1<<20) // a save is all on one line
	for n := 1; input.Scan(); n++ {
		if len(bytes.TrimSpace(input.Bytes())) == 0 {
			continue
		}
		line, err := parse(input.Bytes())
		if err == nil {
			if line.Run != nil {
				content = line.Run.Content
			} else if line.Load != nil {
				content = line.Load.Content
			}
			r, err = step(r, line)
		}
		if err != nil && content != "" && content != sim.ContentVersion {
			err = fmt.Errorf("%w\n(the cards or enemies have changed since this was recorded, which could be why)", err)
		}
		if err != nil {
			return r, fmt.Errorf("%s:%d: %w", name, n, err)
		}
	}
	if err := input.Err(); err != nil {
		return r, fmt.Errorf("%s: %w", name, err)
	}
	if r == nil {
		return nil, fmt.Errorf("%s: there's no setup", name)
	}
	return r, nil
}

func step(r *sim.Run, l Line) (*sim.Run, error) {
	switch {
	case l.starts() > 0 && r != nil:
		return r, errors.New("there's already a setup")
	case l.Setup != nil:
		f, err := StartFight(*l.Setup)
		if err != nil {
			return nil, err
		}
		r = sim.SingleFight(f)
	case l.Run != nil:
		var err error
		if r, _, err = StartRun(*l.Run); err != nil {
			return nil, err
		}
	case l.Load != nil:
		var err error
		if r, _, err = l.Load.Continue(); err != nil {
			return nil, err
		}
	case r == nil && !l.isCommand() && l.Expect == nil:
		return nil, nil // a note before the setup
	case r == nil:
		return nil, errors.New("the setup has to come first")
	case l.Reload:
		again, err := reload(r)
		if err := l.refused(err); err != nil {
			return r, err
		}
		if again != nil {
			r = again
		}
	case l.isCommand():
		if err := command(r, l); err != nil {
			return r, err
		}
	}
	if l.Expect != nil {
		return r, l.Expect.check(r)
	}
	return r, nil
}

// reload does what quitting and coming back would.
func reload(r *sim.Run) (*sim.Run, error) {
	s, err := r.Save()
	if err != nil {
		return nil, err
	}
	b, err := json.Marshal(s)
	if err != nil {
		return nil, err
	}
	var again sim.Save
	if err := json.Unmarshal(b, &again); err != nil {
		return nil, err
	}
	r, _, err = again.Continue()
	return r, err
}

func command(r *sim.Run, l Line) error {
	c, err := l.Command(r)
	if err == nil {
		_, err = r.Apply(c)
	}
	return l.refused(err)
}

// refused checks that what went wrong is what was supposed to.
func (l Line) refused(err error) error {
	switch {
	case l.Fails == "":
		return err
	case err == nil:
		return fmt.Errorf("this should have been refused (%q), but it worked", l.Fails)
	case !strings.Contains(err.Error(), l.Fails):
		return fmt.Errorf("this was refused because %q, not %q", err, l.Fails)
	}
	return nil
}
