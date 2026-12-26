package sim

// addEnemy assigns a stable subject before any starting auras are given out.
func (f *Fight) addEnemy(e Enemy) *Enemy {
	f.joined++
	e.num = f.joined
	f.cast = append(f.cast, e.ID)
	f.Enemies = append(f.Enemies, e)
	return &f.Enemies[len(f.Enemies)-1]
}

// join is for reinforcements. The original enemies wait for opening upkeep.
func (f *Fight) join(e Enemy) Subject {
	added := f.addEnemy(e)
	f.firstMove(added)
	return added.num
}

// firstMove chooses a starting step, or leaves the decision to enemiesChoose
// for an enemy that needs to see what you're doing.
func (f *Fight) firstMove(e *Enemy) {
	for _, a := range f.allEnemies {
		f.SetAura(e.num, a)
	}
	k := e.kind()
	for _, a := range k.auras {
		f.SetAura(e.num, a)
	}
	if k.choose != nil {
		e.unsure = !e.stepSet
	} else if !k.fixedStart {
		// Rolled even if it isn't needed, so choosing a step changes nothing else.
		if step := f.rng.IntN(len(k.plan)); !e.stepSet {
			e.step = step
			e.begin()
		}
	}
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
	if e.swapped {
		return // it's already moved
	}
	if e.reeling {
		e.reeling = false
		f.windsUp(e.num)
		return
	}
	if a, loses := f.losesTurn(*e); loses && !e.At.Waiting() {
		f.loseTurn(e.num, a)
		return
	}
	if e.Next().outOfPlace {
		f.getInPlace(e)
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
		f.tell(e.num, Event{Kind: EnemyPrepared, Text: move.Prepares})
	} else {
		through = f.attack(e, move)
	}
	if move.onLand != nil && f.here(e.num) {
		move.onLand(f, e.num, f.about(e.num, through))
	}
}

// attack hits you, and returns how much got through. Whatever comes with it only
// happens if some did.
func (f *Fight) attack(e Enemy, m Move) int {
	if f.Has(e.num, misses) {
		f.miss(e.num)
		return 0
	}
	through := f.hurtPlayer(e, f.hitFrom(e, m), m.Type)
	if through == 0 {
		return 0
	}
	if m.onHurting != nil {
		m.onHurting(f, e.num, f.about(e.num, through))
	}
	f.happens(e.num, onHurting, f.about(e.num, through))
	return through
}

// damageFrom counts what everyone's auras add or take away, and how often you've delayed it.
func (f *Fight) damageFrom(e Enemy, m Move) int { return f.hitFrom(e, m).total() }

func (f *Fight) hitFrom(e Enemy, m Move) Sum {
	if m.Damage == 0 {
		return nil
	}
	n := Sum{{N: m.Damage}}.with(Part{e.debt(m), "for being delayed"})
	n = n.with(f.adding(e.num, DamageDealt, 1)...)
	n = n.with(f.adding(e.num, BloodiedDamage, quartersLost(e.Health, e.MaxHealth()))...)
	n = n.with(f.patience(e, m)...)
	return f.softened(You, n.with(f.exposure(You)...), m.Type)
}

// patience is what a move gains from time passing before it lands. Slow attacks count their
// own wind-up, and quick ones count how long the fight has lasted.
func (f *Fight) patience(e Enemy, m Move) Sum {
	if m.turns() > 1 {
		// Forecast the full wind-up. A delay gives it another turn to
		// build strength, but getting into place or losing a turn pauses it.
		return f.adding(e.num, WindupDamage, m.turns()-1+e.extra+e.delays)
	}
	// It might not land this turn, if it has to get into place first or you've delayed it.
	until := max(0, f.Lands(e)-1)
	return f.adding(e.num, DrawnOutDamage, f.Round-1+until)
}

// turnsLost is how many turns an enemy's clock will stop for. An aura that's used up by losing
// one has a stack for each, and any other lasts for some time.
func (f *Fight) turnsLost(e Enemy) int {
	n := 0
	for _, a := range f.Auras(e.num) {
		if a.losesTurn() {
			n += max(a.Stacks, a.Left)
		}
	}
	return n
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
