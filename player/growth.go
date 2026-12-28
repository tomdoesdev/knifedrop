package player

import (
	"cmp"
	"slices"

	"knifedrop/sim"
)

// Fragment is a piece of a memory, which you can imbue one card with.
type Fragment struct {
	ID    sim.FragmentID `json:"id"`
	Name  string         `json:"name"`
	Class string         `json:"class"`
	Text  string         `json:"text"`
	Signs []sim.Signs    `json:"signs"`
}

func (d display) fragmentOf(id sim.FragmentID) Fragment {
	f := id.Kind(d.Catalog)
	return Fragment{ID: id, Name: f.Name, Class: f.Class.Kind(d.Catalog).Name, Text: f.Text, Signs: linesOf(f.Signs(d.Catalog))}
}

// Carried is a fragment you haven't used yet, and each of your cards that it could go in.
type Carried struct {
	Fragment
	Into []int `json:"into"` // the numbers of those cards
}

// carriedBy is every fragment you're carrying, in the order you found them.
func carriedBy(r *sim.Run) []Carried {
	return list(r.Fragments, func(id sim.FragmentID) Carried {
		c := Carried{Fragment: display{r.Catalog}.fragmentOf(id), Into: []int{}}
		for _, card := range r.Cards {
			if r.Check(sim.Command{Kind: sim.Imbue, Fragment: id, Num: card.Num}) == nil {
				c.Into = append(c.Into, card.Num)
			}
		}
		return c
	})
}

// Own is one of your own cards, by itself. The deck view counts the ones that are the same together.
type Own struct {
	Num int `json:"num"`
	DeckCard
}

func ownCards(r *sim.Run, cards []sim.Card) []Own {
	own := list(cards, func(c sim.Card) Own { return Own{Num: c.Num, DeckCard: aCard(r, c)} })
	slices.SortStableFunc(own, func(a, b Own) int { return cmp.Compare(a.ID, b.ID) })
	return own
}

// Class is who you were.
type Class struct {
	ID     sim.ClassID `json:"id"`
	Name   string      `json:"name"`
	Text   string      `json:"text"`
	Always string      `json:"always"` // what's always true of you, or nothing

	Fragments []Fragment `json:"fragments"` // every one of its fragments that you could find
}

// Classes is everyone you could be, and what they can teach you.
func Classes(cat *sim.Catalog) []Class {
	d := display{cat}
	return list(cat.Classes(), func(c sim.Class) Class { return d.classOf(c.ID) })
}

func (d display) classOf(id sim.ClassID) Class {
	c := id.Kind(d.Catalog)
	return Class{ID: c.ID, Name: c.Name, Text: c.Text, Always: c.Always, Fragments: list(id.Fragments(d.Catalog), d.fragmentOf)}
}

func (v *View) showClasses(r *sim.Run) {
	d := display{r.Catalog}
	v.Class = d.classOf(r.Class)
	for _, id := range r.Classes() {
		if id != r.Class {
			v.Others = append(v.Others, d.classOf(id))
		}
	}
	v.Fragments, v.ImbueSlots, v.Imbued, v.Own, v.Extra = carriedBy(r), r.ImbueSlots, r.Imbued(), ownCards(r, r.Cards), ownCards(r, r.Added)
}
