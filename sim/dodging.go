package sim

import (
	"errors"
	"slices"
)

// There are two ways to dodge. Fleet Footwork is getAway, and it happens by itself. Slipping
// is a card.
//
// Slipping is letting someone's attack go past you, by giving them an aura that makes them miss. You have
// to be close enough to have hit them this turn. Only a quick attack can be slipped, because
// you can't dodge something that hasn't started moving yet. A slow one has to be broken.

var (
	ErrNotStruck = errors.New("you can only slip someone you've hit this turn")
	ErrNotComing = errors.New("they aren't about to hit you")
	ErrTooSlow   = errors.New("you can only slip a quick attack. Break a slow one")
)

// canDodge is whether you could slip what the enemy in a rank is doing.
func (f *Fight) canDodge(at Rank) error {
	if !f.canAim(at) {
		return ErrNoTarget
	}
	e := f.Enemies[f.enemyAt(at)]
	switch {
	case !slices.Contains(f.struck, e.num):
		return ErrNotStruck
	case e.reeling, e.move().Damage == 0, f.Has(e.num, misses):
		return ErrNotComing
	case e.move().turns() > 1:
		return f.canPutOff()
	case f.Lands(e) != 1:
		return ErrNotComing
	}
	return nil
}

// canPutOff is whether you could slip a slow attack.
func (f *Fight) canPutOff() error {
	if !f.Has(You, neverStill) {
		return ErrTooSlow
	}
	return nil
}

// dodge slips a quick attack, by giving whoever's making it an aura that makes them miss. It
// only puts off a slow one.
func (f *Fight) dodge(target Rank, missing AuraID) {
	i := f.enemyAt(target)
	if i < 0 {
		return
	}
	if e := f.Enemies[i]; e.move().turns() > 1 {
		f.delay(target)
	} else {
		f.giveAura(e.num, missing, 1)
	}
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

// getAway is Fleet Footwork: you get out of the way of as much of a hit as you've breath
// for, and it returns how much that was. Filling the bar this way overexerts you, but
// there's no card to happen twice.
func (f *Fight) getAway(who Subject, n int) int {
	each := f.strength(You, dodges) // how much damage you dodge for 1 exertion
	if each == 0 {
		return 0
	}
	cost := min((n+each-1)/each, BarSize-f.Exertion) // rounded up, so small hits add up
	if cost <= 0 {
		return 0
	}
	dodged := min(n, cost*each)
	f.Exertion += cost
	f.tell(who, Event{Kind: AttackDodged, Amount: dodged, Blocked: cost})
	if f.Exertion >= BarSize {
		f.pushTooFar()
		f.catchBreath(false)
	}
	return dodged
}

// pushOthers keeps one enemy between you and the rest, by pushing back anyone else who can
// reach you.
func (f *Fight) pushOthers(target Rank) {
	var others []Subject // found first, because pushing one can bring another forward
	for _, e := range f.Enemies {
		if e.At.Front() && e.At != target {
			others = append(others, e.num)
		}
	}
	for _, who := range others {
		if i := f.enemyNumbered(who); i >= 0 {
			f.push(f.Enemies[i].At)
		}
	}
}
