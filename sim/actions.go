package sim

import (
	"cmp"
	"slices"
)

// Cards, items, enemies, and scripts change a fight through these, which also say
// what happened. Auras have their own, in grants.go. The ones a script can use
// are listed in scripts_game.go.

func (f *Fight) damage(target Square, n int) {
	i := f.enemyAt(target)
	if i < 0 {
		return // it died earlier in the same card
	}
	e := &f.Enemies[i]
	n += f.bonus + f.extra(e.num, DamageTaken)
	e.Health -= n
	f.tell(e.num, Event{Kind: EnemyHurt, Target: target, Amount: n})
	if e.Health <= 0 {
		f.kill(i)
	} else {
		f.wasHit(e.num)
	}
}

// damageRow hits everyone in the same row as the target, or beside it in single
// file.
func (f *Fight) damageRow(target Square, n int) {
	var hit []Square // gathered first, because enemies that die leave the list
	for _, e := range f.Enemies {
		if target.swept(e.At) {
			hit = append(hit, e.At)
		}
	}
	for _, at := range hit {
		f.damage(at, n)
	}
}

// push moves an enemy back, swapping it with anyone already there.
func (f *Fight) push(from Square) {
	i := f.enemyAt(from)
	to, room := from.pushed()
	if i < 0 || !room {
		return
	}
	f.swapInto(i, to)
	f.tell(f.Enemies[i].num, Event{Kind: EnemyPushed, Target: to})
}

// drag moves an enemy to the front of its column, or of the line, swapping it with anyone there.
func (f *Fight) drag(from Square) {
	i, to := f.enemyAt(from), Square{from.Col, 0}
	if i < 0 || from.Row == 0 {
		return
	}
	f.swapInto(i, to)
	f.tell(f.Enemies[i].num, Event{Kind: EnemyDragged, Target: to})
}

// swapInto moves an enemy, and gives its old square to anyone in the new one.
func (f *Fight) swapInto(i int, to Square) {
	from := f.Enemies[i].At
	if other := f.enemyAt(to); other >= 0 {
		f.Enemies[other].At = from
		f.tell(f.Enemies[other].num, Event{Kind: EnemyMoved, Target: from})
	}
	f.Enemies[i].At = to
}

// kill takes an enemy out of the fight, with everything it was keeping up.
func (f *Fight) kill(i int) {
	e := f.Enemies[i]
	f.tell(e.num, Event{Kind: EnemyDied, Target: e.At})
	f.Enemies = slices.Delete(f.Enemies, i, i+1)
	f.endAuras(died, false, func(g grant) bool { return g.on == e.num })
	f.endAuras(giverDied, true, func(g grant) bool { return g.from.enemy == e.num && g.aura.Kind().held })
}

// hurtPlayer takes block off first, and returns how much got through.
func (f *Fight) hurtPlayer(by Enemy, n int) int {
	blocked := min(f.Block, n)
	f.Block -= blocked
	f.Health -= n - blocked
	f.tell(by.num, Event{Kind: PlayerAttacked, Amount: n - blocked, Blocked: blocked})
	f.wasHit(You)
	return n - blocked
}

func (f *Fight) gainBlock(n int) {
	f.Block += n
	f.emit(Event{Kind: BlockGained, Amount: n})
	if on := f.applied(f.using.Slot).onBlock; on != nil {
		on(f)
	}
}

func (f *Fight) heal(n int) {
	if n = min(n, f.MaxHealth()-f.Health); n > 0 {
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
	if n = min(n, e.MaxHealth()-e.Health); n > 0 {
		e.Health += n
		f.tell(who, Event{Kind: EnemyHealed, Amount: n})
	}
}

func (f *Fight) calm(n int) {
	n = min(n, f.Exertion-f.Blocked)
	f.Exertion -= n
	f.emit(Event{Kind: ExertionLowered, Amount: n})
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
// pile and not their order. Otherwise, playing one Slash instead of an identical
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
	at, free := freeSquare(f.Enemies)
	if !free {
		return false
	}
	e := NewEnemy(id, at)
	f.tell(f.join(e), Event{Kind: EnemyJoined, Target: at})
	return true
}

func (f *Fight) makeNoise(n int) {
	if n == 0 {
		return
	}
	f.Attention += n
	f.emit(Event{Kind: NoiseMade, Amount: n})
}
