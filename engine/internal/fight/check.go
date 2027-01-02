package fight

import (
	"slices"

	core "knifedrop/content"
)

// Allowed says if an effect's check passes right now. The mark comes last,
// because a forecast might not know it, and that only matters if the rest is true.
func (t *Resolver) allowed(at trigger, l listener) bool {
	c := l.effect.Only
	return t.meets(at, l.owner, c) && t.marked(at, l, c.Mark)
}

// Meets is the part of a check that's about characters. It only needs to know who
// is asking, and not what for.
func (t *Resolver) meets(at trigger, owner ID, c core.Check) bool {
	return t.stands(at, owner, c.Ranks) && t.holds(at, owner, c)
}

// Stands is about the enemy in this moment, or about whichever is asking.
func (t *Resolver) stands(at trigger, owner ID, ranks []int) bool {
	if len(ranks) == 0 {
		return true
	}
	if owner == you {
		return slices.Contains(ranks, t.stood(at.foe))
	}
	return slices.Contains(ranks, t.rank(owner))
}

// Marked looks at the dice that paid, or the one that was rolled. A die only
// asks about itself. One that you haven't spent didn't pay for what follows.
func (t *Resolver) marked(at trigger, l listener, mark string) bool {
	if mark == "" {
		return true
	}
	if l.roll != nil {
		return t.shows(*l.roll, mark)
	}
	if at.as != havePaid && at.when != "rolled" {
		return false
	}
	return slices.ContainsFunc(at.dice, func(r result) bool {
		return t.shows(r, mark)
	})
}

// A forecast can't know which face a die will land on. That only matters if
// some of them show the mark and some don't.
func (t *Resolver) shows(r result, mark string) bool {
	if r.Face > 0 {
		return r.Mark() == mark
	}
	all := r.Die.Marks
	some := slices.Contains(all[:], mark)
	every := !slices.ContainsFunc(all[:], func(m string) bool { return m != mark })
	if some && !every {
		t.Preview.open()
	}
	return every
}

// Holds asks somebody about their auras and their health.
func (t *Resolver) holds(at trigger, owner ID, c core.Check) bool {
	if !c.Personal() {
		return true
	}
	has := func(id ID) bool { return (!c.Held() || c.Holds(t.stacks(id, c))) && t.weak(id, c.Health) }
	who := t.asked(at, owner, c.On)
	if c.On == "any" {
		return slices.ContainsFunc(who, has)
	}
	return len(who) > 0 && !slices.ContainsFunc(who, func(id ID) bool { return !has(id) })
}

func (t *Resolver) asked(at trigger, owner ID, on string) []ID {
	switch on {
	case "player":
		return []ID{you}
	case "target":
		return t.opposite(at, owner)
	case "any", "all":
		return t.living()
	}
	return []ID{owner}
}

// Weak says if someone has no more than this share of their full health. Without
// one, anybody passes. Otherwise nobody does who has died or left.
func (t *Resolver) weak(id ID, percent int) bool {
	if percent == 0 {
		return true
	}
	if !t.alive(id) {
		return false
	}
	hp, full := t.health(id)
	return *hp*100 <= full*percent
}

func (t *Resolver) stacks(id ID, c core.Check) (n int) {
	if list := t.auras(id); list != nil {
		for _, a := range *list {
			if c.Matches(t.Pack, a.Key) {
				n += a.Stacks
			}
		}
	}
	return n
}
