package play

import (
	"fmt"
	"slices"
	"strings"

	"knifedrop/engine"
)

// Labels holds just the public names for one view. Printing a page or
// describing an event never needs the copy comparisons used to read moves.
type labels struct {
	v    engine.View
	name map[engine.ID]string
}

func visible(v engine.View) labels {
	l := labels{v: v, name: map[engine.ID]string{0: "you"}}
	for _, r := range v.Stacks {
		l.add(r.ID, r.Name)
	}
	for _, x := range v.Belt {
		l.add(x.ID, x.Name)
	}
	for _, x := range v.Gear {
		l.add(x.ID, x.Name)
	}
	l.cards(v.Offers)
	l.cards(v.Deck)
	for i, d := range v.Dice {
		l.add(d.ID, d.Name+diePlace(i))
	}
	if v.Combat != nil {
		l.fight(v.Combat)
	}
	return l
}

// The same card can be visible in both the deck and the hand. Keep the
// first name, including "you" for zero when an offer has no ID yet.
func (l labels) add(id engine.ID, name string) {
	if _, seen := l.name[id]; !seen {
		l.name[id] = name
	}
}

func (l labels) cards(all []engine.Card) {
	for _, c := range all {
		l.add(c.ID, c.Name)
	}
}

func (l labels) fight(b *engine.Combat) {
	for i, e := range b.Foes {
		l.add(e.ID, fmt.Sprintf("%d %s", i+1, e.Name))
	}
	l.cards(b.Hand)
	for _, r := range b.Rolls {
		l.add(r.ID, engine.Face(r))
	}
	l.auras(b.Auras)
	for _, e := range b.Foes {
		l.auras(e.Auras)
	}
}

func (l labels) auras(all []engine.Condition) {
	for _, a := range all {
		l.add(a.ID, a.Name)
	}
}

// Headline says a move the way a player would.
func (l labels) headline(c engine.Command) string {
	text := strings.ToUpper(c.Action[:1]) + c.Action[1:]
	if c.Action == "claim" {
		return text + claimed(l.v, c)
	}
	if c.Source != 0 {
		text += " " + l.name[c.Source]
	}
	pay, with := c.Payment(), " with "
	if verbs[c.Action].subject == rollSubject {
		with = " " // nothing is paid, and the move is about the die
	}
	text += l.named(with, pay[:]) + l.named(" ", c.Redraw[:])
	if c.Modify != 0 {
		text += ", changing " + l.name[c.Modify]
	}
	return text + flipped(l.v, c) + l.ending(c)
}

// Two dice that show the same can have different sides underneath.
func flipped(v engine.View, c engine.Command) string {
	if c.Action != "ability" {
		return ""
	}
	i := slices.IndexFunc(v.Combat.Rolls, func(r engine.Roll) bool { return r.ID == c.Roll })
	return becomes(v.Combat.Rolls[i])
}

func (l labels) ending(c engine.Command) string {
	switch {
	case c.Action == "combine":
		return " with " + l.name[c.Target]
	case slices.Contains([]string{"stow", "carve", "bind"}, c.Action):
		return ": " + engine.Labels(l.v, []engine.Command{c})[0]
	case c.Action == "upgrade":
		return " to " + upgraded(l.v, c)
	case c.Target != 0:
		return " on " + l.name[c.Target]
	}
	return ""
}

func upgraded(v engine.View, c engine.Command) string {
	for _, x := range v.Deck {
		if x.ID == c.Source {
			return x.Upgrades[c.Branch-1].Name
		}
	}
	return ""
}

func claimed(v engine.View, c engine.Command) string {
	if c.Branch == 0 {
		if len(v.Offers) > 0 {
			return ", without a card"
		}
		return ""
	}
	return " and take " + v.Offers[c.Branch-1].Name
}

func (l labels) named(before string, ids []engine.ID) string {
	var out []string
	for _, id := range ids {
		if id != 0 {
			out = append(out, l.name[id])
		}
	}
	if len(out) == 0 {
		return ""
	}
	return before + strings.Join(out, ", ")
}
