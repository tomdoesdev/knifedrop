package sim

import "slices"

// flatFooted is only for telling the player that you've lost Fleet Footwork. It's not having
// anything to dodge with that stops you. It's the only effect that Go looks for by name. No
// talent in the game dodges now, so only the debug ones have it.
const flatFooted EffectID = "flat_footed"

// Kind is what a card is in this fight. It could be cheaper than usual, and with Bad habits, the
// ones that only get in your way can be thrown at someone.
func (f *Fight) Kind(card Card) CardKind {
	k := f.reworded(card.ID, card.Kind())
	if card.Cheaper > 0 {
		k.Cost = max(k.leastCost(), k.Cost-card.Cheaper)
	}
	if !k.Negative() {
		return k
	}
	n := f.ask(beforeStuck)
	if n == 0 {
		return k
	}
	k.Cost, k.Targeted = 1, true
	k.Keywords = slices.DeleteFunc(slices.Clone(k.Keywords), func(w Keyword) bool { return w == Unplayable })
	k.Play = func(f *Fight, target Rank) { f.hit(target, n) }
	return k
}

// attacked is after you play an attack. It makes the next one easier, and uses up
// anything that was only for this one.
func (f *Fight) attacked() {
	f.attacks++
	f.endsWith(You, untilAttack)
}

// perform plays a card on someone, along with anything that always comes with it.
func (f *Fight) perform(card Card, target Rank) {
	kind, who := f.Kind(card), f.whoIsAt(target)
	kind.Play(f, target)
	if kind.attack() {
		f.happens(You, onAttack, f.about(who, 0))
	}
}

// performAgain is the second time an overexerted card happens. Something could stop that, and
// do something else.
func (f *Fight) performAgain(card Card, target Rank) {
	if k := f.Kind(card); !k.attack() || !k.Targeted || !f.stopped(You, beforeAgain) {
		f.perform(card, target)
	}
}

// performOnAll is the card you're using happening to everyone in the line. It's still you
// attacking, whatever it came from.
func (f *Fight) performOnAll() {
	card := f.using
	bonus, swinging := f.bonus, f.swinging
	f.bonus, f.swinging = f.usingBonus, true
	f.as(source{name: string(card.ID)}, func() {
		for _, who := range f.inLine() {
			if i := f.enemyNumbered(who); i >= 0 {
				f.perform(card, f.Enemies[i].At)
			}
		}
	})
	f.bonus, f.swinging = bonus, swinging
}

// hit is you doing damage to one enemy.
func (f *Fight) hit(target Rank, n int) {
	i := f.enemyAt(target)
	if i < 0 {
		return
	}
	m := f.about(f.Enemies[i].num, n+f.bonus.total())
	f.damage(target, n, Physical)
	f.happens(You, onHit, m)
}

// withBonus does something with a different bonus from the card that caused it. It isn't
// you hitting anyone yourself.
func (f *Fight) withBonus(n Sum, do func()) {
	bonus, swinging := f.bonus, f.swinging
	f.bonus, f.swinging = n, false
	do()
	f.bonus, f.swinging = bonus, swinging
}

// drawSoon draws some cards. If it isn't your turn, you get them when it is, so they can't
// change what was in your hand as you ended it.
func (f *Fight) drawSoon(n int) {
	if f.ending() {
		f.owed += n
	} else {
		f.draw(n)
	}
}

// drawExtra makes what you draw into bonus cards, until they leave your hand. One that only gets
// in your way isn't a bonus, so it still takes up room.
func (f *Fight) drawExtra(n int) {
	held := len(f.Hand)
	f.drawSoon(n)
	for i := held; i < len(f.Hand); i++ {
		f.Hand[i].Extra = f.Hand[i].Kind().spare()
	}
}

// setUp draws you a bonus card. If it's an attack, it's cheaper for as long as you hold it.
func (f *Fight) setUp(cheaper int) {
	held := len(f.Hand)
	f.drawExtra(1)
	for i := held; i < len(f.Hand); i++ {
		if f.Hand[i].Kind().attack() {
			f.Hand[i].Cheaper = cheaper
		}
	}
}

// cleared is what happens once a negative card is gone. Whatever the card itself does goes
// last.
func (f *Fight) cleared(card Card) {
	f.emit(cardEvent(CardCleared, card))
	f.happens(You, onClear, moment{})
	if do := card.Kind().onClear; do != nil {
		f.as(source{name: string(card.ID)}, func() { do(f, You, moment{card: true}) })
	}
}

// collide is pushing two enemies into each other.
func (f *Fight) collide(pushed, into Subject) {
	if into == You {
		return
	}
	for _, who := range []Subject{pushed, into} {
		if f.here(who) {
			f.happens(You, onCollide, f.about(who, 0))
		}
	}
}

// whoIsAt is the enemy in a rank, or You if nobody's in the line there.
func (f *Fight) whoIsAt(at Rank) Subject {
	if i := f.enemyAt(at); i >= 0 && !at.Waiting() {
		return f.Enemies[i].num
	}
	return You
}

// inLine is everyone who isn't waiting. It's for going through them when some might
// die on the way.
func (f *Fight) inLine() []Subject {
	var all []Subject
	for _, e := range f.Enemies {
		if !e.At.Waiting() {
			all = append(all, e.num)
		}
	}
	return all
}

// Absorbs is how much breath you'd get back for taking in a strike yourself, or 0 if
// you can't.
func (f *Fight) Absorbs(card Card) int {
	if card.Kind().strikes == nil {
		return 0
	}
	return min(f.Exertion, f.ask(beforeAbsorb))
}

func (f *Fight) absorb(c Command) {
	card := takeOut(&f.Hand, c.Index)
	f.emit(cardEvent(CardAbsorbed, card))
	f.calm(f.Absorbs(card))
	f.putAway(card)
}

// standing is the cards that are still standing in the line.
func (f *Fight) standing() []CardID {
	var all []CardID
	for _, p := range f.Placed {
		if p.Card.Kind().stands != nil && !slices.Contains(all, p.Card) {
			all = append(all, p.Card)
		}
	}
	return all
}
