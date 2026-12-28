package main

import (
	"cmp"
	"math"
	"slices"
)

// A timeline plays scheduled changes in order. Only its clock advances during
// playback. Planning the next command starts with an independent, empty queue.
type timeline struct {
	beats       []beat
	clock, ends float64
}

type beat struct {
	at float64
	do func()
}

// advance uses stage time so camera slow motion also slows the action.
// A trailing pause can keep the scene running after its last beat.
func (t *timeline) advance(dt float64) bool {
	t.clock += dt
	t.playUntil(t.clock)
	return t.clock >= t.ends
}

// Skipping drains the same queue without changing the animation clock.
func (t *timeline) playOut() { t.playUntil(math.Inf(1)) }

func (t *timeline) playUntil(until float64) {
	for len(t.beats) > 0 && t.beats[0].at <= until {
		do := t.beats[0].do
		t.beats[0] = beat{} // release the closure as soon as it runs
		t.beats = t.beats[1:]
		do()
	}
}

// A sequence builds the queue for a scene. Playback only needs the finished
// timeline, so the authoring cursor never doubles as a clock.
type sequence struct {
	beats        []beat
	cursor, ends float64
}

// A step starts now and occupies the given duration. Use then for an
// instantaneous change, or later to overlap an effect with another step.
func (p *sequence) step(ms float64, start func()) {
	p.then(start)
	p.wait(ms)
}

func (p *sequence) then(do func()) { p.later(0, do) }

func (p *sequence) wait(ms float64) {
	p.cursor += ms
	p.ends = max(p.ends, p.cursor)
}

func (p *sequence) later(ms float64, do func()) {
	at := p.cursor + ms
	p.beats = append(p.beats, beat{at, do})
	p.ends = max(p.ends, at)
}

// Overlaps can put beats out of order. Keep insertion order for tied beats.
func (p *sequence) finish() timeline {
	slices.SortStableFunc(p.beats, func(x, y beat) int { return cmp.Compare(x.at, y.at) })
	return timeline{beats: p.beats, ends: p.ends}
}
