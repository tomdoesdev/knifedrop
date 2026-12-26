package sim

// Overexerting locks some of the pips on your exertion bar, so you've less to use until they
// come back. That gets faster every turn, unless you overexert again. If you lock them all, you
// lose a turn, and then you have the whole bar again.

// Bar is how many pips you have, whether or not you can use them now.
func (f *Fight) Bar() int { return BarSize + f.extra(You, ExtraPips) }

// Limit is how many pips you can use before you overexert.
func (f *Fight) Limit() int { return f.Bar() - f.Locked }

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
	f.Locked += n
	f.eased = 0
	f.Winded = f.Limit() == 0
	f.emit(Event{Kind: PipsLocked, Amount: n, Blocked: f.Limit()})
}

// recoverBar is the breath you get back as a turn starts. After a turn you lost, it's all of it.
func (f *Fight) recoverBar() {
	f.Exertion = max(0, f.Exertion-f.breath)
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
	if f.Limit() == 0 {
		return 0
	}
	return max(0, f.Locked-f.eased-1)
}
