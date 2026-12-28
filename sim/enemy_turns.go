package sim

// addEnemy assigns a stable subject before any starting auras are given out.
func (f *Fight) addEnemy(e Enemy) *Enemy {
	e.catalog = f.Catalog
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
	defer f.leave(f.enter(EnemyMove))
	if e.swapped {
		return // it's already moved
	}
	if e.reeling {
		e.reeling = false
		f.windsUp(e.num)
		return
	}
	if r, loses := f.losesTurn(*e); loses && !e.At.Waiting() {
		f.loseTurn(e.num, r)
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
	who := e.num
	f.happens(You, onLanding, f.about(who, 0))
	i := f.enemyNumbered(who)
	if i < 0 {
		return
	}
	e = &f.Enemies[i]
	now := *e // because its next move starts from nothing
	e.useStep()
	f.as(source{enemy: now.num}, func() { f.makeMove(now, now.move()) })
	f.windsUp(now.num)
}

// carryOver makes the damage you've done to an attack count towards breaking the next one.
func (f *Fight) carryOver(who Subject) {
	if i := f.enemyNumbered(who); i >= 0 {
		f.Enemies[i].worn = f.Enemies[i].taken
	}
}

// loseTurn leaves an enemy's clock where it is.
func (f *Fight) loseTurn(who Subject, why reaction) {
	f.tell(who, Event{Kind: EnemyLostTurn, Text: why.aura.Name})
	m := f.about(who, 0)
	m.quiet = true
	f.reactSource(who, why, beforeAct, m)
}

// makeMove does one step of an enemy's plan. It's looked up again each time,
// because auras can change the list.
func (f *Fight) makeMove(e Enemy, move Move) {
	through := 0
	f.history.record(func(t *TurnFacts) {
		if move.Prepares != "" {
			t.Preparations++
		} else {
			t.EnemyAttacks++
		}
	})
	if move.Prepares != "" {
		f.tell(e.num, Event{Kind: EnemyPrepared, Text: move.Prepares})
	} else {
		through = f.attack(e, move)
	}

	if move.onLand != nil && f.here(e.num) {
		move.onLand(f, e.num, f.about(e.num, through))
	}
	f.moveResolved(e.num, move, through)
}

func (f *Fight) moveResolved(who Subject, move Move, through int) {
	if len(f.Catalog.listeners[onEnemyMove]) > 0 {
		m := f.about(who, through)
		m.preparation = move.Prepares != ""
		f.happens(You, onEnemyMove, m)
	}
}

// attack hits you, and returns how much got through. Whatever comes with it only
// happens if some did.
func (f *Fight) attack(e Enemy, m Move) int {
	defer f.leave(f.enter(Blow))
	if f.wouldStop(e.num, beforeHurting) {
		f.miss(e.num)
		return 0
	}
	raw := f.rawHit(e, m)
	hit := f.softened(You, raw, m.Type)
	through := f.hurtPlayer(e, hit, max(0, raw.total()-hit.total()), m.Type)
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

func (f *Fight) hitFrom(e Enemy, m Move) Sum { return f.softened(You, f.rawHit(e, m), m.Type) }

// rawHit is before your Protection makes it any less.
func (f *Fight) rawHit(e Enemy, m Move) Sum {
	if m.Damage == 0 {
		return nil
	}
	n := Sum{{N: m.Damage}}.with(Part{e.debt(m), "because you delayed it"})
	n = n.with(f.adding(e.num, DamageDealt, 1)...)
	n = n.with(f.asks(e.num, beforeAttack, moment{attack: attacking{health: e.Health, full: e.MaxHealth(), slow: m.turns() > 1}})...)
	return n.with(f.exposure(You)...)
}

// turnsLost is how many turns an enemy's clock will stop for. An aura that's used up by losing
// one has a stack for each, and any other lasts for some time.
func (f *Fight) turnsLost(e Enemy) int {
	return sumOf(f.Auras(e.num), func(a AuraOn) int { return countIf(a.listens(beforeAct), max(a.Stacks, a.Left)) })
}

// losesTurn finds what will stop an enemy's clock for a turn, if anything will.
func (f *Fight) losesTurn(e Enemy) (reaction, bool) { return f.stopper(e.num, beforeAct) }
