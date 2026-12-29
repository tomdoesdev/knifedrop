package sim

import "slices"

// Some auras stop something before it happens, such as Aegis stopping an attack. These are the
// moments they can do that, and stop() in the list is what does it.
//
// What stops it is that stop() is there, and not doing it. So the rules can look ahead, and show
// you what would happen, without anything happening. The rest of the list only happens when it
// really does stop something, such as using up a stack.

const (
	beforeHurting When = "before_hurting" // their attack is about to hit you
	beforeHurt    When = "before_hurt"    // an attack is about to hit them, or you
	beforeAct     When = "before_act"     // an enemy's clock is about to move
	beforeStep    When = "before_step"    // they're about to move themselves
	beforeMoved   When = "before_moved"   // you're about to move them
	beforeGuard   When = "before_guard"   // they're about to guard another enemy, or go on guarding them
	beforeReeling When = "before_reeling" // you've broken their attack, so they're about to reel

	// These are only for you.
	beforeLock     When = "before_lock"     // overexerting is about to lock some of your pips
	beforeAgain    When = "before_again"    // you've overexerted, and an attack is about to happen again
	beforeWaiting  When = "before_waiting"  // a strike of yours is about to wait for next turn
	beforeFade     When = "before_fade"     // your turn's starting, so your block is about to go
	beforeTrampled When = "before_trampled" // an enemy's about to step where you've put something
)

var stoppable = []When{beforeHurting, beforeHurt, beforeAct, beforeStep, beforeMoved, beforeGuard, beforeReeling, beforeLock, beforeAgain, beforeWaiting, beforeFade, beforeTrampled}

// The loader requires stop() in every interception, so the same hook
// lookup works for both planning and execution.
func (a Aura) listens(when When) bool { return a.listensFor(when, "") }

// Definitions can be validated without a holder. Combat hints must match
// the same side as dispatch, even for mixed grants on a single aura.
func (a Aura) listensFor(when When, on holder) bool {
	return slices.ContainsFunc(a.parts, func(p part) bool { return p.only.counts(on) && p.on[when] != nil })
}

func (a AuraOn) listens(when When) bool { return a.Aura.listensFor(when, a.on) }

// The first eligible source in grant order wins. Return its prepared
// moment so execution never repeats a Lua condition or pays twice.
func (f *Fight) stopper(who Subject, when When) (reactionStep, moment) {
	all := f.reactions(who, when)
	if len(all) == 0 {
		return reactionStep{}, moment{}
	}
	m := f.about(who, 0)
	for _, r := range all {
		s := reactionStep{when, who, r}
		if ready, ok := s.prepare(f, m); ok {
			return s, ready
		}
	}
	return reactionStep{}, moment{}
}

// Looking ahead leaves a once-per-turn activation intact.
func (f *Fight) wouldStop(who Subject, when When) bool {
	s, _ := f.stopper(who, when)
	return s.part != nil
}

func (f *Fight) stopped(who Subject, when When) bool {
	s, m := f.stopper(who, when)
	if s.part == nil {
		return false
	}
	s.fire(f, m)
	return true
}
