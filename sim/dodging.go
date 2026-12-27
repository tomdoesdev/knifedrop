package sim

import (
	"errors"
	"slices"
)

// There are two ways for an attack not to touch you. Fleet Footwork is getAway, and it
// happens by itself. The other is Blinding whoever's making it, so that they miss.
//
// Anything can Blind someone for their next attack, whenever that is. But a card that only
// Blinds them for this turn has to be timed, because it's no use on anyone who isn't about
// to attack.

var (
	ErrNotComing = errors.New("that enemy isn't about to hit you")
	ErrAtFront   = errors.New("that enemy is already at the front")
	ErrPinned    = errors.New("you're Immobilized, so you can't move")
)

// blinds is whether it makes someone's attack miss.
func (it gift) blinds(c *content) bool { return c.auras[it.aura].stops(beforeHurting) }

// timed is whether it only Blinds them for this turn.
func (it gift) timed(c *content) bool { return it.blinds(c) && it.term.Turns == 1 }

// canTime is whether it's worth Blinding the enemy in a rank for only this turn.
func (f *Fight) canTime(at Rank) error {
	if !f.canAim(at) {
		return ErrNoTarget
	}
	e := f.Enemies[f.enemyAt(at)]
	switch {
	case e.reeling, e.move().Damage == 0, f.wouldStop(e.num, beforeHurting):
		return ErrNotComing
	case f.Lands(e) != 1 && !f.canPutOff(e):
		return ErrNotComing
	}
	return nil
}

// canPutOff is whether you could do it early, while they're still winding up.
func (f *Fight) canPutOff(e Enemy) bool { return e.move().turns() > 1 && f.answersTo(onBlindEarly) }

// answersTo is whether anything of yours reacts to a moment.
func (f *Fight) answersTo(when When) bool {
	return slices.ContainsFunc(f.Auras(You), func(a AuraOn) bool { return a.reactions(when) != nil })
}

// blindFor makes whoever's in a rank miss, if they're about to attack. If they aren't, something
// else happens.
func (f *Fight) blindFor(target Rank, it gift) {
	i := f.enemyAt(target)
	if i < 0 {
		return
	}
	e := f.Enemies[i]
	if f.Lands(e) != 1 {
		f.happens(You, onBlindEarly, f.about(e.num, 0))
		f.happens(You, onBlind, f.about(e.num, 0))
	} else {
		f.giveAura(e.num, it.aura, 1, it.term)
	}
}

// willMiss is whether the attack that's about to land won't hit you.
func (f *Fight) willMiss(e Enemy) bool {
	return f.wouldStop(e.num, beforeHurting) && e.Next().Damage > 0 && f.Lands(e) == 1
}

// miss is someone attacking you while they're Blinded, which uses some of it up.
func (f *Fight) miss(who Subject) {
	m := f.about(who, 0)
	f.stopped(who, beforeHurting)
	f.tell(who, Event{Kind: EnemyMissed, Target: m.at})
	f.happens(You, onDodge, m)
	f.happens(who, onMiss, m)
}

// dodgeRoom charges each attack card once, including free finishers. A multi-hit
// card is one commitment. Recovering breath cannot undo an attack already made.
func (f *Fight) dodgeRoom() int {
	room := f.Limit() - 1 - f.Exertion
	if f.answered(beforeDodgeRoom) {
		room = min(room, f.ask(beforeDodgeRoom)-f.dodgeCost)
	}
	return max(0, room)
}

// dodgeFor is how much damage you dodge for 1 exertion, or nothing if you can't.
func (f *Fight) dodgeFor() int {
	if f.wouldStop(You, beforeStep) {
		return 0
	}
	return f.ask(beforeDodge)
}

// getAway is Fleet Footwork: you get out of the way of as much of a hit as you've breath for,
// and it returns how much that was. It stops short of filling the bar, so dodging never
// overexerts you.
func (f *Fight) getAway(who Subject, n int, why Sum) int {
	each := f.dodgeFor()
	if each == 0 {
		return 0
	}
	price := (n + each - 1) / each // rounded up, so small hits add up
	if most := f.ask(beforeDodgeCost); most > 0 {
		price = min(price, most)
	}
	cost := min(price, f.dodgeRoom())
	if cost <= 0 {
		return 0
	}
	dodged := n
	if cost < price {
		dodged = cost * each
	}
	f.dodgeCost += cost
	f.Exertion += cost
	f.history.record(func(t *TurnFacts) { t.DodgePaid += cost; t.Peak = max(t.Peak, f.Exertion) })
	if dodged < why.total() {
		why = nil // the attack itself will say
	}
	f.tell(who, Event{Kind: AttackDodged, Amount: dodged, Blocked: cost, Sum: why})
	return dodged
}

// Footing is how much Fleet Footwork could still do for you this turn.
type Footing struct {
	Fleet   bool `json:"fleet"`
	Flat    bool `json:"flat"`    // you've lost it, and could get it back
	Pinned  bool `json:"pinned"`  // you'd have it, if you could move
	Damage  int  `json:"damage"`  // the most you've breath to dodge
	Attacks int  `json:"attacks"` // or how many, if you're weaving and it doesn't matter how hard they hit
}

// Footing is all empty if you don't fight that way.
func (f *Fight) Footing() Footing {
	each := f.dodgeFor()
	if each == 0 {
		return Footing{Flat: f.Has(You, flatFooted), Pinned: f.ask(beforeDodge) > 0}
	}
	room := f.dodgeRoom()
	if most := f.ask(beforeDodgeCost); most > 0 {
		return Footing{Fleet: true, Attacks: room / most}
	}
	return Footing{Fleet: true, Damage: room * each}
}

// stepPast is you getting to someone further back. You don't have a place in the line, so it's
// them who swaps with whoever's at the front.
func (f *Fight) stepPast(target Rank) { f.toFront(target, EnemyMoved) }

// canStepPast is whether you could get to someone who isn't at the front already.
func (f *Fight) canStepPast(at Rank) error {
	switch {
	case !f.canAim(at):
		return ErrNoTarget
	case f.wouldStop(You, beforeStep):
		return ErrPinned
	case at == 0:
		return ErrAtFront
	}
	return nil
}
