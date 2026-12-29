package sim

import (
	"cmp"
	"errors"
	"slices"
)

// A strike lands next turn, even if its target moves. A standing card
// affects adjacent ranks each turn until an enemy knocks it over.

// Placed is a card you've put in the line.
type Placed struct {
	Num  int    `json:"num"` // no two in a run are the same
	Card CardID `json:"card"`
	At   Rank   `json:"at"`
	Left int    `json:"left,omitempty"` // turns until it lands, if it's a strike
	Growth
}

// Kind is what it does, with everything you've done to the card.
func (p Placed) kind(cat *Catalog) CardKind { return p.of(cat, p.Card) }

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
func (p Placed) Does(cat *Catalog) string {
	k := p.kind(cat)
	does := k.blow().text
	if k.strikes != nil {
		return does + " to the enemy there next turn"
	}
	return does + " each turn to the enemy on each side"
}

func (c CardKind) blow() *blow {
	return cmp.Or(c.strikes, c.stands)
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
	return slices.IndexFunc(f.Placed, func(p Placed) bool { return p.At == at && p.kind(f.Catalog).strikes == nil })
}

// Check the user before checking the destination. Even an untargeted
// ability can require movement. Forced movement of enemies is a separate
// check made when each deed runs, after earlier actions have resolved.
func (f *Fight) checkTarget(card CardKind, at Rank) error {
	if f.movementBlocked(card) {
		return ErrPinned
	}
	if !card.Targeted {
		return nil
	}
	if err := f.checkAim(card, at); err != nil {
		return err
	}
	if card.OnlyRanks != nil && !slices.Contains(card.OnlyRanks, at) {
		return ErrTooFar
	}
	return errorIf(card.canTarget != nil && !card.canTarget(f, at), ErrWrongTarget)
}

// A pass always involves moving the user. Other actions opt in
// with the same keyword, independently of whether they move an enemy.
func (f *Fight) movementBlocked(c CardKind) bool {
	return (c.passes || c.Has(Movement)) && f.wouldStop(You, beforeStep)
}

func (f *Fight) checkAim(card CardKind, at Rank) error {
	switch {
	case card.passes && at == 0 && f.canAim(at):
		return ErrAtFront
	case card.timed:
		return f.canTime(at)
	case card.strikes != nil && at >= 0 && !at.Waiting():
	case card.stands != nil && !f.canSet(at):
		return ErrNoRoom
	case !f.canAim(at) && (!card.Sets() || !f.canSet(at)):
		return ErrNoTarget
	}
	return nil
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
	e := cardEvent(f.Catalog, CardPlaced, f.using)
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
	k, m := card.kind(f.Catalog), moment{them: f.whoIsAt(at), at: at}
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
		f.act(p)
		f.happens(You, onAct, moment{placed: p.Num})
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

// act resolves a single card. Remove a strike before damage triggers
// other effects, so a reaction cannot resolve it a second time.
func (f *Fight) act(p Placed) {
	k := p.kind(f.Catalog)
	if k.strikes != nil {
		takeOut(&f.Placed, f.placed(p.Num))
		f.strikes(p.asCard(), p.At)
		return
	}
	f.emit(Event{Kind: PlacedActed, Name: k.Name, Target: p.At})
	for _, at := range []Rank{p.At - 1, p.At + 1} {
		f.imbuing(p.asCard(), func() { k.stands.land(f, p.Card, at, nil) })
	}
}

// trample knocks down anything that's standing where an enemy is.
func (f *Fight) trample() {
	for _, p := range slices.Clone(f.Placed) {
		if p.kind(f.Catalog).stands == nil || f.enemyAt(p.At) < 0 {
			continue
		}
		takeOut(&f.Placed, f.placed(p.Num))
		f.tell(f.whoIsAt(p.At), Event{Kind: PlacedLost, Target: p.At, Text: p.kind(f.Catalog).Name})
	}
}

// claimed is whether you've stopped enemies from stepping into a rank.
func (f *Fight) claimed(at Rank) bool {
	return slices.ContainsFunc(f.Placed, func(p Placed) bool { return p.At == at }) && f.wouldStop(You, beforeTrampled)
}

func (f *Fight) canShift(c aimInput) error {
	i, reach := f.placed(c.Num), Rank(f.ask(beforeShift))
	switch {
	case reach == 0:
		return ErrNoShift
	case f.UsedAbility:
		return ErrAbilityTurn
	case i < 0:
		return ErrNotPlaced
	case max(c.Target-f.Placed[i].At, f.Placed[i].At-c.Target) > reach:
		return ErrNoRoom
	case f.Placed[i].kind(f.Catalog).strikes != nil && c.Target >= 0 && !c.Target.Waiting() && c.Target != f.Placed[i].At, f.canSet(c.Target):
		return nil
	}
	return ErrNoRoom
}

// shift moves something you've put in the line. It takes the place of your ability this turn.
func (f *Fight) shift(c aimInput) {
	p := &f.Placed[f.placed(c.Num)]
	p.At, f.UsedAbility = c.Target, true
	f.emit(Event{Kind: PlacedMoved, Name: p.kind(f.Catalog).Name, Target: p.At})
}

// waysToShift is everything in the line, moved to every rank.
func (f *Fight) waysToShift() []Command {
	var all []Command
	for _, p := range f.Placed {
		for at := range Rank(Ranks) {
			all = append(all, Command{Kind: Shift, Num: p.Num, Target: at})
		}
	}
	return all
}

// carryOn brings what was still going when the last fight ended. If someone's standing
// where it was, it goes in the nearest gap.
func (f *Fight) carryOn(from []Placed) {
	for _, p := range from {
		if p.kind(f.Catalog).stands != nil && !f.canSet(p.At) {
			at, free := freeRank(f.Enemies, func(at Rank) bool { return f.standingAt(at) >= 0 })
			if !free {
				continue
			}
			p.At = at
		}
		f.Placed = append(f.Placed, p)
	}
}

// Absorbs is how much breath you'd get back for taking in a strike yourself, or 0 if
// you can't.
func (f *Fight) Absorbs(card Card) int {
	if card.kind(f.Catalog).strikes == nil {
		return 0
	}
	return min(f.Exertion, f.ask(beforeAbsorb))
}

func (f *Fight) absorb(c playInput) {
	card := takeOut(&f.Hand, cardIndex(f.Hand, c.Num))
	f.emit(cardEvent(f.Catalog, CardAbsorbed, card))
	f.calm(f.Absorbs(card))
	f.putAway(card)
}

// standing is the cards that are still standing in the line.
func (f *Fight) standing() []CardID {
	var all []CardID
	for _, p := range f.Placed {
		if p.kind(f.Catalog).stands != nil && !slices.Contains(all, p.Card) {
			all = append(all, p.Card)
		}
	}
	return all
}
