package main

import (
	"fmt"
	"strings"

	"knifedrop/headless"
	"knifedrop/player"
	"knifedrop/sim"
)

// cards draws the row, what's ahead of you, and what you're holding.
func (s screen) cards(v *player.Row) {
	name := namer(v)
	key := fmt.Sprintf("Key fragments %d of 3", v.Pieces)
	if v.HasKey {
		key = "You have this level's key"
	}
	s.say("%s   Gold %d   Deck %d   An empty place has a %d%% chance of a bane, and %d%% of a boon", key, v.Gold, v.Deck, v.Bane, v.Boon)
	if v.Fed > 0 || v.Collars > 0 {
		s.say("The Keeper hits %d harder from sacrifices, and takes %d more from hits because of collars", v.Fed, v.Collars)
	}
	if v.Phase != sim.Resting {
		s.say("\nThe row:")
		for i, p := range v.Places {
			mark := " "
			if i+1 == v.At {
				mark = "@"
			}
			join := map[string]string{"fight": "& ", "effect": "~ "}[p.Link]
			text := "empty"
			if p.Ground != "" {
				text = fmt.Sprintf("empty, with a %s: %s", p.Ground, p.Text)
			}
			if p.Card != nil {
				text = describe(*p.Card)
			}
			s.say(" %s%d  %s%s", mark, i+1, join, text)
			if p.Card == nil {
				continue
			}
			for _, c := range append(p.Card.Tools, p.Card.Pile...) {
				s.say("       + %s (%s)", describe(c), name(c))
			}
		}
		s.ahead(v.Ahead)
	}
	if v.Choosing {
		s.say("\nAdd one to the deck:")
		for _, c := range v.Offer {
			s.row("pick "+name(c), fmt.Sprintf("%s. +%d threat", describe(c), c.Price))
		}
		s.row("pick none", "Leave the deck as it is")
	}
	s.say("\nYour cards (+%d threat if you're still holding them when the round ends):", v.Holding)
	for _, c := range v.Hand {
		s.row(name(c), describe(c)+places(c))
	}
	for i, c := range v.Belt {
		if c == nil {
			s.say("Row belt %d: empty", i+1)
			continue
		}
		s.say("Row belt %d: %s, %s%s", i+1, name(*c), describe(*c), places(*c))
	}
	if v.Waiting > 0 {
		s.say("Monsters you're holding will fight beside the Keeper")
	}
}

func (s screen) ahead(a player.Ahead) {
	var parts []string
	for _, n := range []struct {
		what string
		n    int
	}{{"health", a.Health}, {"threat", a.Threat}, {"Strain", a.Strain}, {"gold", a.Gold}, {"items", a.Items}} {
		if n.n != 0 {
			parts = append(parts, fmt.Sprintf("%+d %s", n.n, n.what))
		}
	}
	if len(parts) == 0 {
		parts = []string{"nothing changes"}
	}
	s.say("If you walk it, not counting what the fights cost: %s", strings.Join(parts, ", "))
	for _, f := range a.Fights {
		where := fmt.Sprintf("at %d", f.From)
		if f.Last > f.From {
			where = fmt.Sprintf("from %d to %d", f.From, f.Last)
		}
		s.say("  Fight %s: %s", where, f.Who)
		for _, why := range f.Why {
			s.say("    %s", why)
		}
	}
	if a.Keeper {
		s.say("  Threat fills up on the way, and the Keeper comes")
	}
	if a.Dies {
		s.say("  It would kill you")
	}
}

func describe(c player.RowCard) string {
	text := fmt.Sprintf("%s, level %d", c.Name, c.Level)
	if c.Fixed {
		text += ", fixed"
	}
	if c.Given {
		return text + ", face down for the Keeper: " + fmt.Sprintf("-%d threat", c.Relief)
	}
	if c.Grows != "" {
		text += ", grows each " + c.Grows
	}
	return text + ". " + c.Text
}

func places(c player.RowCard) string {
	if len(c.Fits) == 0 {
		return ""
	}
	return " [fits " + strings.Trim(fmt.Sprint(c.Fits), "[]") + "]"
}

// namer is what you'd type for each card, which only needs a number if there's
// another like it.
func namer(v *player.Row) func(player.RowCard) string {
	count := map[sim.DelveCardID]int{}
	add := func(c player.RowCard) {
		count[c.ID]++
		for _, t := range append(c.Tools, c.Pile...) {
			count[t.ID]++
		}
	}
	for _, c := range append(v.Hand, v.Offer...) {
		add(c)
	}
	for _, c := range v.Belt {
		if c != nil {
			add(*c)
		}
	}
	for _, p := range v.Places {
		if p.Card != nil {
			add(*p.Card)
		}
	}
	return func(c player.RowCard) string {
		if count[c.ID] > 1 {
			return string(headless.CardRef(fmt.Sprintf("%s#%d", c.ID, c.Num)))
		}
		return string(c.ID)
	}
}
