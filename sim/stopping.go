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
	beforeReeling When = "before_reeling" // you've broken their attack, so they're about to reel

	// These are only for you.
	beforeLock     When = "before_lock"     // overexerting is about to lock some of your pips
	beforeAgain    When = "before_again"    // you've overexerted, and an attack is about to happen again
	beforeWaiting  When = "before_waiting"  // a strike of yours is about to wait for next turn
	beforeFade     When = "before_fade"     // your turn's starting, so your block is about to go
	beforeTrampled When = "before_trampled" // an enemy's about to step where you've put something
)

var stoppable = []When{beforeHurting, beforeHurt, beforeAct, beforeStep, beforeMoved, beforeReeling, beforeLock, beforeAgain, beforeWaiting, beforeFade, beforeTrampled}

// The loader requires stop() in every interception, so the same hook
// lookup works for both planning and execution.
func (a Aura) listens(when When) bool {
	return slices.ContainsFunc(a.parts, func(p part) bool { return p.on[when] != nil })
}

// Only the first eligible source intercepts an action. Looking ahead must
// leave its once-per-turn allowance intact.
func (f *Fight) stopper(who Subject, when When) (reaction, bool) {
	m := f.about(who, 0)
	for _, r := range f.reactions(who, when) {
		m.stacks = f.stacksFor(who, r)
		if f.wouldReact(who, r, m) {
			return r, true
		}
	}
	return reaction{}, false
}

// wouldStop is whether anything of someone's would stop something. Nothing happens.
func (f *Fight) wouldStop(who Subject, when When) bool {
	_, found := f.stopper(who, when)
	return found
}

// stopped is whether anything of someone's stops something. If so, whatever comes with that
// happens too.
func (f *Fight) stopped(who Subject, when When) bool {
	r, found := f.stopper(who, when)
	if found {
		f.reactSource(who, r, when, f.about(who, 0))
	}
	return found
}
