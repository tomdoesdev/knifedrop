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

// lists is whether a list of deeds has a kind of deed in it.
func (h hooks) lists(when When, kind func(deed) bool) bool {
	return slices.ContainsFunc(h.does[when], kind)
}

func (h hooks) stops(when When) bool { return h.lists(when, func(d deed) bool { return d.stops }) }

func (a Aura) lists(when When, kind func(deed) bool) bool {
	return slices.ContainsFunc(a.parts, func(p part) bool { return p.lists(when, kind) })
}

// stops is whether it can stop something.
func (a Aura) stops(when When) bool {
	return slices.ContainsFunc(a.parts, func(p part) bool { return p.stops(when) })
}

// stopper is the first thing of someone's that would stop something, if anything would.
func (f *Fight) stopper(who Subject, when When) (reaction, bool) {
	m := f.about(who, 0)
	for _, a := range f.Auras(who) {
		for _, p := range a.parts {
			if r, found := f.readyToStop(who, reaction{aura: a.Aura, part: p}, when, m); found {
				return r, true
			}
		}
	}
	return reaction{}, false
}

// readyToStop is the first source of an aura that can still react this turn.
func (f *Fight) readyToStop(who Subject, r reaction, when When, m moment) (reaction, bool) {
	if !r.part.stops(when) {
		return reaction{}, false
	}
	return find(f.goes(who, r), func(each reaction) bool {
		m.stacks = f.stacksFor(who, each)
		return f.wouldReact(who, each, m)
	})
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
		f.stopIt(who, r, when, f.about(who, 0))
	}
	return found
}

func (f *Fight) stopIt(who Subject, r reaction, when When, m moment) {
	m.stacks = f.stacksFor(who, r)
	f.reacts(who, r, when, m)
}
