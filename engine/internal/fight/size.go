package fight

import (
	"slices"

	core "knifedrop/content"
	"knifedrop/engine/player"
)

// Size is how big a hit will be. Fixed changes come first, whoever makes
// them, and then the percentages together. So the order of your equipment
// never matters, and two halves never add up to more than one whole.
type size struct {
	parts   *player.Sum
	before  int // what every script gets, so that their order never matters
	uses    []use
	percent []int // places in uses
	stop    int   // the same, or -1
}

// A use is one effect that heard the attack, and how much it changed it. An
// effect that isn't due yet changed nothing, but still counts the attack.
type use struct {
	listener
	when   string
	acted  bool
	change int
}

// The attacker's effects and then the other side's. Nothing here changes the
// fight, so the same rule gives the number on a move that's still to come.
func (t *Resolver) size(at trigger, attacker, victim ID, parts *player.Sum) ([]use, error) {
	s := size{parts: parts, before: max(0, parts.Total()), stop: -1}
	for _, side := range [2]trigger{{when: "power", self: attacker}, {when: "incoming", self: victim}} {
		at.when, at.self = side.when, side.self
		if err := s.ask(t, at); err != nil {
			return nil, err
		}
	}
	s.finish()
	return s.uses, nil
}

func (s *size) ask(t *Resolver, at trigger) error {
	for _, l := range t.listeners(at) {
		if !t.ready(at, l) {
			continue
		}
		if err := s.hear(t, at, l); err != nil {
			return err
		}
	}
	return nil
}

func (s *size) hear(t *Resolver, at trigger, l listener) error {
	due := s.due(t, l)
	s.uses = append(s.uses, use{listener: l, when: at.when})
	if !due {
		return nil
	}
	req, err := t.request(at, l, s.before)
	if err != nil || req.Op == "" {
		return err
	}
	s.add(req)
	return nil
}

// Due also looks at what has already heard this hit. A die that you borrowed
// can pay twice, and the fight only counts once the hit has landed.
func (s *size) due(t *Resolver, l listener) bool {
	earlier, acted := 0, false
	for _, u := range s.uses {
		if u.id == l.id && u.index == l.index {
			earlier, acted = earlier+1, acted || u.acted
		}
	}
	return t.due(l, earlier) && !t.limitReached(l) && (l.effect.Limit == "" || !acted)
}

func (s *size) add(req core.Request) {
	a, last := core.ActionOf(req.Op), len(s.uses)-1
	u := &s.uses[last]
	u.acted = true
	switch {
	case a.Fixed != 0:
		u.change = a.Fixed * req.Amount
		s.parts.Add(u.source, u.when, u.change)
	case a.Percent != 0:
		u.change = a.Percent * req.Amount
		s.percent = append(s.percent, last)
	case s.stop < 0:
		s.stop = last
	}
}

// Each percentage is of the same number. Give every source its own part of
// the rounded result, so that the parts still add up.
func (s *size) finish() {
	s.excess(max(0, -s.parts.Total()))
	base, total := s.parts.Total(), 100
	for _, i := range s.percent {
		u := &s.uses[i]
		total += u.change
		u.change = base*max(0, total)/100 - s.parts.Total()
		s.parts.Add(u.source, u.when, u.change)
	}
	if s.stop >= 0 {
		u := &s.uses[s.stop]
		stopped := -s.parts.Total()
		s.parts.Add(u.source, "stop", stopped)
		for i := range s.uses {
			s.uses[i].change = 0 // the rest came to nothing, so they keep it
		}
		u.change = stopped
	}
}

// A hit never goes below nothing. What the last effects had left over wasn't
// needed, so they keep it.
func (s *size) excess(n int) {
	s.parts.Add(0, "minimum", n)
	for i := len(s.uses) - 1; i >= 0; i-- {
		u := &s.uses[i]
		if u.change < 0 && !slices.Contains(s.percent, i) {
			back := min(n, -u.change)
			u.change, n = u.change+back, n-back
		}
	}
}

// CountAttack counts one that really happened, for what has a number of uses.
// The attack may have ended the fight, and then nothing counts any more.
func (t *Resolver) countAttack(uses []use, parent int) error {
	for _, u := range uses {
		if t.over() {
			return nil
		}
		t.count(u.listener)
		if u.change == 0 {
			continue
		}
		t.markUsed(u.listener)
		if err := t.fadeAfterUse(u.listener, max(u.change, -u.change), parent); err != nil {
			return err
		}
	}
	return nil
}
