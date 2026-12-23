package main

import (
	"fmt"
	"slices"
	"strings"

	"knifedrop/headless"
	"knifedrop/player"
	"knifedrop/sim"
)

// cards draws the row, what's ahead of you, and what you're holding.
func (s screen) cards(v *player.Row) {
	name := namer(v)
	key := fmt.Sprintf("Key fragments %d of %d", v.Pieces, v.ForKey)
	if v.HasKey {
		key = "You have this level's key"
	}
	s.say("%s   Gold %d   Deck %d   An empty place has a %d%% chance of a bane, and %d%% of a boon", key, v.Gold, v.Deck, v.Bane, v.Boon)
	if v.Fed > 0 || v.Collars > 0 {
		s.say("The Keeper hits %d harder from sacrifices, and takes %d more from hits because of collars", v.Fed, v.Collars)
	}
	if v.Phase != sim.Resting {
		s.places(v, name)
		s.ahead(v.Ahead)
	}
	if v.Choosing {
		s.say("\nAdd one to the deck:")
		for _, c := range v.Offer {
			s.row("pick "+name(c), fmt.Sprintf("%s. +%d threat", describe(c), c.Price))
		}
		s.row("pick none", "Leave the deck as it is")
	}
	s.holding(v, name)
}

// places draws the row itself, with what's on top of each card.
func (s screen) places(v *player.Row, name func(player.RowCard) string) {
	s.say("\nThe row:")
	for i, p := range v.Places {
		mark := " "
		if i+1 == v.At {
			mark = "@"
		}
		join := map[string]string{"fight": "& ", "effect": "~ "}[p.Link]
		s.say(" %s%d  %s%s", mark, i+1, join, whatsAt(p))
		if p.Card == nil {
			continue
		}
		for _, c := range onTop(*p.Card) {
			s.say("       + %s (%s)", describe(c), name(c))
		}
	}
}

func whatsAt(p player.Spot) string {
	switch {
	case p.Card != nil:
		return describe(*p.Card)
	case p.Ground != "":
		return fmt.Sprintf("empty, with a %s: %s", p.Ground, p.Text)
	}
	return "empty"
}

func onTop(c player.RowCard) []player.RowCard { return slices.Concat(c.Tools, c.Pile) }

// holding draws the cards in your hand and on your belt.
func (s screen) holding(v *player.Row, name func(player.RowCard) string) {
	s.say("\nYour cards (+%d threat if you're still holding them when the round ends):", v.Holding)
	for _, c := range v.Hand {
		s.row(name(c), describe(c)+fits(c))
	}
	for i, c := range v.Belt {
		if c == nil {
			s.say("Belt %d: empty", i+1)
			continue
		}
		s.say("Belt %d: %s, %s%s", i+1, name(*c), describe(*c), fits(*c))
	}
	if v.Waiting > 0 {
		s.say("Monsters you're holding will fight beside the Keeper")
	}
}

func (s screen) ahead(a player.Ahead) {
	s.say("If you walk it, not counting what the fights cost: %s", changes(a))
	for _, f := range a.Fights {
		s.clash(f)
	}
	if a.Keeper {
		s.say("  Threat fills up on the way, and the Keeper comes")
	}
	if a.Dies {
		s.say("  It would kill you")
	}
}

func changes(a player.Ahead) string {
	var parts []string
	for _, n := range []struct {
		what string
		n    int
	}{{"health", a.Health}, {"threat", a.Threat}, {"Strain", a.Strain}, {"gold", a.Gold}, {"items to find", a.Items}} {
		if n.n != 0 {
			parts = append(parts, fmt.Sprintf("%+d %s", n.n, n.what))
		}
	}
	if len(parts) == 0 {
		return "nothing changes"
	}
	return strings.Join(parts, ", ")
}

func (s screen) clash(f player.Clash) {
	where := fmt.Sprintf("at %d", f.From)
	if f.Last > f.From {
		where = fmt.Sprintf("from %d to %d", f.From, f.Last)
	}
	s.say("  Fight %s: %s", where, f.Who)
	for _, why := range f.Why {
		s.say("    %s", why)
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
	return text + uses(c.Uses) + ". " + c.Text
}

func fits(c player.RowCard) string {
	var where []string
	if len(c.Fits) > 0 {
		where = append(where, strings.Trim(fmt.Sprint(c.Fits), "[]"))
	}
	if c.CanStrap {
		where = append(where, "your belt")
	}
	if len(where) == 0 {
		return ""
	}
	return " [fits " + strings.Join(where, ", or ") + "]"
}

// namer is what you'd type for each card, which only needs a number if there's
// another like it.
func namer(v *player.Row) func(player.RowCard) string {
	count := map[sim.DelveCardID]int{}
	for _, c := range everyCard(v) {
		count[c.ID]++
		for _, t := range onTop(c) {
			count[t.ID]++
		}
	}
	return func(c player.RowCard) string {
		if count[c.ID] > 1 {
			return string(headless.CardRef(fmt.Sprintf("%s#%d", c.ID, c.Num)))
		}
		return string(c.ID)
	}
}

// everyCard is all the ones you can see, apart from what's on top of others.
func everyCard(v *player.Row) []player.RowCard {
	all := slices.Concat(v.Hand, v.Offer)
	for _, c := range v.Belt {
		if c != nil {
			all = append(all, *c)
		}
	}
	for _, p := range v.Places {
		if p.Card != nil {
			all = append(all, *p.Card)
		}
	}
	return all
}
