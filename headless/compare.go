package headless

import (
	"bytes"
	"encoding/json"
	"fmt"
	"knifedrop/player"
	"knifedrop/sim"
)

// Driver is the comparison boundary. Both sides receive the same explicit
// inputs. An adapter may normalize IDs once, never sort away a choice.
type Driver interface {
	Start([]byte) error
	Do([]byte) error
	Observe() (Observation, error)
}

// Observation separates public decisions from private test evidence. Never
// pass private observations to a client or persist them in a player log.
type Observation struct {
	Public, Options, Events, Private json.RawMessage
}

type reference struct{ playing Playing }

// Reference plays the existing JSON Lines format through the original game.
func Reference(cat *sim.Catalog) Driver { return &reference{Playing{catalog: cat}} }

func (d *reference) Start(line []byte) error { return d.playing.line(line) }
func (d *reference) Do(line []byte) error    { return d.playing.line(line) }

func (d *reference) Observe() (Observation, error) {
	p := d.playing
	if p.Run == nil {
		return Observation{}, fmt.Errorf("missing scenario setup")
	}
	f := p.Run.Fight
	hidden := struct {
		Seed uint64
		Run  *sim.Run
		Dice []sim.RollIdentity
	}{p.Seed, p.Run, f.RollIdentities()}
	return Capture(player.Look(p.Run), p.Run.Legal(), p.Said, hidden)
}

// Capture freezes the four channels before the next command can mutate them.
func Capture(view, legal, events, hidden any) (Observation, error) {
	var output Observation
	for _, pair := range []struct {
		dst *json.RawMessage
		src any
	}{{&output.Public, view}, {&output.Options, legal}, {&output.Events, events}, {&output.Private, hidden}} {
		b, err := json.Marshal(pair.src)
		if err != nil {
			return Observation{}, err
		}
		*pair.dst = b
	}
	return output, nil
}

// Compare reports the shortest failing prefix, including the command and
// first differing value. A scenario can specify an expected refusal.
func Compare(left, right Driver, lines [][]byte) error {
	for i, line := range lines {
		if err := compareStep(left, right, line, i == 0); err != nil {
			return fmt.Errorf("step %d (%s): %w", i+1, line, err)
		}
	}
	return nil
}

func compareStep(left, right Driver, line []byte, start bool) error {
	apply := Driver.Do
	if start {
		apply = Driver.Start
	}
	if err := apply(left, line); err != nil {
		return fmt.Errorf("reference: %w", err)
	}
	if err := apply(right, line); err != nil {
		return fmt.Errorf("candidate: %w", err)
	}
	a, err := left.Observe()
	if err != nil {
		return err
	}
	b, err := right.Observe()
	if err != nil {
		return err
	}
	return a.Compare(b)
}

func (a Observation) Compare(b Observation) error {
	for _, pair := range []struct {
		name string
		x, y []byte
	}{
		{"view", a.Public, b.Public}, {"choices", a.Options, b.Options}, {"events", a.Events, b.Events}, {"private", a.Private, b.Private},
	} {
		if bytes.Equal(pair.x, pair.y) {
			continue
		}
		i := 0
		for i < min(len(pair.x), len(pair.y)) && pair.x[i] == pair.y[i] {
			i++
		}
		context := func(x []byte) []byte { return x[max(0, i-32):min(len(x), i+56)] }
		return fmt.Errorf("%s differs at byte %d: %s / %s", pair.name, i, context(pair.x), context(pair.y))
	}
	return nil
}
