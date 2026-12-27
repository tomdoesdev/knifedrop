package sim

import (
	"cmp"
	"slices"
)

// Cards, items, enemies, and scripts change a fight through these, which also say
// what happened. Auras have their own, in grants.go. The ones a script can use
// are listed in scripts_game.go.

func (f *Fight) damage(target Rank, n int, t DamageType) { f.blow(target, Sum{{N: n}}, t) }

// blow is some damage that already knows where it came from.
func (f *Fight) blow(target Rank, why Sum, t DamageType) {
	i := f.enemyAt(target)
	if i < 0 || f.stops(f.Enemies[i].num) {
		return // it died earlier in the same card, or this never hit it
	}
	e := &f.Enemies[i]
	why = why.with(f.bonus...).with(f.againstThem(e.num)...).with(f.exposure(e.num)...)
	why = f.sheltered(*e, f.softened(e.num, why, t))
	n := why.total()
	defer f.afterBlow(e.num, n)()
	defer f.lostHealth(e.num, e.Health, n, t, false)()
	if f.swinging {
		f.history.blows++
		f.history.record(func(t *TurnFacts) { t.Hits++ })
	}
	e.Health -= n
	hurt := Event{Kind: EnemyHurt, Target: target, Amount: n, Type: t, Sum: why}
	if f.swinging {
		hurt.Card = f.using // distinguish direct blows from damage caused by reactions
	}
	f.tell(e.num, hurt)
	if e.Health <= 0 {
		f.strikeDown(i)
		return
	}
	who := e.num
	f.strain(e, n)
	f.wasHit(who)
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
	m, thorns := f.about(who, n), f.extra(who, DamageReturned)
	return func() {
		f.happens(You, onBlow, m)
		f.prick(You, thorns)
	}
}

// sweep hits whoever's in a rank, and in the ones on either side.
func (f *Fight) sweep(target Rank, n int, t DamageType) {
	var hit []Rank // gathered first, because enemies that die leave the list
	for _, e := range f.Enemies {
		if target.swept(e.At) {
			hit = append(hit, e.At)
		}
	}
	for _, at := range hit {
		f.damage(at, n, t)
	}
}

// push moves an enemy back, swapping it with anyone already there.
func (f *Fight) push(from Rank) {
	i := f.enemyAt(from)
	to, room := from.pushed()
	if i < 0 || !room || f.stands(f.Enemies[i].num) {
		return
	}
	f.pushTo(i, to)
}

// pushTo shares collision resolution across push distances.
func (f *Fight) pushTo(i int, to Rank) {
	pushed, into := f.Enemies[i].num, f.whoIsAt(to)
	f.swapInto(i, to)
	f.tell(pushed, Event{Kind: EnemyPushed, Target: to})
	f.happens(You, onPush, f.about(pushed, 0))
	f.collide(pushed, into)
}

// drag moves an enemy to the front, swapping it with anyone there.
func (f *Fight) drag(from Rank) {
	if i := f.enemyAt(from); i >= 0 && from > 0 && f.stands(f.Enemies[i].num) {
		return
	}
	f.toFront(from, EnemyDragged)
}

func (f *Fight) toFront(from Rank, how EventKind) {
	i := f.enemyAt(from)
	if i < 0 || from == 0 {
		return
	}
	f.pullTo(i, 0, how)
}

// pullTo reports the move after both ranks have changed.
func (f *Fight) pullTo(i int, to Rank, how EventKind) {
	f.swapInto(i, to)
	f.tell(f.Enemies[i].num, Event{Kind: how, Target: to})
}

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
	e := f.Enemies[i]
	f.tell(e.num, Event{Kind: EnemyDied, Target: e.At})
	f.Enemies = slices.Delete(f.Enemies, i, i+1)
	f.happens(e.num, onDeath, moment{them: e.num, at: e.At})
	f.endAuras(died, false, func(g grant) bool { return g.on == e.num })
	f.endAuras(giverDied, true, func(g grant) bool { return g.from.enemy == e.num && g.until == untilDeath })
	if do := e.kind().onDeath; do != nil {
		f.as(source{enemy: e.num}, func() { do(f, e.num, moment{them: e.num, at: e.At}) })
	}
	f.happens(You, onKill, moment{them: e.num, at: e.At, size: left})
}

// hurtPlayer takes block off first, then whatever you dodge, and returns how much got
// through. If something stops it, or you dodge all of it, it never hit you.
func (f *Fight) hurtPlayer(by Enemy, why Sum, t DamageType) int {
	if f.stops(You) {
		return 0
	}
	n := why.total()
	blocked := f.soak(n)
	dodged := f.getAway(by.num, n-blocked, why)
	if dodged > 0 && dodged == n {
		return 0
	}
	through := n - blocked - dodged
	defer f.lostHealth(You, f.Health, through, t, false)()
	f.Health -= through
	f.tell(by.num, Event{Kind: PlayerAttacked, Amount: through, Blocked: blocked, Type: t, Sum: why})
	f.wasHit(You)
	f.prick(by.num, f.extra(You, DamageReturned))
	if through > 0 {
		f.wasHurt = true
		f.happens(You, onHurt, f.about(by.num, through))
	}
	return through
}

// hold puts a bonus card in your hand. It isn't part of your deck, so it's gone after the fight.
func (f *Fight) hold(id CardID) {
	card := f.newCard(id)
	card.Given, card.fresh = true, f.ending()
	f.Hand = append(f.Hand, card)
	f.emit(cardEvent(CardGiven, card))
}

// soak uses up block, and returns how much it stopped.
func (f *Fight) soak(n int) int {
	blocked := min(f.Block, n)
	f.Block -= blocked
	return blocked
}

func (f *Fight) gainBlock(n int) {
	f.Block += n
	f.emit(Event{Kind: BlockGained, Amount: n})
}

func (f *Fight) heal(n int) {
	if n = min(f.healing(You, n), f.MaxHealth()-f.Health); n > 0 {
		f.history.record(func(t *TurnFacts) { t.Healed += n })
		f.Health += n
		f.emit(Event{Kind: Healed, Amount: n})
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
		f.tell(who, Event{Kind: EnemyHealed, Amount: n})
	}
}

func (f *Fight) calm(n int) {
	n = min(n, f.Exertion)
	f.history.record(func(t *TurnFacts) { t.Recovered += n })
	f.Exertion -= n
	f.emit(Event{Kind: ExertionLowered, Amount: n})
}

// tire raises your exertion, but never past the end of the bar.
func (f *Fight) tire(n int) {
	if n = min(n, f.Limit()-f.Exertion); n > 0 {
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
	f.emit(cardEvent(CardAdded, card))
}

// summon brings someone new into the fight, if there's room. It's only for
// enemies on their own turn, so the newcomer waits for the next one, and you get
// to see its plan first.
func (f *Fight) summon(id EnemyID) bool {
	at, free := freeRank(f.Enemies, f.claimed)
	if !free {
		return false
	}
	e := NewEnemy(id, at)
	f.tell(f.join(e), Event{Kind: EnemyJoined, Target: at})
	return true
}

// fall is dying, but not for good.
func (f *Fight) fall(who Subject) { f.fallen = append(f.fallen, f.cast[who-1]) }

// GettingUp is everyone who'll get back up as your next turn starts, unless you beat
// the rest of them first.
func (f *Fight) GettingUp() []EnemyID {
	if !slices.ContainsFunc(f.grants, func(g grant) bool {
		return g.on != You && g.aura.Kind().lists(onDeath, func(d deed) bool { return d.rises })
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
		e := NewEnemy(id, at)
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
