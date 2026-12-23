package headless

import (
	"errors"
	"fmt"

	"knifedrop/sim"
)

var ErrAlreadyThere = errors.New("you're already there")

// Journey is one line done over and over, until something happens.
type Journey struct {
	Steps  int
	Events []sim.Event // only the last step has any, because they're what stops it
	Why    error       // there was no next step, and this is why
}

// Travel does what a line says. If it has "far", it keeps doing it until something
// happens or it gets there. Everything that plays the game travels this way, so
// the same line from the same place always takes the same path. do carries out
// each step.
func Travel(r *sim.Run, l Line, do func(sim.Command) ([]sim.Event, error)) (Journey, error) {
	var j Journey
	for {
		c, err := l.Command(r)
		if err == nil {
			err = r.Check(c)
		}
		if err != nil && j.Steps > 0 {
			j.Why = err
			return j, nil
		}
		if err != nil {
			return j, err
		}
		if j.Events, err = do(c); err != nil {
			return j, err
		}
		j.Steps++
		if !l.GoesOn(r, j.Events) {
			return j, nil
		}
	}
}

// GoesOn says whether a journey has further to go, after a step that did all this.
func (l Line) GoesOn(r *sim.Run, events []sim.Event) bool {
	if !l.Far || len(events) > 0 || !r.Between() {
		return false
	}
	to, err := l.target(r)
	return err == nil && (to == nil || r.Dungeon.At != *to)
}

// target is where a line is heading, or nothing if it's only exploring.
func (l Line) target(r *sim.Run) (*sim.Point, error) {
	if l.ToStairs == "" {
		return l.Toward, nil
	}
	tile, ok := map[string]byte{"up": sim.StairsUp, "down": sim.StairsDown}[l.ToStairs]
	if !ok {
		return nil, fmt.Errorf(`stairs go "up" or "down", not %q`, l.ToStairs)
	}
	if r.Dungeon == nil {
		return nil, sim.ErrNotExploring
	}
	at, ok := r.Dungeon.Floor().Known.Find(tile)
	if !ok {
		return nil, fmt.Errorf("you haven't found the stairs %s", l.ToStairs)
	}
	return &at, nil
}
