package sim

// Overexerting locks some of the pips on your exertion bar until the fight ends. A few never
// lock. Once they're all you have, overexerting costs you your next turn instead.

// overexertion is how much it costs. Lua sets it, and the last one it reads counts, so
// testing content can have its own.
type overexertion struct {
	locks  int // how many pips, each time
	leaves int // how many never lock
}

func (in *interpreter) readOverexertion(d *definition) {
	d.text("name") // which is only for whoever's reading the file
	in.overexertion = overexertion{locks: d.number("locks", 0), leaves: d.number("leaves", 1)}
	d.need("locks", "leaves")
	d.reject(in.overexertion.leaves > BarSize, "leaves can be at most %d, which is the whole bar", BarSize)
}

// Limit is how many pips you can use before you overexert.
func (f *Fight) Limit() int { return BarSize - f.Locked }

// lockable is how many pips could still lock.
func (f *Fight) lockable() int { return max(0, f.Limit()-f.Catalog.overexertion.leaves) }

// Locks is how many pips overexerting now would lock, if it doesn't kill anyone.
func (f *Fight) Locks() int {
	if f.wouldStop(You, beforeLock) {
		return 0
	}
	return min(f.Catalog.overexertion.locks, f.lockable())
}

// CostsATurn is whether overexerting now would lose you your next turn, if it doesn't kill anyone.
func (f *Fight) CostsATurn() bool { return f.lockable() == 0 && !f.wouldStop(You, beforeLock) }

// tireOut is what overexerting does to the bar. The pips that lock are some of the ones you've
// just filled. If you've killed someone, or nothing tires you, they're empty instead.
func (f *Fight) tireOut(killed bool) {
	f.Exertion = max(0, f.Limit()-f.Catalog.overexertion.locks)
	switch {
	case killed:
		f.emit(Event{Kind: BreathKept, Text: "You defeated an enemy, so you don't tire"})
	case f.stopped(You, beforeLock):
		f.emit(Event{Kind: BreathKept, Text: "You don't tire"})
	case f.lockable() == 0:
		f.Exertion, f.Winded = 0, true
		f.emit(Event{Kind: OutOfBreath})
	default:
		f.lock(f.Locks())
	}
}

func (f *Fight) lock(n int) {
	f.history.record(func(t *TurnFacts) { t.Locked += n })
	f.Locked += n
	f.emit(Event{Kind: PipsLocked, Amount: n, Blocked: f.Limit()})
}

// recoverExertion says how much came back, which is never more than you've used.
func (f *Fight) recoverExertion(n int) int {
	n = min(n, f.Exertion)
	f.history.record(func(t *TurnFacts) { t.Recovered += n })
	f.Exertion -= n
	return n
}
