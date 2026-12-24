package sim

import (
	"fmt"
	"slices"
)

// use is what a card, item, or ability does: some deeds in order, or a script.
type use struct {
	deeds  []deed
	script script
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
}

func (u use) any(is func(deed) bool) bool { return slices.ContainsFunc(u.deeds, is) }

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
	first := true
	text := tell(d, u.deeds, func(do deed) (string, bool) {
		if do.say == nil {
			return "", false
		}
		words := do.say(in, c)
		if first && c.Reach {
			words += ", ignores enemies in the way"
		}
		first = false
		return words, true
	})
	if c.Charges > 0 {
		text += fmt.Sprintf(", %d uses", c.Charges)
	}
	return text
}

// rain is one blow, or several in the same place. Only the first gets any bonus that an
// attack uses up.
func (f *Fight) rain(target Rank, n, times int) {
	bonus, later := f.bonus, min(f.bonus, f.lastingBonus())
	for i := range times {
		if i > 0 {
			f.bonus = later
		}
		f.hit(target, n)
	}
	f.bonus = bonus
}
