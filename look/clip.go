package look

import (
	"encoding/json"
	"fmt"
)

// Clip is poses to move through, one after another.
type Clip []Step

// Step is one of them, and how long it takes to get there.
type Step struct {
	Pose  string
	Takes float64 // milliseconds
	Mark  string  // "hit", if it's the moment something lands
}

// UnmarshalJSON reads a step such as ["punch", 70, "hit"].
func (s *Step) UnmarshalJSON(b []byte) error {
	parts := []any{&s.Pose, &s.Takes, &s.Mark}
	if err := json.Unmarshal(b, &parts); err != nil {
		return fmt.Errorf("a step is a pose, how long it takes, and sometimes a mark: %w", err)
	}
	return nil
}

// UnmarshalJSON reads a pose. Apart from the hips and open hand, every value is a turn.
func (t *Turns) UnmarshalJSON(b []byte) error {
	var all map[string]json.RawMessage
	if err := json.Unmarshal(b, &all); err != nil {
		return err
	}
	t.By = map[string]float64{}
	for bone, value := range all {
		if err := t.read(bone, value); err != nil {
			return fmt.Errorf("%s: %w", bone, err)
		}
	}
	return nil
}

func (t *Turns) read(bone string, value json.RawMessage) error {
	if bone == "hips" {
		return json.Unmarshal(value, &t.Hips)
	}
	if bone == "open" {
		return json.Unmarshal(value, &t.Open)
	}
	var by float64
	err := json.Unmarshal(value, &by)
	t.By[bone] = by
	return err
}

// Takes is how long a clip is, in milliseconds.
func (c Clip) Takes() float64 {
	var all float64
	for _, s := range c {
		all += s.Takes
	}
	return all
}

// Lands is how far into a clip it hits, or 0 if it never does.
func (c Clip) Lands() float64 {
	var at float64
	for _, s := range c {
		at += s.Takes
		if s.Mark == "hit" {
			return at
		}
	}
	return 0
}

// At is the pose someone's in, part of the way through a clip. from is how they were when it
// began.
func (p *Puppet) At(clip Clip, from Turns, now float64) Turns {
	for _, s := range clip {
		to := p.Pose(s.Pose)
		if now < s.Takes {
			return Between(from, to, Ease(now/s.Takes))
		}
		now -= s.Takes
		from = to
	}
	return from
}

// Ease starts and stops gently.
func Ease(t float64) float64 {
	t = min(1, max(0, t))
	return t * t * (3 - 2*t)
}
