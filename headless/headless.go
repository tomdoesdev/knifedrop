// Package headless runs fights from JSON Lines files, with no screen or typing.
// The format is described in docs/tech.md.
package headless

import (
	"bufio"
	"bytes"
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"

	"knifedrop/sim"
)

// Run plays a file from start to finish, stopping at the first line that goes
// wrong. The run is returned as it stood, if it got as far as starting.
func Run(cat *sim.Catalog, name string, file io.Reader) (*sim.Run, error) {
	p, err := Play(cat, name, file)
	return p.Run, err
}

// Playing is a file as it's being played.
type Playing struct {
	Run  *sim.Run // nothing until it's set up
	Seed uint64
	Said []sim.Event // what the last command did

	catalog *sim.Catalog // owns the definitions used to resolve every line, including reloads
}

// Play is Run, for carrying on from where the file ends.
func Play(cat *sim.Catalog, name string, file io.Reader) (Playing, error) {
	p := Playing{catalog: cat}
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
	if p.Run == nil {
		return p, fmt.Errorf("%s: there's no setup", name)
	}
	return p, nil
}

func (p *Playing) line(text []byte) error {
	l, err := Parse(text)
	if err != nil {
		return err
	}
	return p.step(l)
}

func (p *Playing) step(l Line) error {
	// Resolution can fail before Apply runs. Never let an expected
	// refusal inherit messages from the preceding command.
	if l.IsCommand() {
		p.Said = nil
	}
	if err := p.do(l); err != nil {
		return err
	}
	if l.Expect != nil {
		return l.Expect.check(p.Run, p.Said)
	}
	return nil
}

func (p *Playing) do(l Line) error {
	switch {
	case l.starts() > 0 && p.Run != nil:
		return errors.New("there's already a setup")
	case l.starts() > 0:
		return p.start(l)
	case p.Run == nil && !l.IsCommand() && l.Expect == nil:
		return nil // a note before the setup
	case p.Run == nil:
		return errors.New("the setup has to come first")
	case l.Reload:
		return p.reload(l)
	case l.IsCommand():
		return p.command(l)
	}
	return nil
}

func (p *Playing) reload(l Line) error {
	again, said, err := reload(p.Run)
	if err := l.refused(err); err != nil {
		return err
	}
	if again != nil {
		p.Run, p.Said = again, said
	}
	return nil
}

func (p *Playing) command(l Line) error {
	c, err := l.Command(p.Run)
	if err == nil {
		p.Said, err = p.Run.Apply(c)
	}
	return l.refused(err)
}

func (p *Playing) start(l Line) (err error) {
	switch {
	case l.Setup != nil:
		f, err := StartFight(p.catalog, *l.Setup)
		if err != nil {
			return err
		}
		p.Run, p.Seed = sim.SingleFight(f), l.Setup.Seed
	case l.Load != nil:
		// A save between fights can carry on with other content. The moves
		// recorded after it can't, because they'd go differently.
		r, said, err := l.Load.Continue(p.catalog)
		if err = cmp.Or(err, p.catalog.CheckReplay(l.Load.Rules, l.Load.Content)); err != nil {
			return err
		}
		p.Run, p.Said, p.Seed = r, said, l.Load.Seed
	default:
		setup, err := l.runSetup(p.catalog)
		if err != nil {
			return err
		}
		p.Seed = setup.Seed
		p.Run, p.Said, err = StartRun(p.catalog, setup)
		return err
	}
	return err
}

// runSetup is for a run that's set up exactly, or by name.
func (l Line) runSetup(cat *sim.Catalog) (RunSetup, error) {
	if l.Start != nil {
		return l.Start.Setup(cat, l.Start.Seed)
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
	return again.Continue(r.Catalog)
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
