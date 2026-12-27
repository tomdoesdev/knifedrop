package sim

import (
	"errors"
	"slices"
)

// You can put some cards in the line. There are three kinds:
//
//   - A trap waits in an empty rank, for whoever you move there.
//   - A strike lands on a rank next turn, whoever's there by then.
//   - Something that stands stays in an empty rank, and does something each turn to
//     the ranks on either side, until an enemy ends up where it is.
//
// Only effects and the ground put any of these in your deck. None of them count as
// attacks, because it isn't you doing the hitting.

// Placed is a card you've put in the line.
type Placed struct {
	Num  int    `json:"num"` // no two in a run are the same
	Card CardID `json:"card"`
	At   Rank   `json:"at"`
	Left int    `json:"left,omitempty"` // turns until it lands, if it's a strike
	Growth
}

// Kind is what it does, with everything you've done to the card.
func (p Placed) Kind() CardKind { return p.of(p.Card) }

// asCard is the card it was.
func (p Placed) asCard() Card { return Card{ID: p.Card, Num: p.Num, Growth: p.Growth} }

// blow is what one of them does to an enemy.
type blow struct {
	use
	text string
}

var (
	ErrNoRoom    = errors.New("that needs an empty rank")
	ErrNoShift   = errors.New("you need an effect that lets you move something you have placed")
	ErrNotPlaced = errors.New("you haven't placed that")
	ErrNotTaken  = errors.New("you can only use Lightning on yourself, and only when you have exertion to recover")
)

// Sets says whether this can go in an empty rank.
func (c CardKind) Sets() bool { return c.blow() != nil }

// Strikes says whether it lands on a rank, whoever's there.
func (c CardKind) Strikes() bool { return c.strikes != nil }

// Does says what it does once it's in the line.
func (p Placed) Does() string {
	k := p.Kind()
	does := k.blow().text
	switch {
	case k.strikes != nil:
		return does + " to the enemy there next turn"
	case k.stands != nil:
		return does + " each turn to the enemy on each side"
	}
	return does + " to the next enemy you move there"
}

func (c CardKind) blow() *blow {
	switch {
	case c.springs != nil:
		return c.springs
	case c.strikes != nil:
		return c.strikes
	}
	return c.stands
}

// land does it to whoever's in a rank, if anyone is.
func (b blow) land(f *Fight, from CardID, at Rank, bonus Sum) {
	if f.whoIsAt(at) == You {
		return
	}
	f.withBonus(bonus, func() {
		f.as(source{name: string(from)}, func() { b.happen(f, at) })
	})
}

// canSet is whether there's room for something that waits or stands. Two can't share
// a rank.
func (f *Fight) canSet(at Rank) bool {
	return at >= 0 && !at.Waiting() && f.enemyAt(at) < 0 && f.standingAt(at) < 0
}

// standingAt is anything in a rank apart from a strike.
func (f *Fight) standingAt(at Rank) int {
	return slices.IndexFunc(f.Placed, func(p Placed) bool { return p.At == at && p.Kind().strikes == nil })
}

// checkTarget is whether you could aim a card at a rank: at whoever's there, or at the
// rank itself.
func (f *Fight) checkTarget(card CardKind, at Rank) error {
	switch {
	case card.timed:
		return f.canTime(at)
	case card.passes:
		return f.canStepPast(at)
	case card.strikes != nil && at >= 0 && !at.Waiting():
	case card.stands != nil && !f.canSet(at):
		return ErrNoRoom
	case !f.canAim(at) && (!card.Sets() || !f.canSet(at)):
		return ErrNoTarget
	}
	return nil
}

// orSet is for a trap that does something to an enemy, or waits for one.
func orSet(hit func(*Fight, Rank)) func(*Fight, Rank) {
	return func(f *Fight, target Rank) {
		if f.enemyAt(target) >= 0 {
			hit(f, target)
		} else {
			f.set(target)
		}
	}
}

// set puts the card you're playing in a rank, if there's room.
func (f *Fight) set(at Rank) {
	if f.canSet(at) {
		f.putInLine(at, 0)
	}
}

func (f *Fight) putInLine(at Rank, turns int) {
	f.Made++
	f.Placed = append(f.Placed, Placed{Num: f.Made, Card: f.using.ID, At: at, Left: turns, Growth: f.using.Growth})
	e := cardEvent(CardPlaced, f.using)
	e.Target, e.Amount = at, turns
	f.emit(e)
}

// DelayedStrike keeps the targeting prompt and the actual landing time
// together when an effect lets the strike land immediately.
func (f *Fight) DelayedStrike(k CardKind) bool {
	return k.Strikes() && !f.wouldStop(You, beforeWaiting)
}

// callDown aims a strike at a rank. It lands next turn, unless you don't have to wait.
func (f *Fight) callDown(at Rank) {
	if f.stopped(You, beforeWaiting) {
		f.strikes(f.using, at)
		return
	}
	f.putInLine(at, 1)
}

// strikes is one of them landing.
func (f *Fight) strikes(card Card, at Rank) {
	k, m := card.Kind(), moment{them: f.whoIsAt(at), at: at}
	f.emit(Event{Kind: StrikeLanded, Name: k.Name, Who: m.them, Target: at})
	f.imbuing(card, func() {
		k.strikes.land(f, card.ID, at, f.strikeBonus())
		f.happens(You, onStrike, m)
	})
}

// strikeBonus is what all of your strikes get.
func (f *Fight) strikeBonus() Sum { return f.asks(You, beforeStrike, moment{}) }

func (f *Fight) placed(num int) int {
	return slices.IndexFunc(f.Placed, func(p Placed) bool { return p.Num == num })
}

// placedAct is as your turn starts: every strike that's due lands, and everything that
// stands does something. They wait for the second turn of a fight.
func (f *Fight) placedAct() {
	if f.Round == 1 {
		return
	}
	for _, p := range f.due() {
		if f.placed(p.Num) < 0 {
			continue // another one used it up
		}
		if f.takeTurn(p); f.settle() {
			return
		}
	}
}

// due is a turn passing for everything in the line, and what's ready to act after it.
func (f *Fight) due() []Placed {
	var ready []Placed
	for i := range f.Placed {
		p := &f.Placed[i]
		if p.Left = max(0, p.Left-1); p.Left == 0 {
			ready = append(ready, *p)
		}
	}
	return ready
}

// takeTurn is one of them acting by itself, so anything of yours can react.
func (f *Fight) takeTurn(p Placed) {
	f.imbuing(p.asCard(), func() {
		if f.act(p) {
			f.happens(You, onAct, moment{placed: p.Num})
		}
	})
}

// othersAct is everything else in the line joining in with one of them. Nothing reacts to
// that, or they'd never stop.
func (f *Fight) othersAct(num int) {
	for _, other := range slices.Clone(f.Placed) {
		if other.Num != num && f.placed(other.Num) >= 0 {
			f.act(other)
		}
	}
}

// act does what one of them does, and says whether it did anything. A trap only waits.
func (f *Fight) act(p Placed) bool {
	switch k := p.Kind(); {
	case k.strikes != nil:
		takeOut(&f.Placed, f.placed(p.Num))
		f.strikes(p.asCard(), p.At)
	case k.stands != nil:
		f.emit(Event{Kind: PlacedActed, Name: k.Name, Target: p.At})
		for _, at := range []Rank{p.At - 1, p.At + 1} {
			f.imbuing(p.asCard(), func() { k.stands.land(f, p.Card, at, nil) })
		}
	default:
		return false
	}
	return true
}

// springs sets off a trap, if you've just moved someone onto it. They'd have seen it
// if they'd gone there by themselves.
func (f *Fight) springs(at Rank) {
	i := f.standingAt(at)
	if i < 0 || f.enemyAt(at) < 0 || f.Placed[i].Kind().springs == nil {
		return
	}
	p := takeOut(&f.Placed, i)
	f.tell(f.whoIsAt(at), Event{Kind: TrapSprung, Target: at, Text: p.Kind().Name})
	f.imbuing(p.asCard(), func() { p.Kind().springs.land(f, p.Card, at, nil) })
}

// trample knocks down anything that's standing where an enemy is.
func (f *Fight) trample() {
	for _, p := range slices.Clone(f.Placed) {
		if p.Kind().stands == nil || f.enemyAt(p.At) < 0 {
			continue
		}
		takeOut(&f.Placed, f.placed(p.Num))
		f.tell(f.whoIsAt(p.At), Event{Kind: PlacedLost, Target: p.At, Text: p.Kind().Name})
	}
}

// claimed is whether you've stopped enemies from stepping into a rank.
func (f *Fight) claimed(at Rank) bool {
	return slices.ContainsFunc(f.Placed, func(p Placed) bool { return p.At == at }) && f.wouldStop(You, beforeTrampled)
}

func (f *Fight) canShift(c Command) error {
	i, reach := f.placed(c.Index), Rank(f.ask(beforeShift))
	switch {
	case reach == 0:
		return ErrNoShift
	case f.QuickUsed:
		return ErrQuickUsed
	case i < 0:
		return ErrNotPlaced
	case max(c.Target-f.Placed[i].At, f.Placed[i].At-c.Target) > reach:
		return ErrNoRoom
	case f.Placed[i].Kind().strikes != nil && c.Target >= 0 && !c.Target.Waiting() && c.Target != f.Placed[i].At, f.canSet(c.Target):
		return nil
	}
	return ErrNoRoom
}

// shift moves something you've put in the line.
func (f *Fight) shift(c Command) {
	p := &f.Placed[f.placed(c.Index)]
	p.At, f.QuickUsed = c.Target, true
	f.emit(Event{Kind: PlacedMoved, Name: p.Kind().Name, Target: p.At})
}

// waysToShift is everything in the line, moved to every rank.
func (f *Fight) waysToShift() []Command {
	var all []Command
	for _, p := range f.Placed {
		for at := range Rank(Ranks) {
			all = append(all, Command{Kind: Shift, Index: p.Num, Target: at})
		}
	}
	return all
}

// carryOn brings what was still going when the last fight ended. If someone's standing
// where it was, it goes in the nearest gap.
func (f *Fight) carryOn(from []Placed) {
	for _, p := range from {
		if p.Kind().stands != nil && !f.canSet(p.At) {
			at, free := freeRank(f.Enemies, func(at Rank) bool { return f.standingAt(at) >= 0 })
			if !free {
				continue
			}
			p.At = at
		}
		f.Placed = append(f.Placed, p)
	}
}

// stillGoing is what will be there when the next fight starts. The ground's own traps
// stay where they were.
func (f *Fight) stillGoing() []Placed {
	return slices.DeleteFunc(slices.Clone(f.Placed), func(p Placed) bool { return p.Kind().Ground })
}
