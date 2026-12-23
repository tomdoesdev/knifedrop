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
	who, move := e.num, e.Next()
	if e.At.Waiting() {
		f.advance(e)
		return
	}
	if a, loses := f.losesTurn(*e); loses {
		f.tell(who, Event{Kind: EnemyLostTurn, Text: a.Name})
		if !move.advance {
			e.useStep()
		}
		if a.spentBy == spentByLosingTurn {
			f.spend(who, a.ID, 1, false)
		}
		return
	}
	if move.advance {
		f.advance(e)
		return // its real move is still to come
	}
	e.useStep()
	f.as(source{enemy: who}, func() {
		through := 0
		if move.Prepares != "" {
			f.prepare(who, move)
		} else {
			through = f.attack(*e, move)
		}
		// Looked up again from here, because auras can change the list.
		if i := f.enemyNumbered(who); i >= 0 && move.act != nil {
			move.act(f, f.Enemies[i], through)
		}
		if i := f.enemyNumbered(who); i >= 0 && move.Retreat {
			f.retreat(&f.Enemies[i])
		}
	})
}

// prepare is a move that only warns you, or helps the others.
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
	return through
}

// PlannedDamage is how hard an enemy will hit when you end your turn, including
// what everyone's auras add.
func (f *Fight) PlannedDamage(e Enemy) int {
	if _, loses := f.losesTurn(e); loses {
		return 0
	}
	return f.damageFrom(e, e.Next())
}

func (f *Fight) damageFrom(e Enemy, m Move) int {
	if m.Damage == 0 {
		return 0
	}
	return m.Damage + f.extra(e.num, DamageDealt) + f.extra(You, DamageTaken)
}

// losesTurn finds the aura that will cost an enemy its next action, if any.
func (f *Fight) losesTurn(e Enemy) (Aura, bool) {
	for _, a := range f.Auras(e.num) {
		if a.losesTurn() {
			return a.Aura, true
		}
	}
	return Aura{}, false
}
