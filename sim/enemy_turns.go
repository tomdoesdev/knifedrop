package sim

import (
	"slices"
)

// join adds an enemy to the fight, and decides where in its plan it starts.
func (f *Fight) join(e Enemy) Subject {
	f.joined++
	e.num = f.joined
	if k := e.kind(); k.choose != nil {
		e.unsure = !e.stepSet
	} else if !k.fixedStart {
		// Rolled even if it isn't needed, so choosing a step changes nothing else.
		if step := f.rng.IntN(len(k.plan)); !e.stepSet {
			e.step = step
			e.begin()
		}
	}
	f.Enemies = append(f.Enemies, e)
	return e.num
}

// enemiesChoose happens once, as your turn starts. Their plans then stay the
// same until they act.
func (f *Fight) enemiesChoose() {
	for i := range f.Enemies {
		if e := &f.Enemies[i]; e.unsure {
			e.step, e.unsure = e.kind().choose(f, *e), false
			e.begin()
			if e.acted {
				f.windsUp(e.num)
			}
		}
	}
}

// Rethink is for when a fight has been changed by hand, after its enemies had
// already chosen.
func (f *Fight) Rethink() {
	for i := range f.Enemies {
		if e := &f.Enemies[i]; e.kind().choose != nil && !e.stepSet && !e.acted {
			e.unsure = true
		}
	}
	f.enemiesChoose()
}

// enemyActs is one enemy's turn. Whoever it is might not survive it.
func (f *Fight) enemyActs(e *Enemy) {
	if e.reeling {
		e.reeling = false
		f.windsUp(e.num)
		return
	}
	if a, loses := f.losesTurn(*e); loses && !e.At.Waiting() {
		f.loseTurn(e.num, a)
		return
	}
	if e.Next().advance {
		f.advance(e)
		return // its clock hasn't moved
	}
	if e.tick() {
		f.land(e)
	}
}

// land is an enemy doing what it's been busy with, and starting its next move.
func (f *Fight) land(e *Enemy) {
	now := *e // because its next move starts from nothing
	if f.Has(You, grudge) {
		e.worn = e.taken
	}
	e.useStep()
	f.as(source{enemy: now.num}, func() { f.makeMove(now, now.move()) })
	f.windsUp(now.num)
}

// loseTurn leaves an enemy's clock where it is, and uses up the aura that did it.
func (f *Fight) loseTurn(who Subject, why Aura) {
	f.tell(who, Event{Kind: EnemyLostTurn, Text: why.Name})
	if why.spentBy == spentByLosingTurn {
		f.spend(who, why.ID, 1, false)
	}
}

// makeMove does one step of an enemy's plan. It's looked up again each time,
// because auras can change the list.
func (f *Fight) makeMove(e Enemy, move Move) {
	through := 0
	if move.Prepares != "" {
		f.prepare(e.num, move)
	} else {
		through = f.attack(e, move)
	}
	if i := f.enemyNumbered(e.num); i >= 0 && move.act != nil {
		move.act(f, f.Enemies[i], through)
	}
	if i := f.enemyNumbered(e.num); i >= 0 && move.Retreat {
		f.retreat(&f.Enemies[i])
	}
}

// prepare is a move that does no damage, such as helping the others.
func (f *Fight) prepare(who Subject, m Move) {
	f.tell(who, Event{Kind: EnemyPrepared, Text: m.Prepares})
	if m.aura == "" {
		return
	}
	for _, other := range slices.Clone(f.Enemies) {
		if other.num != who {
			f.giveAura(other.num, m.aura, m.stacks)
		}
	}
}

// attack hits you, and returns how much got through. Whatever comes with it only
// happens if some did.
func (f *Fight) attack(e Enemy, m Move) int {
	if f.Has(e.num, misses) {
		f.miss(e.num)
		return 0
	}
	through := f.hurtPlayer(e, f.damageFrom(e, m))
	if through == 0 {
		return 0
	}
	if m.aura != "" {
		f.giveAura(You, m.aura, m.stacks)
	}
	if m.Card != "" {
		f.slip(m.Card)
	}
	f.hurting(e.num)
	return through
}

// hurting is whatever an enemy's auras do once it's got past your block.
func (f *Fight) hurting(who Subject) {
	for _, a := range f.Auras(who) {
		f.react(who, a.Aura, moment{stacks: a.Stacks}, func(p part, m moment) { p.onHurting.run(f, who, m) })
	}
}

// damageFrom counts what everyone's auras add, and how often you've delayed it.
func (f *Fight) damageFrom(e Enemy, m Move) int {
	if m.Damage == 0 {
		return 0
	}
	return m.Damage + e.debt(m) + f.extra(e.num, DamageDealt) + f.extra(You, DamageTaken)
}

// losesTurn finds the aura that will stop an enemy's clock for a turn, if any.
func (f *Fight) losesTurn(e Enemy) (Aura, bool) {
	for _, a := range f.Auras(e.num) {
		if a.losesTurn() {
			return a.Aura, true
		}
	}
	return Aura{}, false
}
