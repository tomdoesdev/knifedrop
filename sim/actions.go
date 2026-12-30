package sim

import (
	"cmp"
	"slices"
)

// Cards, items, enemies, and scripts change a fight through these, which also say
// what happened. Auras have their own, in grants.go. The ones a script can use
// are listed in scripts_game.go.

func (f *Fight) damage(target Rank, n int, t DamageType) { f.blow(target, Sum{{N: n}}, t) }

// A direct hit also notifies on_hit, even when an interceptor stops it.
// Freeze its intended strength and target before resolving the actual damage.
func (f *Fight) hit(target Rank, n int) { f.hitAs(target, n, Physical) }

func (f *Fight) hitAs(target Rank, n int, t DamageType) {
	f.resolveBlow(target, Sum{{N: n}}, t, true)
}

func (f *Fight) blow(target Rank, why Sum, t DamageType) {
	f.resolveBlow(target, why, t, false)
}

// Every contact gets its own scope. Interception, death and the reactions
// to the resulting loss all belong to that contact, even across a sweep.
func (f *Fight) resolveBlow(target Rank, why Sum, t DamageType, notify bool) {
	i := f.enemyAt(target)
	if i < 0 {
		return
	}
	defer f.leave(f.enter(Blow))
	var hit moment
	if notify {
		hit = f.about(f.Enemies[i].num, f.scaled(f.bonus.with(why...), t).total())
	}
	if !f.stops(f.Enemies[i].num) {
		f.landBlow(i, why, t)
	}
	if notify {
		f.happens(You, onHit, hit)
	}
}

// Damage modifiers precede the health write. Resolve death or stagger
// before health loss, then on_blow, then on_hit in the enclosing scope.
func (f *Fight) landBlow(i int, why Sum, t DamageType) {
	e := &f.Enemies[i]
	outgoing := f.scaled(why.with(f.bonus...).with(f.againstThem(e.num)...), t)
	f.traceHit(e.num, "outgoing", outgoing)
	hit, _ := f.incoming(e.num, outgoing, t)
	why = f.sheltered(*e, hit)
	f.traceHit(e.num, "incoming", why)
	n := why.total()
	after := f.afterBlow(e.num, n)
	loss := f.lostHealth(e.num, e.Health, n, t, false)
	if f.swinging {
		f.landedBlows++
		f.history.record(func(t *TurnFacts) { t.Hits++ })
	}
	e.Health -= n
	f.impact(e.num, Event{Kind: EnemyHurt, Target: e.At, After: Vitals{Health: max(0, e.Health)}, Amount: n, Type: t, Sum: why, Lethal: e.Health <= 0})
	if e.Health <= 0 {
		f.strikeDown(i)
	} else {
		who := e.num
		f.strain(e, n)
		f.wasHit(who)
	}
	loss()
	after()
}

// againstThem is what your auras add to a blow, because of who it's about to land on.
func (f *Fight) againstThem(who Subject) Sum {
	if !f.swinging {
		return nil
	}
	return f.asks(You, beforeBlow, f.about(who, 0))
}

// afterBlow is what comes of hitting someone yourself. It's worked out before a kill or a
// break can remove them. Reactions run without swinging, so what they do never sets off
// any more.
func (f *Fight) afterBlow(who Subject, n int) func() {
	if !f.swinging || n == 0 {
		return func() {}
	}
	m, returned := f.about(who, n), f.adding(who, DamageReturned)
	return func() {
		f.happens(You, onBlow, m)
		f.returnDamage(You, returned)
	}
}

// sweep hits whoever's in a rank, and in the ones on either side.
func (f *Fight) sweep(target Rank, n int, t DamageType, direct bool) {
	// A hit can kill an enemy, so freeze the affected ranks first.
	hit := collect(f.Enemies, func(e Enemy) (Rank, bool) { return e.At, target.swept(e.At) })
	for _, at := range hit {
		f.resolveBlow(at, Sum{{N: n}}, t, direct)
	}
}

// push without a distance is also the original script command.
func (f *Fight) push(from Rank) { f.moveBy(from, pushRanks, false) }

// forcedMoveStop checks both ends before moving either occupant. Stability
// blocks forced movement even when this action can move an Immobilized enemy.
// Querying the stopper also lets an item check its charge without consuming it.
func (f *Fight) forcedMoveStop(from, to Rank, allowImmobilized bool) (reactionStep, moment) {
	if s, m := f.moveStopAt(from, allowImmobilized); s.part != nil {
		return s, m
	}
	return f.moveStopAt(to, allowImmobilized)
}

func (f *Fight) moveStopAt(at Rank, allowImmobilized bool) (reactionStep, moment) {
	who := f.whoIsAt(at)
	if who == You {
		return reactionStep{}, moment{}
	}
	if s, m := f.stopper(who, beforeMoved); s.part != nil || allowImmobilized {
		return s, m
	}
	return f.stopper(who, beforeStep)
}

// displace resolves one landing, even across several ranks. Swaps only
// exchange occupied ranks, while a push, pull or step can land in a gap.
func (f *Fight) displace(from, to Rank, how EventKind, allowImmobilized bool) {
	if from == to || !f.canAim(from) || to < 0 || to.Waiting() {
		return
	}
	if s, m := f.forcedMoveStop(from, to, allowImmobilized); s.part != nil {
		s.fire(f, m)
		f.tell(s.who, Event{Kind: EnemyStood})
		return
	}
	f.forceMove(from, to, how)
}

// forceMove takes a legal move. Only pushes trigger collision and on_push effects.
func (f *Fight) forceMove(from, to Rank, how EventKind) {
	i := f.enemyAt(from)
	moved, into := f.Enemies[i].num, f.whoIsAt(to)
	f.swapInto(i, to)
	f.tell(moved, Event{Kind: how, Target: to})
	if how == EnemyPushed {
		f.happens(You, onPush, f.about(moved, 0))
		f.collide(moved, into)
	}
}

// moveBy stops at the ends of the line instead of entering the waiting ranks.
func (f *Fight) moveBy(from, delta Rank, allowImmobilized bool) {
	if delta > 0 {
		f.displace(from, min(from+delta, Ranks-1), EnemyPushed, allowImmobilized)
	} else {
		f.displace(from, max(from+delta, 0), EnemyDragged, allowImmobilized)
	}
}

func (f *Fight) exchange(first, second Rank, allowImmobilized bool) {
	if f.canAim(second) {
		f.displace(first, second, EnemyMoved, allowImmobilized)
	}
}

// drag moves an enemy to the front, swapping it with anyone there.
func (f *Fight) drag(from Rank) { f.moveBy(from, 1-Ranks, false) }

// swapInto moves an enemy, and gives its old place to anyone in the new one.
func (f *Fight) swapInto(i int, to Rank) {
	from := f.Enemies[i].At
	f.moved = append(f.moved, f.Enemies[i].num)
	if other := f.enemyAt(to); other >= 0 {
		f.moved = append(f.moved, f.Enemies[other].num)
		f.Enemies[other].At = from
		f.tell(f.Enemies[other].num, Event{Kind: EnemyMoved, Target: from})
	}
	f.Enemies[i].At = to
}

// strikeDown is killing someone with a blow. If it was yours, there can be some of it left.
func (f *Fight) strikeDown(i int) {
	left := 0
	if f.swinging {
		left = -f.Enemies[i].Health
	}
	f.killWith(i, left)
}

// kill is anyone dying of something else.
func (f *Fight) kill(i int) { f.killWith(i, 0) }

// killWith takes an enemy out of the fight, with everything it was keeping up.
func (f *Fight) killWith(i, left int) {
	f.defeated = true
	e := f.Enemies[i]
	f.tell(e.num, Event{Kind: EnemyDied, Target: e.At})
	f.Enemies = slices.Delete(f.Enemies, i, i+1)
	m := moment{them: e.num, at: e.At}
	if f.playResult != nil && f.playResult.Aim == e.num {
		m.aimedCard = f.using.ID
	}
	f.happens(e.num, onDeath, m)
	f.endAuras(died, false, func(g grant) bool { return g.on == e.num })
	f.endAuras(giverDied, true, func(g grant) bool { return g.from.enemy == e.num && (g.until == untilDeath || g.until == untilGuard) })
	if do := e.kind().onDeath; do != nil {
		f.as(source{enemy: e.num}, func() {
			defer f.leave(f.enterReaction(onDeath, ""))
			do(f, e.num, moment{them: e.num, at: e.At})
		})
	}
	f.happens(You, onKill, moment{them: e.num, at: e.At, size: left})
}

// hurtPlayer takes block off first, then whatever you dodge, and returns how much got
// through. If something stops it, or you dodge all of it, it never hit you. Protection has
// already made it less.
func (f *Fight) hurtPlayer(by Enemy, why Sum, less int, t DamageType) int {
	if f.stops(You) {
		return 0
	}
	n := why.total()
	blocked := f.soak(n)
	guarded := f.about(by.num, blocked+less)
	move := Incoming{Enemy: by.ID, Ranged: !by.move().Front, Dodge: f.getAway(n - blocked)}
	through := n - blocked - move.Dodge.Damage
	f.takeHit(by.num, Event{Kind: PlayerAttacked, Incoming: move, Amount: through, Blocked: blocked, Type: t, Sum: why})
	if guarded.size > 0 {
		f.happens(You, onGuarded, guarded)
	}
	return through
}

// A blocked hit still triggers retaliation. It resolves before on_hurt
// and the recorded loss, even if the retaliation kills the attacker.
func (f *Fight) takeHit(by Subject, hit Event) {
	loss := f.lostHealth(You, f.Health, hit.Amount, hit.Type, false)
	f.Health -= hit.Amount
	hit.After = f.vitals()
	f.tell(by, hit)
	if hit.FullyDodged() {
		return
	}
	f.wasHit(You)
	f.returnDamage(by, f.adding(You, DamageReturned))
	if hit.Amount > 0 {
		f.wasHurt = true
		f.happens(You, onHurt, f.about(by, hit.Amount))
	}
	loss()
}

// hold puts a bonus card in your hand. It isn't part of your deck, so it's gone after the fight.
func (f *Fight) hold(id CardID) {
	card := f.newCard(id)
	card.Given, card.fresh = true, f.ending() && !f.discarded
	f.Hand = append(f.Hand, card)
	f.emit(cardEvent(f.Catalog, CardGiven, card))
}

// Guard is all of your block.
func (f *Fight) Guard() int { return f.Block + f.KeptBlock }

// soak uses up block, and returns how much it stopped. What would have faded goes first.
func (f *Fight) soak(n int) int {
	blocked := min(f.Guard(), n)
	fading := min(f.Block, blocked)
	f.Block -= fading
	f.KeptBlock -= blocked - fading
	return blocked
}

// blockFades is what's left of your block going as your turn starts, unless something keeps it.
func (f *Fight) blockFades() {
	if f.Block > 0 && f.stopped(You, beforeFade) {
		f.KeptBlock += f.Block
		f.emit(Event{Kind: BlockKept, Amount: f.Block})
	}
	f.Block = 0
}

func (f *Fight) gainBlock(n int) {
	f.Block += n
	f.emit(Event{Kind: BlockGained, After: f.vitals(), Amount: n})
}

func (f *Fight) heal(n int) {
	if n = min(f.healing(You, n), f.MaxHealth()-f.Health); n > 0 {
		f.history.record(func(t *TurnFacts) { t.Healed += n })
		f.Health += n
		f.emit(Event{Kind: Healed, After: f.vitals(), Amount: n})
	}
}

// mend heals anyone, up to their usual health.
func (f *Fight) mend(who Subject, n int) {
	if who == You {
		f.heal(n)
		return
	}
	i := f.enemyNumbered(who)
	if i < 0 {
		return
	}
	e := &f.Enemies[i]
	if n = min(f.healing(who, n), e.MaxHealth()-e.Health); n > 0 {
		f.history.record(func(t *TurnFacts) { t.EnemyHealed += n })
		e.Health += n
		f.tell(who, Event{Kind: EnemyHealed, After: Vitals{Health: e.Health}, Amount: n})
	}
}

func (f *Fight) calm(n int) {
	if f.RollsDice() {
		return // there's no bar
	}
	f.emit(Event{Kind: ExertionLowered, Amount: f.recoverExertion(n)})
}

// tire raises your exertion, but never past the end of the bar.
func (f *Fight) tire(n int) {
	if n = min(n, f.Limit()-f.Exertion); n > 0 && !f.RollsDice() {
		f.Exertion += n
		f.history.record(func(t *TurnFacts) { t.Forced += n; t.Peak = max(t.Peak, f.Exertion) })
		f.emit(Event{Kind: ExertionRaised, Amount: n})
	}
}

func (f *Fight) draw(n int) {
	for range n {
		if len(f.Draw) == 0 {
			if len(f.Discard) == 0 {
				return
			}
			f.Draw, f.Discard = f.Discard, nil
			f.shuffle(f.Draw)
			f.emit(Event{Kind: Reshuffled})
		}
		top := len(f.Draw) - 1
		f.Hand = append(f.Hand, f.Draw[top])
		f.Draw = f.Draw[:top]
	}
}

// shuffle sorts by kind first, so the result depends on which cards are in the
// pile and not their order. Otherwise, playing one Punch instead of an identical
// one would change what you draw later.
func (f *Fight) shuffle(pile []Card) {
	slices.SortFunc(pile, func(a, b Card) int { return cmp.Or(cmp.Compare(a.ID, b.ID), a.Num-b.Num) })
	f.rng.Shuffle(len(pile), func(i, j int) { pile[i], pile[j] = pile[j], pile[i] })
}

// slip puts a negative card in your discard pile, until the fight ends.
func (f *Fight) slip(id CardID) {
	card := f.newCard(id)
	f.Discard = append(f.Discard, card)
	f.emit(cardEvent(f.Catalog, CardAdded, card))
}

// summon brings someone new into the fight, if there's room. It's only for
// enemies on their own turn, so the newcomer waits for the next one, and you get
// to see its plan first.
func (f *Fight) summon(id EnemyID) bool {
	at, free := freeRank(f.Enemies, f.claimed)
	if !free {
		return false
	}
	e := f.Catalog.NewEnemy(id, at)
	f.tell(f.join(e), Event{Kind: EnemyJoined, Target: at})
	return true
}

// Only a get_up in the death reaction can return an enemy next turn.
func (p part) revives() bool {
	return slices.ContainsFunc(p.does[onDeath], func(d Deed) bool { return d.kind().rises })
}

// GettingUp is everyone who'll get back up as your next turn starts, unless you beat
// the rest of them first.
func (f *Fight) GettingUp() []EnemyID {
	if !slices.ContainsFunc(f.grants, func(g grant) bool {
		return g.on != You && slices.ContainsFunc(g.aura.Kind(f.Catalog).parts, part.revives)
	}) {
		return nil
	}
	return f.fallen
}

// getUp brings them back with half their health. It only happens once, because they've
// lost the aura that did it.
func (f *Fight) getUp() {
	fallen := f.GettingUp()
	f.fallen = nil
	for _, id := range fallen {
		at, free := freeRank(f.Enemies, f.claimed)
		if !free {
			return
		}
		e := f.Catalog.NewEnemy(id, at)
		e.Health = (e.Health + 1) / 2
		f.tell(f.join(e), Event{Kind: EnemyRose, Target: at, Amount: e.Health})
	}
}

func (f *Fight) makeNoise(n int) {
	if n == 0 {
		return
	}
	f.Threat += n
	f.emit(Event{Kind: NoiseMade, Amount: n})
}
