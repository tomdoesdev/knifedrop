package main

import (
	"fmt"
	"slices"
	"strings"

	"knifedrop/headless"
	"knifedrop/player"
	"knifedrop/sim"
)

// summary is how things stand, and how to plan.
func (s screen) summary(v *player.Row) {
	s.say("Cards in your deck: %d", v.Deck)
	s.say("%s", v.Advice)
	if len(v.Following) > 0 {
		s.say("Following you, so they'll be in your next fight: %s", strings.Join(v.Following, ", "))
	}
	if len(v.Kept) > 0 {
		s.say("Coming back to you next round: %s", strings.Join(v.Kept, ", "))
	}
	if v.Collars > 0 {
		s.say("Because of the collars you found, %s", sim.Collared(v.Collars))
	}
}

// cards draws the board, what's ahead of you, and what you're holding.
func (s screen) cards(v *player.Row) {
	name := namer(v)
	s.summary(v)
	switch v.Phase {
	case sim.Routing:
		s.level(v.Map)
		s.visit(v.Visit, s.v.Memories)
	case sim.Choosing:
		s.found(v)
	default:
		s.heading(v.Map)
		s.stair(v, name)
		s.ahead(v.Ahead)
	}
	s.holding(v, name)
}

// found is a reward before accepting it.
func (s screen) found(v *player.Row) {
	s.say("\nReward. Cards you can take: %d. You keep them for the rest of the run:", v.Picks)
	for _, c := range v.Found {
		s.row("pick "+string(c.ID), fmt.Sprintf("%s. Costs %d. %s", c.Name, c.Cost, withCritical(c.Text, c.Super)))
	}
	for _, f := range v.FoundFragments {
		s.row("pick "+string(f.ID), fmt.Sprintf("%s, from the %s. %s", f.Name, f.Class, f.Text))
	}
	if v.Rerolls > 0 {
		s.row("reroll", "Swap them for different ones, once")
	}
	if v.Decline > 0 {
		s.row("pick none", fmt.Sprintf("Take %d memories instead", v.Decline))
	} else {
		s.row("pick none", "Take nothing more")
	}
	s.notes(notesIn(v.Found))
}

// level draws the map. Each stop has the number you'd type to go there.
func (s screen) level(m player.Map) {
	s.say("\nThe map of this level. There's a stair to climb before each stop, unless it says there isn't:")
	for i, stop := range m.Stops {
		s.say(" %s%-2d %-28s %-46s %s", mark(m, i), i, stopName(stop), paths(m, stop), stop.Text)
	}
}

// stopName says who you'd meet, if it's an elite.
func stopName(stop player.Stop) string {
	switch {
	case stop.Elite != nil:
		return fmt.Sprintf("%s (%s, %s)", stop.Name, stop.Elite.Name, strings.Join(stop.Elite.Classes, " and "))
	case stop.Quiet:
		return stop.Name + " (no stair)"
	}
	return stop.Name
}

// mark is where you are, and where you're going.
func mark(m player.Map, stop int) string {
	switch {
	case stop == m.From:
		return "@"
	case stop == m.To && m.To > 0:
		return ">"
	}
	return " "
}

// heading is the part of the map you're on. You can look at the rest whenever you like.
func (s screen) heading(m player.Map) {
	if m.To > 0 {
		s.say("On your way to the %s. %s", m.Stops[m.To].Name, m.Stops[m.To].Text)
	}
}

// paths is everywhere you can go from a stop, such as "-> 4 Camp".
func paths(m player.Map, from player.Stop) string {
	var all []string
	for _, to := range from.Paths {
		all = append(all, fmt.Sprintf("-> %d %s", to, m.Stops[to].Name))
	}
	return strings.Join(all, ", ")
}

func inShort(place int, c *player.RowCard) string {
	switch {
	case c == nil:
		return fmt.Sprintf("%d -", place)
	case c.Level > 1:
		return fmt.Sprintf("%d %s %d", place, c.Name, c.Level)
	}
	return fmt.Sprintf("%d %s", place, c.Name)
}

// holding draws the cards in your hand.
func (s screen) holding(v *player.Row, name func(player.RowCard) string) {
	s.say("\nYour hand. Monsters you keep gain a level after you walk:")
	for _, c := range v.Hand {
		text := describe(c)
		if c.Holding > 0 {
			text += fmt.Sprintf(" (+%d threat if you keep it)", c.Holding)
		}
		s.row(name(c), text)
	}
	s.loadout(v.Phase == sim.Placing)
	if v.NoWalk != "" {
		s.say("You can't start yet: %s", v.NoWalk)
	}
	if v.Waiting > 0 {
		s.say("Any monsters still in your hand will fight beside the Keeper")
	}
}

func (s screen) ahead(a player.Ahead) {
	s.say("If you walk this route and win every fight: %s", changes(a))
	if a.Keeper {
		s.say("Your threat is full, so the Keeper stops you. You lose any prizes you haven't reached.")
	}
	for _, step := range a.Route {
		s.say("  %2d  %s", step.Place, player.StepLabel(step))
	}
	for _, f := range a.Fights {
		s.clash(f)
	}
	for _, p := range a.Prizes {
		s.prize(p)
	}
	for _, o := range a.Odds {
		s.gamble(o)
	}
	for _, j := range a.Judged {
		s.say("  Challenge at %d, %s: %s. Fights it applies to: %d", j.Place, j.Name, j.Text, j.Fights)
	}
	if a.Dies {
		s.say("  This would kill you")
	}
}

func (s screen) gamble(o player.Odds) {
	s.say("  %s at %d: %d of its %d marks are good. If it goes well: %s. If it goes badly: %s", o.Name, o.Place, o.Good, o.Marks, o.Well, o.Badly)
}

func (s screen) prize(p player.Prize) {
	if len(p.Gives) == 0 {
		s.say("  %s at %d gives nothing, because it touches no fight you win", p.Name, p.Place)
		return
	}
	s.say("  %s at %d, with %d danger: %s", p.Name, p.Place, p.Danger, strings.Join(p.Gives, ", "))
}

// challenges is what the terrain around this fight is asking of you.
func (s screen) challenges(v *player.Row) {
	if v == nil {
		return
	}
	for _, c := range v.Challenges {
		so := "broken"
		if c.Kept {
			so = "kept"
		}
		s.say("Challenge, %s: %s. If you won now: %s", c.Name, c.Text, so)
	}
}

func changes(a player.Ahead) string {
	var parts []string
	for _, n := range []struct {
		what string
		n    int
	}{{"health", a.Health}, {"threat", a.Threat}, {"Strain", a.Strain}, {"items to find", a.Items}, {"memories", a.Memories}} {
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
	if f.Danger > 0 {
		arrival := "fresh"
		switch {
		case f.Tired:
			arrival = "arrive tired"
		case f.Rested:
			arrival = "arrive rested"
		}
		where += fmt.Sprintf(" (danger %d, %s)", f.Danger, arrival)
	}
	s.say("  Fight %s: %s", where, f.Who)
	for _, why := range f.Why {
		s.say("    %s", why)
	}
	if f.Gap != "" {
		s.say("    %s", f.Gap)
	}
}

func describe(c player.RowCard) string {
	text := fmt.Sprintf("%s, level %d", c.Name, c.Level)
	if c.Fixed {
		text += ", fixed"
	}
	if c.Forced {
		text += ". The dungeon put it here, so you can't leave it out"
	}
	if c.Floor > 0 {
		text += fmt.Sprintf(", and it stays on floor %d", c.Floor)
	}
	if c.Grows != "" {
		text += ", grows each " + c.Grows
	}
	return text + ". " + c.Text
}

// namer is what you'd type for each card, which only needs a number if there's
// another like it.
func namer(v *player.Row) func(player.RowCard) string {
	count := map[sim.DelveCardID]int{}
	for _, c := range everyCard(v) {
		count[c.ID]++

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
	all := slices.Clone(v.Hand)
	for _, p := range v.Places {
		if p.Card != nil {
			all = append(all, *p.Card)
		}
	}
	return all
}

// showMap is for looking at it on the way somewhere, or in a fight.
func (s screen) showMap() {
	if s.v.Row == nil {
		s.say("There's no map here.")
		return
	}
	s.level(s.v.Row.Map)
	s.heading(s.v.Row.Map)
}
