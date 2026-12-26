package sim

import "slices"

// These effects change a rule, so the rules look for them. Most come from talents. auras.go explains why it's
// always the effect they look for, and never the talent it came from. What each number
// means is in the effect's own text, next to the talent in assets/content/talents.
//
// An effect that only does something when something else happens doesn't need to be here:
// moments.go has everything it can react to. Neither does one that only adds to a number.
const (
	badHabits  EffectID = "bad_habits"
	allIn      EffectID = "all_in"
	tireless   EffectID = "tireless"
	toeToToe   EffectID = "toe_to_toe"
	neverStill EffectID = "never_still"
	grudge     EffectID = "grudge"

	shifting    EffectID = "shifting"
	rooted      EffectID = "rooted"
	grounded    EffectID = "grounded"
	eyeOfStorm  EffectID = "eye_of_storm"
	endless     EffectID = "endless"
	circle      EffectID = "circle"
	thunderhead EffectID = "thunderhead"

	// Monsters get these, from their level.
	rising   EffectID = "rising"
	unshaken EffectID = "unshaken"

	// These are from the conditions and boons that anyone can have.
	misses EffectID = "misses"
	aegis  EffectID = "aegis"
	pinned EffectID = "pinned"
	sickly EffectID = "sickly"

	// These are from what you do in a fight.
	twice    EffectID = "twice"
	dodges   EffectID = "dodges"
	footwork EffectID = "footwork"
	// weaving is the most a dodge can cost you, however hard the hit.
	weaving EffectID = "weaving"
	// flatFooted is only for telling the player. It's not having dodges that stops you.
	flatFooted EffectID = "flat_footed"
)

var ruleEffects = []EffectID{
	badHabits, allIn, tireless, toeToToe, neverStill, grudge,
	shifting, rooted, grounded, eyeOfStorm, endless, circle, thunderhead,
	rising, unshaken, misses, aegis, pinned, sickly, twice, dodges, footwork, weaving, flatFooted,
}

// strength is how strongly someone has an effect, from every aura that has it.
func (f *Fight) strength(who Subject, id EffectID) int {
	n := 0
	for _, a := range f.Auras(who) {
		n += a.Stacks * a.strength(id)
	}
	return n
}

// Kind is what a card is in this fight. It could be cheaper than usual, and with Bad habits, the
// ones that only get in your way can be thrown at someone.
func (f *Fight) Kind(card Card) CardKind {
	k := card.Kind()
	if card.Cheaper > 0 {
		k.Cost = max(k.leastCost(), k.Cost-card.Cheaper)
	}
	n := f.strength(You, badHabits)
	if n == 0 || !k.Negative() {
		return k
	}
	k.Cost, k.Targeted = 1, true
	k.Play = func(f *Fight, target Rank) { f.hit(target, n) }
	return k
}

// tiredBonus is the extra damage your attacks do for being tired. Only every other pip
// counts.
func (f *Fight) tiredBonus() Sum { return f.adding(You, TiredDamage, f.Exertion/2) }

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

// performAgain is the second time an overexerted card happens. That can be to
// everyone.
func (f *Fight) performAgain(card Card, target Rank) {
	if !f.Has(You, allIn) || !f.Kind(card).attack() || !f.Kind(card).Targeted {
		f.perform(card, target)
		return
	}
	for _, who := range f.inLine() {
		if i := f.enemyNumbered(who); i >= 0 {
			f.perform(card, f.Enemies[i].At)
		}
	}
}

// hit is damage to one enemy, which can reach the ones on either side.
func (f *Fight) hit(target Rank, n int) {
	if f.enemyAt(target) < 0 {
		return
	}
	spreads := (n + f.bonus.total()) * f.extra(You, Spread) / 100
	near := []Subject{f.whoIsAt(target - 1), f.whoIsAt(target + 1)}
	f.damage(target, n, Physical)
	if spreads == 0 {
		return
	}
	from := Sum{{spreads, f.adding(You, Spread, 1).names()}}
	f.withBonus(nil, func() {
		for _, who := range near {
			if i := f.enemyNumbered(who); i >= 0 {
				f.blow(f.Enemies[i].At, from, Physical)
			}
		}
	})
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
	if f.away {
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
	return min(f.Exertion, f.strength(You, eyeOfStorm))
}

func (f *Fight) absorb(c Command) {
	card := takeOut(&f.Hand, c.Index)
	f.emit(cardEvent(CardAbsorbed, card))
	f.calm(f.Absorbs(card))
	f.putAway(card)
}

// Rooted is the cards that will still be standing when the fight's over, if you can
// leave them there.
func (f *Fight) Rooted() []CardID {
	var all []CardID
	if !f.Has(You, rooted) {
		return nil
	}
	for _, p := range f.Placed {
		if p.Card.Kind().stands != nil && !slices.Contains(all, p.Card) {
			all = append(all, p.Card)
		}
	}
	return all
}
