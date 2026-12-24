package sim

import "slices"

// These effects change a rule, so the rules look for them. Most come from talents. auras.go explains why it's
// always the effect they look for, and never the talent it came from. What each number
// means is in the effect's own text, in effects.lua.
const (
	workedUp   EffectID = "worked_up"
	secondWind EffectID = "second_wind"
	patient    EffectID = "patient"
	badHabits  EffectID = "bad_habits"
	allIn      EffectID = "all_in"
	fuelled    EffectID = "fuelled"
	tireless   EffectID = "tireless"
	avalanche  EffectID = "avalanche"
	titan      EffectID = "titan"

	// These are the Boxer's.
	relentless  EffectID = "relentless"
	combination EffectID = "combination"
	toeToToe    EffectID = "toe_to_toe"
	neverStill  EffectID = "never_still"
	keepGoing   EffectID = "keep_going"
	knockout    EffectID = "knockout"
	untouchable EffectID = "untouchable"
	whosNext    EffectID = "whos_next"

	// And these are any Brawler's.
	warmedUp      EffectID = "warmed_up"
	grudge        EffectID = "grudge"
	stubborn      EffectID = "stubborn"
	shakeOff      EffectID = "shake_off"
	openings      EffectID = "openings"
	followThrough EffectID = "follow_through"
	pileUp        EffectID = "pile_up"
	coverUp       EffectID = "cover_up"

	chaining    EffectID = "chaining"
	shifting    EffectID = "shifting"
	gathering   EffectID = "gathering"
	charge      EffectID = "charge"
	rooted      EffectID = "rooted"
	grounded    EffectID = "grounded"
	eyeOfStorm  EffectID = "eye_of_storm"
	endless     EffectID = "endless"
	circle      EffectID = "circle"
	thunderhead EffectID = "thunderhead"

	// Monsters get these, from their level.
	rising   EffectID = "rising"
	unshaken EffectID = "unshaken"

	// The auras below have these.
	misses EffectID = "misses"
	twice  EffectID = "twice"

	// These auras are given out by the rules.
	poised    AuraID = "poised"
	charged   AuraID = "charged"
	offTarget AuraID = "off_target"
	untouched AuraID = "untouched"
)

var ruleEffects = []EffectID{
	workedUp, secondWind, patient, badHabits, allIn, fuelled, tireless, avalanche, titan,
	chaining, shifting, gathering, charge, rooted, grounded, eyeOfStorm, endless, circle, thunderhead,
	relentless, combination, toeToToe, neverStill, keepGoing, knockout, untouchable, whosNext,
	warmedUp, grudge, stubborn, shakeOff, openings, followThrough, pileUp, coverUp,
	rising, unshaken, misses, twice,
}

// strength is how strongly someone has an effect, from every aura that has it.
func (f *Fight) strength(who Subject, id EffectID) int {
	n := 0
	for _, a := range f.Auras(who) {
		n += a.Stacks * a.strength(id)
	}
	return n
}

// Kind is what a card is in this fight. With Bad habits, the ones that only get in
// your way can be thrown at someone.
func (f *Fight) Kind(card Card) CardKind {
	k := card.Kind()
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
func (f *Fight) tiredBonus() int { return f.strength(You, workedUp) * (f.Exertion / 2) }

// breathe gets some breath back, if you've lost any.
func (f *Fight) breathe(n int) {
	if n > 0 && f.Exertion > 0 {
		f.calm(n)
	}
}

// wait makes your next attack stronger, for what you left unplayed.
func (f *Fight) wait(unplayed int) {
	if n := f.strength(You, patient) * unplayed; n > 0 {
		f.giveAura(You, poised, n)
	}
}

// attacked is after you play an attack. It makes the next one easier, and uses up
// anything that was only for this one.
func (f *Fight) attacked() {
	f.attacks++
	for _, a := range f.Auras(You) {
		if a.spentBy == spentByAttack {
			f.spend(You, a.ID, a.Stacks, true)
		}
	}
}

// perform plays a card on someone, along with anything that always comes with it.
func (f *Fight) perform(card Card, target Rank) {
	kind, who := f.Kind(card), f.whoIsAt(target)
	kind.Play(f, target)
	if kind.attack() {
		f.throwBack(who)
	}
}

// performAgain is the second time an overexerted card happens. That can be to
// everyone.
func (f *Fight) performAgain(card Card, target Rank) {
	if !f.Has(You, allIn) || !f.Kind(card).attack() {
		f.perform(card, target)
		return
	}
	for _, who := range f.inLine() {
		if i := f.enemyNumbered(who); i >= 0 {
			f.perform(card, f.Enemies[i].At)
		}
	}
}

// throwBack knocks someone into everyone behind them.
func (f *Fight) throwBack(who Subject) {
	n, i := f.strength(You, titan), f.enemyNumbered(who)
	if n == 0 || i < 0 {
		return
	}
	at := f.Enemies[i].At
	f.withBonus(0, func() { f.hurtBehind(at, n) })
	f.push(at)
}

func (f *Fight) hurtBehind(at Rank, n int) {
	for _, who := range f.inLine() {
		if i := f.enemyNumbered(who); i >= 0 && f.Enemies[i].At > at {
			f.damage(f.Enemies[i].At, n)
		}
	}
}

// hit is damage to one enemy, which can reach the ones on either side.
func (f *Fight) hit(target Rank, n int) {
	if f.enemyAt(target) < 0 {
		return
	}
	spreads := (n + f.bonus) * f.strength(You, chaining) / 100
	near := []Subject{f.whoIsAt(target - 1), f.whoIsAt(target + 1)}
	f.damage(target, n)
	if spreads == 0 {
		return
	}
	f.withBonus(0, func() {
		for _, who := range near {
			if i := f.enemyNumbered(who); i >= 0 {
				f.damage(f.Enemies[i].At, spreads)
			}
		}
	})
}

// withBonus does something with a different bonus from the card that caused it. It isn't
// you hitting anyone yourself.
func (f *Fight) withBonus(n int, do func()) {
	bonus, swinging := f.bonus, f.swinging
	f.bonus, f.swinging = n, false
	do()
	f.bonus, f.swinging = bonus, swinging
}

// swing is you hitting someone without playing a card.
func (f *Fight) swing(bonus int, do func()) {
	f.withBonus(bonus, func() {
		f.swinging = true
		do()
	})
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

// cleared is what happens once a negative card is gone.
func (f *Fight) cleared(card Card) {
	f.emit(cardEvent(CardCleared, card))
	f.drawSoon(f.strength(You, shakeOff))
}

// opening is after someone's attack comes to nothing. It only counts once a turn.
func (f *Fight) opening() {
	if !f.opened {
		f.drawSoon(f.strength(You, openings))
	}
	f.opened = true
}

// wounded is after an attack gets past your block.
func (f *Fight) wounded() {
	if !f.wasHurt {
		f.drawSoon(f.strength(You, stubborn))
	}
	f.wasHurt = true
	f.breathe(f.strength(You, fuelled))
}

// unhurt is after everyone's had a turn. If none of them hurt you, your next attack is
// better for it.
func (f *Fight) unhurt() {
	if !f.wasHurt && f.Has(You, untouchable) {
		f.giveAura(You, untouched, 1)
	}
}

// turnAround makes a broken attack hurt whoever was making it.
func (f *Fight) turnAround(who Subject, n int) {
	if i := f.enemyNumbered(who); i >= 0 && n > 0 && f.Has(You, knockout) {
		f.withBonus(0, func() { f.damage(f.Enemies[i].At, n) })
	}
}

// carryThrough is what's left of a blow that killed someone. It hits whoever was next
// behind them.
func (f *Fight) carryThrough(from Rank, n int) {
	if n == 0 || !f.swinging || !f.Has(You, followThrough) {
		return
	}
	for at := from + 1; !at.Waiting(); at++ {
		if f.enemyAt(at) >= 0 {
			f.withBonus(0, func() { f.damage(at, n) })
			return
		}
	}
}

// collide hurts two enemies that you've pushed into each other.
func (f *Fight) collide(pushed, into Subject) {
	n := f.strength(You, pileUp)
	if n == 0 || into == You {
		return
	}
	f.withBonus(0, func() {
		for _, who := range []Subject{pushed, into} {
			if i := f.enemyNumbered(who); i >= 0 {
				f.damage(f.Enemies[i].At, n)
			}
		}
	})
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
