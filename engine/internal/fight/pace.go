package fight

import (
	"knifedrop/engine/internal/fight/state"
)

// Due says if this is the time that counts, after some that the fight hasn't
// counted yet.
func (t *Resolver) due(l listener, earlier int) bool {
	return (t.tally(l).Seen+earlier+1)%l.effect.Often() == 0
}

// CountMoment counts one and says if this one is due.
func (t *Resolver) countMoment(l listener) bool {
	due := t.due(l, 0)
	t.count(l)
	return due
}

// Count keeps going even while a limit holds the effect back.
func (t *Resolver) count(l listener) {
	if l.effect.Often() > 1 {
		t.note(l, func(n *state.Tally) { n.Seen = (n.Seen + 1) % l.effect.Often() })
	}
}

// LimitReached says if a limit is used up. A limit for each card lasts no longer
// than one decision, so the fight doesn't have to remember it.
func (t *Resolver) limitReached(l listener) bool {
	switch l.effect.Limit {
	case "card":
		return t.played[effectKey{l.id, l.index}]
	case "":
		return false
	}
	return t.tally(l).Spent(l.effect.Limit, t.Combat.Turn)
}

// MarkUsed is the moment that an effect really happens. Remember it first, so that
// what follows can't set off the same effect again.
func (t *Resolver) markUsed(l listener) {
	switch l.effect.Limit {
	case "card":
		if t.played == nil {
			t.played = map[effectKey]bool{}
		}
		t.played[effectKey{l.id, l.index}] = true
	case "turn", "fight":
		t.note(l, func(n *state.Tally) { n.Used = t.Combat.Turn })
	}
}

// An effectKey is one effect of one thing. Two copies never share it.
type effectKey struct {
	id    ID
	index int
}

func (t *Resolver) tally(l listener) state.Tally {
	return t.Combat.Tally(l.id, l.index)
}

func (t *Resolver) note(l listener, change func(*state.Tally)) {
	change(t.Combat.Note(l.id, l.index))
}
