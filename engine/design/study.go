// Package design exposes author diagnostics separately from the player API.
package design

import (
	"errors"
	"fmt"
	core "knifedrop/content"
	"knifedrop/engine"
	"knifedrop/engine/internal/dungeon"
	"knifedrop/engine/internal/luck"
	"knifedrop/engine/internal/run"
)

type Candidate = dungeon.Assessment
type Query struct {
	Seed                      uint64
	Class, Chapter, Encounter string
	Phase                     int
}

// Deals follows the game's independent layout stream through earlier phases.
// Neither an actual player save nor a campaign profile is needed.
func Deals(p *core.Pack, q Query) ([]Candidate, error) {
	ch, ok := p.Chapters[q.Chapter]
	if !ok || q.Phase < 1 || q.Phase > len(ch.Phases) {
		return nil, errors.New("select an existing chapter and phase")
	}
	stream := luck.Stream(q.Seed)
	rng := luck.Stream(stream.Next())
	var rows []Candidate
	for i, ph := range ch.Phases[:q.Phase] {
		_, attempts, err := dungeon.Compare(p, ph, &rng)
		if err != nil {
			return attempts, fmt.Errorf("phase %d: %w", i+1, err)
		}
		rows = attempts
	}
	return rows, nil
}

type Result struct {
	Outcome   engine.Decision
	HP, Turns int
	Steps     []engine.Event
	Trace     []string
}

// The trial player sees legal choices and their forecasts. A bounded
// inconclusive trial is useful evidence too. It is never labelled a win.
func Trial(p *core.Pack, q Query) (Result, error) {
	report, err := trial(p, q)
	if fault, ok := errors.AsType[*run.Fault](err); ok {
		err = fault.Unwrap() // a player never sees this, and an author has to
	}
	return report, err
}

func trial(p *core.Pack, q Query) (Result, error) {
	r, err := run.Trial(p, engine.Start{Seed: q.Seed, Class: q.Class, Chapter: q.Chapter}, q.Encounter)
	if err != nil {
		return Result{}, err
	}
	var report Result
	for range 64 {
		v := r.View()
		if v.Combat == nil {
			break
		}
		report.Turns = v.Combat.Turn
		if err := report.move(r, v); err != nil {
			return report, err
		}
	}
	final := r.View()
	report.HP, report.Outcome = final.HP, final.Decision
	return report, nil
}

func (report *Result) move(r *engine.Run, v engine.View) error {
	c, err := best(r)
	if err != nil {
		return err
	}
	steps, err := r.Play(c)
	if err != nil {
		return err
	}
	report.Trace = append(report.Trace, engine.Labels(v, []engine.Command{c})[0])
	for _, step := range steps {
		report.Steps = append(report.Steps, step.Event)
	}
	return nil
}

func candidate(c engine.Command) bool { return c.Action == "play" || c.Action == "charge" }
func best(r *engine.Run) (engine.Command, error) {
	choices := r.Choices()
	best, score := choices[0], -1<<30
	// At a pending pick no play is eligible, so the first offer is retained.
	for _, c := range choices {
		if !candidate(c) {
			continue
		}
		f, err := r.Forecast(c)
		if err != nil {
			return best, err
		}
		n := scorePlay(f)
		if n > score {
			best, score = c, n
		}
	}
	return best, nil
}

// ScorePlay counts immediate health loss across the whole line, including
// a sweep with no chosen target. A pending pick leaves the enemy turn
// unknown, so only the immediate effects can contribute in that case.
func scorePlay(f engine.Forecast) int {
	score := 0
	for _, foe := range f.Foes {
		score += foe.Loss
	}
	if !f.Uncertain {
		score -= f.Incoming
	}
	return score
}
