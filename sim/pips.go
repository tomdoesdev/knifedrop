package sim

// Overexerting locks some of the pips on your exertion bar, so you've less to use until they
// come back. That gets faster every turn, unless you overexert again. If you lock them all, you
// lose a turn, and then you have the whole bar again.

// Limit is how many pips you can use before you overexert.
func (f *Fight) Limit() int { return BarSize - f.Locked }

// Locks is how many pips overexerting now would lock, if it doesn't kill anyone.
func (f *Fight) Locks() int {
	if f.wouldStop(You, beforeLock) {
		return 0
	}
	return min(lockSize, f.Limit())
}

// tireOut is what overexerting does to the bar. The pips that lock are some of the ones you've
// just filled. If you've killed someone, or nothing tires you, they're empty instead.
func (f *Fight) tireOut(killed bool) {
	f.Exertion = max(0, f.Limit()-lockSize)
	f.temporaryExertion = min(f.temporaryExertion, f.Exertion)
	switch {
	case killed:
		f.emit(Event{Kind: BreathKept, Text: "You defeated an enemy, so you don't tire"})
	case f.stopped(You, beforeLock):
		f.emit(Event{Kind: BreathKept, Text: "You don't tire"})
	default:
		f.lock(f.Locks())
	}
}

func (f *Fight) lock(n int) {
	f.history.record(func(t *TurnFacts) { t.Locked += n })
	f.Locked += n
	f.eased = 0
	f.Winded = f.Limit() == 0
	f.emit(Event{Kind: PipsLocked, Amount: n, Blocked: f.Limit()})
}

// tireForTurn tracks only the points that fit. A full bar leaves no
// room for a new penalty and should earn no extra recovery next turn.
func (f *Fight) tireForTurn(n int) {
	before := f.Exertion
	f.tire(n)
	f.temporaryExertion += f.Exertion - before
}

// Return temporary exertion before new turn effects need the space.
// Ordinary recovery still happens after those effects.
func (f *Fight) expireTemporaryExertion() {
	if f.temporaryExertion > 0 {
		f.recoverExertion(f.temporaryExertion)
		f.temporaryExertion = 0
	}
}

// recoverExertion restores ordinary spending first. Once the bar falls
// into the temporary portion, later spending can't bring that cost back.
func (f *Fight) recoverExertion(n int) int {
	n = min(n, f.Exertion)
	f.history.record(func(t *TurnFacts) { t.Recovered += n })
	f.Exertion -= n
	f.temporaryExertion = min(f.temporaryExertion, f.Exertion)
	return n
}

// recoverBar is the breath you get back as a turn starts. After a turn you lost, it's all of it.
func (f *Fight) recoverBar() {
	f.recoverExertion(f.breath)
	if back := f.Locked - f.NextLocked(); back > 0 {
		f.Locked -= back
		f.eased++
		whole := ""
		if f.Locked == 0 {
			whole = "You can use all of it again"
		}
		f.emit(Event{Kind: PipsBack, Amount: back, Blocked: f.Limit(), Text: whole})
	}
}

// NextLocked is how many pips will still be locked next turn, if you don't overexert.
func (f *Fight) NextLocked() int {
	return countIf(f.Limit() != 0, max(0, f.Locked-f.eased-1))
}
