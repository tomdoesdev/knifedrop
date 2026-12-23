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
	p, err := play(name, file)
	return p.r, err
}

// playing is a file as it's being played.
type playing struct {
	r    *sim.Run
	seed uint64
	said []sim.Event // what the last command did

	content string // what it was recorded with, if it says
}

func play(name string, file io.Reader) (playing, error) {
	var p playing
	input := bufio.NewScanner(file)
	input.Buffer(nil, 1<<20) // a save is all on one line
	for n := 1; input.Scan(); n++ {
		if len(bytes.TrimSpace(input.Bytes())) == 0 {
			continue
		}
		if err := p.line(input.Bytes()); err != nil {
			return p, fmt.Errorf("%s:%d: %w", name, n, err)
		}
	}
	if err := input.Err(); err != nil {
		return p, fmt.Errorf("%s: %w", name, err)
	}
	if p.r == nil {
		return p, fmt.Errorf("%s: there's no setup", name)
	}
	return p, nil
}

// line plays one line. If it goes wrong, and the content has changed since the
// file was recorded, the error says so.
func (p *playing) line(text []byte) error {
	l, err := Parse(text)
	if err == nil {
		switch {
		case l.Run != nil:
			p.content = l.Run.Content
		case l.Load != nil:
			p.content = l.Load.Content
		}
		err = p.step(l)
	}
	if err != nil && p.content != "" && p.content != sim.ContentVersion {
		return fmt.Errorf("%w\n(the cards or enemies have changed since this was recorded, which could be why)", err)
	}
	return err
}

func (p *playing) step(l Line) error {
	if err := p.do(l); err != nil {
		return err
	}
	if l.Expect != nil {
		return l.Expect.check(p.r, p.said)
	}
	return nil
}

func (p *playing) do(l Line) error {
	switch {
	case l.starts() > 0 && p.r != nil:
		return errors.New("there's already a setup")
	case l.starts() > 0:
		return p.start(l)
	case p.r == nil && !l.isCommand() && l.Expect == nil:
		return nil // a note before the setup
	case p.r == nil:
		return errors.New("the setup has to come first")
	case l.Reload:
		return p.reload(l)
	case l.isCommand():
		return p.command(l)
	}
	return nil
}

func (p *playing) reload(l Line) error {
	again, said, err := reload(p.r)
	if err := l.refused(err); err != nil {
		return err
	}
	if again != nil {
		p.r, p.said = again, said
	}
	return nil
}

func (p *playing) command(l Line) error {
	c, err := l.Command(p.r)
	if err == nil {
		p.said, err = p.r.Apply(c)
	}
	return l.refused(err)
}

func (p *playing) start(l Line) (err error) {
	switch {
	case l.Setup != nil:
		f, err := StartFight(*l.Setup)
		if err != nil {
			return err
		}
		p.r, p.seed = sim.SingleFight(f), l.Setup.Seed
	case l.Load != nil:
		p.seed = l.Load.Seed
		p.r, p.said, err = l.Load.Continue()
	default:
		setup, err := l.runSetup()
		if err != nil {
			return err
		}
		p.seed = setup.Seed
		p.r, p.said, err = StartRun(setup)
		return err
	}
	return err
}

// runSetup is for a run that's set up exactly, or by name.
func (l Line) runSetup() (RunSetup, error) {
	if l.Start != nil {
		return l.Start.Setup(l.Start.Seed)
	}
	return *l.Run, nil
}

// reload does what quitting and coming back would.
func reload(r *sim.Run) (*sim.Run, []sim.Event, error) {
	s, err := r.Save()
	if err != nil {
		return nil, nil, err
	}
	b, err := json.Marshal(s)
	if err != nil {
		return nil, nil, err
	}
	var again sim.Save
	if err := json.Unmarshal(b, &again); err != nil {
		return nil, nil, err
	}
	return again.Continue()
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
