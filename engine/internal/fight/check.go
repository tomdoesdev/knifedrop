package fight

import (
	"slices"

	core "knifedrop/content"
)

// Allowed says if a check passes right now. The mark comes last, because a
// forecast might not know it, and that only matters if the rest is true.
func (t *Resolver) allowed(at trigger, l listener) bool {
	c := l.effect.Only
	return t.stands(at, l, c.Ranks) && t.holds(at, l, c) && t.marked(at, l, c.Mark)
}

// Stands is about the enemy in this moment, or about whichever has the effect.
func (t *Resolver) stands(at trigger, l listener, ranks []int) bool {
	id := l.owner
	if id == you {
		id = at.foe
	}
	return len(ranks) == 0 || slices.Contains(ranks, t.rank(id))
}

// Rank counts places from the front. A dead enemy still has one, and nobody
// has rank 0.
func (t *Resolver) rank(id ID) int {
	return slices.IndexFunc(t.Combat.Foes, func(e foe) bool { return e.ID == id }) + 1
}

// Marked looks at the dice that paid, or the one that was rolled. A die only
// asks about itself. One that only landed hasn't paid for what follows.
func (t *Resolver) marked(at trigger, l listener, mark string) bool {
	if mark == "" {
		return true
	}
	if at.landed && at.when != "rolled" && l.roll == 0 {
		return false
	}
	return slices.ContainsFunc(at.dice, func(r result) bool {
		return (l.roll == 0 || r.ID == l.roll) && t.shows(r, mark)
	})
}

// A forecast can't know which face a die will land on. That only matters if
// some of them show the mark and some don't.
func (t *Resolver) shows(r result, mark string) bool {
	if r.Face > 0 {
		return r.Mark(t.Pack) == mark
	}
	n := 0
	for r.Face = 1; r.Face <= 6; r.Face++ {
		if r.Mark(t.Pack) == mark {
			n++
		}
	}
	if n%6 != 0 {
		t.Open()
	}
	return n == 6
}

// Holds asks who has an aura.
func (t *Resolver) holds(at trigger, l listener, c core.Check) bool {
	if !c.Held() {
		return true
	}
	has := func(id ID) bool { return c.Holds(t.stacks(id, c)) }
	who := t.asked(at, l, c.On)
	if c.On == "any" {
		return slices.ContainsFunc(who, has)
	}
	return len(who) > 0 && !slices.ContainsFunc(who, func(id ID) bool { return !has(id) })
}

func (t *Resolver) asked(at trigger, l listener, on string) []ID {
	switch on {
	case "player":
		return []ID{you}
	case "target":
		return t.opposite(at, l)
	case "any", "all":
		return t.living()
	}
	return []ID{l.owner}
}

func (t *Resolver) living() []ID {
	return slices.DeleteFunc(t.line(), func(id ID) bool { return !t.alive(id) })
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
