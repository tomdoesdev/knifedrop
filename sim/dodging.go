package sim

import (
	"errors"
	"slices"
)

// An attack doesn't touch you if you Blind whoever's making it, so that they miss.
//
// Anything can Blind someone for their next attack, whenever that is. But a card that only
// Blinds them for this turn has to be timed, because it's no use on anyone who isn't about
// to attack.

var (
	ErrNotComing = errors.New("that enemy isn't about to hit you")
	ErrAtFront   = errors.New("that enemy is already at the front")
	ErrPinned    = errors.New("you're Immobilized, so you can't move")
)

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
	return slices.ContainsFunc(f.Auras(You), func(a AuraOn) bool { return a.listens(when) })
}

// blindFor makes whoever's in a rank miss, if they're about to attack. If they aren't, something
// else happens.
func (f *Fight) blindFor(target Rank, d Deed) {
	i := f.enemyAt(target)
	if i < 0 {
		return
	}
	e := f.Enemies[i]
	if f.Lands(e) != 1 {
		f.happens(You, onBlindEarly, f.about(e.num, 0))
		f.happens(You, onBlind, f.about(e.num, 0))
	} else {
		f.giveAura(e.num, d.Aura, 1, d.Term)
	}
}

// willMiss is whether the attack that's about to land won't hit you.
func (f *Fight) willMiss(e Enemy) bool {
	return f.wouldStop(e.num, beforeHurting) && e.Next().Damage > 0 && f.Lands(e) == 1
}

// miss is someone attacking you while they're Blinded, which uses some of it up.
func (f *Fight) miss(who Subject) bool {
	m := f.about(who, 0)
	if !f.stopped(who, beforeHurting) {
		return false
	}
	f.tell(who, Event{Kind: EnemyMissed, Target: m.at})
	f.happens(You, onDodge, m)
	f.happens(who, onMiss, m)
	return true
}
