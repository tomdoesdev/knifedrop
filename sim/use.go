package sim

import (
	"fmt"
	"slices"
)

// use is what a card, item, or ability does: some deeds in order, or a script.
type use struct {
	deeds  []deed
	script script
	near   zone // what else it does to someone in range
}

// happen does everything, in order. Whoever's in the way of it is found first, because it
// can move them.
func (u use) happen(f *Fight, target Rank) {
	m := moment{card: true, them: f.whoIsAt(target), at: target, hit: u.aimedAt(f, target)}
	m.run(f, You, u.deeds)
	if u.script != nil {
		u.script(f, target)
	}
	if !u.near.has(target) {
		return
	}
	m.run(f, You, u.near.deeds)
}

func (u use) any(is func(deed) bool) bool {
	return slices.ContainsFunc(u.deeds, is) || slices.ContainsFunc(u.near.deeds, is)
}

// reach is how many ranks it reaches without you aiming it.
func (u use) reach() int {
	most := 0
	for _, d := range slices.Concat(u.deeds, u.near.deeds) {
		most = max(most, d.reach)
	}
	return most
}

// aimedAt is everyone it hits when you aim it at a rank.
func (u use) aimedAt(f *Fight, target Rank) []Subject {
	sweeps := u.any(func(d deed) bool { return d.sweeps })
	return collect(f.Enemies, func(e Enemy) (Subject, bool) { return e.num, e.At == target || sweeps && target.swept(e.At) })
}

// describe says what it does.
func (u use) describe(d *definition, in *content, c CardKind) string {
	text := tell(d, u.deeds, func(do deed) (string, bool) {
		if do.say == nil {
			return "", false
		}
		if do.hidden(in) {
			return "", true
		}
		return do.say(in, c), true
	})
	if c.Charges > 0 {
		text += fmt.Sprintf(". You can use it %d times each fight", c.Charges)
	}
	return text
}

// One-use bonuses are spent on the first hit, even in a repeated sweep.
func (f *Fight) multiHit(times int, direct bool, hit func()) {
	first := f.bonus
	later := first
	if direct && times > 1 {
		later = f.laterBonus(f.using, first)
	}
	for i := range times {
		if i > 0 {
			f.bonus = later
		}
		hit()
	}
	f.bonus = first
}

// laterBonus is shared with the card face so a one-hit effect can never
// be advertised on every blow in a flurry.
func (f *Fight) laterBonus(card Card, first Sum) Sum {
	if later := f.cardBonus(card); later.total() < first.total() {
		return later
	}
	return first
}

// attacked is after you play an attack. It makes the next one easier, and uses up
// anything that was only for this one.
func (f *Fight) attacked() {
	f.attacks++
	f.endsWith(You, untilAttack)
}

// perform plays a card on someone, along with anything that always comes with it.
func (f *Fight) perform(card Card, target Rank) {
	kind, who := f.kind(card), f.whoIsAt(target)
	kind.Play(f, target)
	if kind.attack() {
		f.happens(You, onAttack, f.about(who, 0))
	}
}

// performAgain is the second time an overexerted card happens. Something could stop that, and
// do something else.
func (f *Fight) performAgain(card Card, target Rank) {
	if k := f.kind(card); !k.attack() || !k.Targeted || !f.stopped(You, beforeAgain) {
		f.perform(card, target)
	}
}

// performOnAll is the card you're using happening to everyone in the line. It's still you
// attacking, whatever it came from.
func (f *Fight) performOnAll() {
	card := f.using
	f.withBonus(f.usingBonus, func() {
		f.swinging = true
		f.as(source{name: string(card.ID)}, func() {
			for _, who := range f.inLine() {
				if i := f.enemyNumbered(who); i >= 0 {
					f.perform(card, f.Enemies[i].At)
				}
			}
		})
	})
}

// cleared is what happens once a negative card is gone. Whatever the card itself does goes
// last.
func (f *Fight) cleared(card Card) {
	f.emit(cardEvent(f.Catalog, CardCleared, card))
	f.happens(You, onClear, moment{})
	if do := card.kind(f.Catalog).onClear; do != nil {
		f.as(source{name: string(card.ID)}, func() { do(f, You, moment{card: true}) })
	}
}
