package play

import (
	"fmt"
	"slices"
	"strings"

	"knifedrop/engine"
)

// Who names anything that the player can see, or nothing for the rest.
func who(v engine.View, id engine.ID) string {
	if id == 0 {
		return "you"
	}
	for _, l := range known(v) {
		if i := slices.IndexFunc(l.all, func(x thing) bool { return x.id == id }); i >= 0 {
			return l.all[i].name + l.all[i].more
		}
	}
	return ""
}

func known(v engine.View) []list {
	out := []list{stacks(v), belt(v), gear(v), cards("offers", v.Offers), cards("deck", v.Deck), dice(v)}
	b := v.Combat
	if b == nil {
		return out
	}
	ranks := foes(b)
	for i := range ranks.all { // a place tells two enemies with one name apart
		ranks.all[i].name = fmt.Sprintf("%d %s", i+1, ranks.all[i].name)
	}
	out = append(out, ranks, cards("hand", b.Hand), rolls(b), conditions(b.Auras))
	for _, e := range b.Foes {
		out = append(out, conditions(e.Auras))
	}
	return out
}

func conditions(all []engine.Condition) list {
	l := list{what: "conditions"}
	for _, c := range all {
		l.all = append(l.all, thing{id: c.ID, name: c.Name})
	}
	return l
}

// Headline says a move the way a player would.
func headline(v engine.View, c engine.Command) string {
	text := strings.ToUpper(c.Action[:1]) + c.Action[1:]
	if c.Action == "claim" {
		return text + claimed(v, c)
	}
	if c.Source != 0 {
		text += " " + who(v, c.Source)
	}
	pay, with := c.Payment(), " with "
	if verbs[c.Action].subject == rollSubject {
		with = " " // nothing is paid, and the move is about the die
	}
	text += named(v, with, pay[:]) + named(v, " ", c.Redraw[:])
	if c.Modify != 0 {
		text += ", changing " + who(v, c.Modify)
	}
	return text + flipped(v, c) + ending(v, c)
}

// Two dice that show the same can have different sides underneath.
func flipped(v engine.View, c engine.Command) string {
	if c.Action != "ability" {
		return ""
	}
	i := slices.IndexFunc(v.Combat.Rolls, func(r engine.Roll) bool { return r.ID == c.Roll })
	return becomes(v.Combat.Rolls[i])
}

func ending(v engine.View, c engine.Command) string {
	switch {
	case c.Action == "combine":
		return " with " + who(v, c.Target)
	case slices.Contains([]string{"stow", "carve", "bind"}, c.Action):
		return ": " + engine.Labels(v, []engine.Command{c})[0]
	case c.Action == "upgrade":
		return " to " + upgraded(v, c)
	case c.Target != 0:
		return " on " + who(v, c.Target)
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

func named(v engine.View, before string, ids []engine.ID) string {
	var out []string
	for _, id := range ids {
		if id != 0 {
			out = append(out, who(v, id))
		}
	}
	if len(out) == 0 {
		return ""
	}
	return before + strings.Join(out, ", ")
}
