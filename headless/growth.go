package headless

import (
	"cmp"
	"fmt"
	"maps"
	"slices"

	"knifedrop/sim"
)

// Classes is who you are, and what you've done to your cards.
type Classes struct {
	Class      sim.ClassID      `json:"class,omitempty"`     // whose starting deck you have, unless there's a "deck"
	Fragments  []sim.FragmentID `json:"fragments,omitempty"` // the ones you're carrying
	ImbueSlots int              `json:"imbue_slots,omitempty"`
	Grown      []sim.Grown      `json:"grown,omitempty"`  // stars and fragments that some of your cards already have
	Always     []sim.AuraID     `json:"always,omitempty"` // auras that you have for the whole run
}

// check makes sure that everything exists.
func (c Classes) check(cat *sim.Catalog) error {
	var classes []sim.ClassID
	if c.Class != "" {
		classes = append(classes, c.Class)
	}
	fragments := slices.Clone(c.Fragments)
	for _, g := range c.Grown {
		if g.Fragment != "" {
			fragments = append(fragments, g.Fragment)
		}
	}
	return cmp.Or(real(cat, "class", classes), real(cat, "memory fragment", fragments), real(cat, "aura", c.Always), c.checkGrown(cat))
}

func (c Classes) checkGrown(cat *sim.Catalog) error {
	for _, g := range c.Grown {
		switch {
		case !g.Card.Known(cat):
			return fmt.Errorf("there's no card called %q", g.Card)
		case g.Upgrades < 0 || g.Stars() > g.Card.Kind(cat).MostStars():
			return fmt.Errorf("%s can have up to %d stars", g.Card, g.Card.Kind(cat).MostStars())
		}
	}
	return nil
}

// lasting is what's always true of you, as auras that outlast a fight.
func (c Classes) lasting() []sim.Lasting {
	var all []sim.Lasting
	for _, id := range c.Always {
		all = append(all, sim.ForTheRun(id))
	}
	return all
}

// imbue finds which of your cards a fragment goes in.
func (l Line) imbue(r *sim.Run) (sim.Command, error) {
	if !l.Imbue.Known(r.Catalog) {
		return sim.Command{}, fmt.Errorf("there's no memory fragment called %q", l.Imbue)
	}
	num, err := l.Into.yours(r)
	return sim.Command{Kind: sim.Imbue, Fragment: l.Imbue, Num: num}, err
}

// yours is the number of one of your own cards.
func (ref CardRef) yours(r *sim.Run) (int, error) {
	i, err := ref.in(r.Catalog, "deck", r.Cards)
	if err != nil {
		return 0, err
	}
	return r.Cards[i].Num, nil
}

// yourCard names one of your own cards, so that yours finds it again.
func yourCard(r *sim.Run, num int) CardRef {
	i := slices.IndexFunc(r.Cards, func(c sim.Card) bool { return c.Num == num })
	if i < 0 {
		return ""
	}
	return numbered(r.Cards[i].ID, num)
}

// ExpectGrowth checks your classes, and what you've done to your cards.
type ExpectGrowth struct {
	Class      sim.ClassID                   `json:"class,omitempty"`
	Classes    []sim.ClassID                 `json:"classes,omitempty"`   // that one, and every one you have a fragment from
	Fragments  []sim.FragmentID              `json:"fragments,omitempty"` // every one you're carrying, in any order
	ImbueSlots *int                          `json:"imbue_slots,omitempty"`
	Imbued     map[sim.CardID]sim.FragmentID `json:"imbued,omitempty"` // every card that has one
	Stars      map[sim.CardID]int            `json:"stars,omitempty"`  // every card that has more than 1
}

func (want ExpectGrowth) check(m *mismatches, r *sim.Run) {
	same(m, "class", r.Class, unlessEmpty(want.Class))
	if want.Classes != nil {
		sameList(m, "classes", r.Classes(), want.Classes)
	}
	same(m, "imbue slots", r.ImbueSlots, want.ImbueSlots)
	if want.Fragments != nil {
		sameList(m, "fragments", inOrder(r.Fragments), inOrder(want.Fragments))
	}
	sameMap(m, "imbued cards", ofYours(r, func(c sim.Card) sim.FragmentID { return c.Fragment }), want.Imbued)
	sameMap(m, "cards with more stars", ofYours(r, func(c sim.Card) int { return moreThanOne(c.Stars()) }), want.Stars)
}

func inOrder[T ~string](all []T) []T {
	return append([]T{}, slices.Sorted(slices.Values(all))...)
}

func moreThanOne(n int) int {
	if n == 1 {
		return 0
	}
	return n
}

// ofYours is something about each of your cards, apart from the ones where there's nothing to say.
func ofYours[T comparable](r *sim.Run, about func(sim.Card) T) map[sim.CardID]T {
	var nothing T
	all := map[sim.CardID]T{}
	for _, c := range r.Cards {
		if what := about(c); what != nothing {
			all[c.ID] = what
		}
	}
	return all
}

func sameMap[K, V comparable](m *mismatches, what string, got, want map[K]V) {
	if want != nil && !maps.Equal(got, want) {
		m.add(what, got, want)
	}
}

// checkCards looks at what the cards in your hand say and cost.
func (want Expect) checkCards(m *mismatches, f *sim.Fight) {
	checkHand(m, f, "cost of ", want.Costs, func(c sim.Card) string { return f.DiceCost(c).String() })
	checkHand(m, f, "text of ", want.Reads, func(c sim.Card) string { return f.Describe(c).String() })
}

func checkHand[T comparable](m *mismatches, f *sim.Fight, what string, want map[CardRef]T, about func(sim.Card) T) {
	for _, ref := range slices.Sorted(maps.Keys(want)) {
		i, err := ref.in(f.Catalog, "hand", f.Hand)
		if err != nil {
			*m = append(*m, err)
			continue
		}
		same(m, what+string(ref), about(f.Hand[i]), new(want[ref]))
	}
}
