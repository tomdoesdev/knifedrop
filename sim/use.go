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
	for _, d := range u.deeds {
		d.do(f, You, m)
	}
	if u.script != nil {
		u.script(f, target)
	}
	if !u.near.has(target) {
		return
	}
	for _, d := range u.near.deeds {
		d.do(f, You, m)
	}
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
	var who []Subject
	for _, e := range f.Enemies {
		if e.At == target || sweeps && target.swept(e.At) {
			who = append(who, e.num)
		}
	}
	return who
}

// describe says what it does.
func (u use) describe(d *definition, in *content, c CardKind) string {
	text := tell(d, u.deeds, func(do deed) (string, bool) {
		if do.say == nil {
			return "", false
		}
		return do.say(in, c), true
	})
	if c.Charges > 0 {
		text += fmt.Sprintf(". You can use it %d times each fight", c.Charges)
	}
	return text
}

// rain is one blow, or several in the same place. Only the first gets any bonus that an
// attack uses up.
func (f *Fight) rain(target Rank, n, times int) {
	bonus, later := f.bonus, f.laterBonus(f.using, f.bonus)
	for i := range times {
		if i > 0 {
			f.bonus = later
		}
		f.hit(target, n)
	}
	f.bonus = bonus
}

// laterBonus is shared with the card face so a one-hit effect can never
// be advertised on every blow in a flurry.
func (f *Fight) laterBonus(card Card, first Sum) Sum {
	if later := f.cardBonus(card); later.total() < first.total() {
		return later
	}
	return first
}
