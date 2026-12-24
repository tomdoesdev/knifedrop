package sim

import (
	"errors"
	"fmt"
)

// There are two ways to dodge. Fleet Footwork is getAway, and it happens by itself. Slipping
// is a card.
//
// Slipping is letting someone's attack go past you, by giving them an aura that makes them miss.
// It only works as the attack's about to land, because you can't dodge something that hasn't
// started moving yet.

var (
	ErrNotComing = errors.New("they aren't about to hit you")
	ErrAtFront   = errors.New("they're already at the front")
)

// canDodge is whether you could slip what the enemy in a rank is doing.
func (f *Fight) canDodge(at Rank) error {
	if !f.canAim(at) {
		return ErrNoTarget
	}
	e := f.Enemies[f.enemyAt(at)]
	switch {
	case e.reeling, e.move().Damage == 0, f.Has(e.num, misses):
		return ErrNotComing
	case f.Lands(e) != 1 && !f.canPutOff(e):
		return ErrNotComing
	}
	return nil
}

// canPutOff is whether you could slip an attack early, while they're still winding up.
func (f *Fight) canPutOff(e Enemy) bool { return e.move().turns() > 1 && f.Has(You, neverStill) }

// dodge slips an attack, by giving whoever's making it an aura that makes them miss. If it isn't
// about to land, it's only put off.
func (f *Fight) dodge(target Rank, missing AuraID) {
	i := f.enemyAt(target)
	if i < 0 {
		return
	}
	e := f.Enemies[i]
	if f.Lands(e) != 1 {
		f.delay(target)
	} else {
		f.giveAura(e.num, missing, 1)
	}
	f.happens(You, onSlip, f.about(e.num, 0))
}

// willMiss is whether you've slipped the attack that's about to land.
func (f *Fight) willMiss(e Enemy) bool { return f.Has(e.num, misses) && f.Lands(e) == 1 }

// miss is an attack that you slipped. What comes of it is up to the aura that made it miss.
func (f *Fight) miss(who Subject) {
	m := f.about(who, 0)
	f.tell(who, Event{Kind: EnemyMissed, Target: m.at})
	f.happens(You, onDodge, m)
	f.happens(who, onMiss, m)
}

// getAway is Fleet Footwork: you get out of the way of as much of a hit as you've breath for,
// and it returns how much that was. It stops short of filling the bar, so dodging never
// overexerts you.
func (f *Fight) getAway(who Subject, n int) int {
	each := f.strength(You, dodges) // how much damage you dodge for 1 exertion
	if each == 0 {
		return 0
	}
	cost := min((n+each-1)/each, f.Limit()-1-f.Exertion) // rounded up, so small hits add up
	if cost <= 0 {
		return 0
	}
	dodged := min(n, cost*each)
	f.Exertion += cost
	f.tell(who, Event{Kind: AttackDodged, Amount: dodged, Blocked: cost})
	return dodged
}

// stepPast is you getting to someone further back. You don't have a place in the line, so it's
// them who swaps with whoever's at the front.
func (f *Fight) stepPast(target Rank) { f.toFront(target, EnemyMoved) }

// canStepPast is whether you could get to someone who isn't at the front already. They have to be
// one of so many enemies, however many gaps there are between them.
func (f *Fight) canStepPast(at Rank, reach int) error {
	switch {
	case !f.canAim(at):
		return ErrNoTarget
	case at == 0:
		return ErrAtFront
	case f.before(at) >= reach:
		return fmt.Errorf("they're too far back. You can only get to the first %d enemies", reach)
	}
	return nil
}
