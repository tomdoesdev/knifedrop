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
	s.say("Deck %d   Experience %d of %d for a memory", v.Deck, s.v.Experience, s.v.ExperienceFor)
	s.say("%s", v.Advice)
	if len(v.Following) > 0 {
		s.say("Following you, and in your next fight: %s", strings.Join(v.Following, ", "))
	}
	if len(v.Kept) > 0 {
		s.say("Coming back to you next round: %s", strings.Join(v.Kept, ", "))
	}
	if v.Collars > 0 {
		s.say("The Keeper takes %d more from hits, because of the collars you found", v.Collars)
	}
}

// cards draws the board, what's ahead of you, and what you're holding.
func (s screen) cards(v *player.Row) {
	name := namer(v)
	s.summary(v)
	switch v.Phase {
	case sim.Routing:
		s.level(v.Map)
	case sim.Choosing:
		s.found(v)
	default:
		s.heading(v.Map)
		s.places(v, name)
		s.ahead(v.Ahead)
	}
	s.holding(v, name)
}

// found is what's in an unknown memory.
func (s screen) found(v *player.Row) {
	s.say("\nAn unknown memory. It isn't yours, but it could be. Cards you can take: %d. They're in your deck for the rest of the run:", v.Picks)
	for _, c := range v.Found {
		s.row("pick "+string(c.ID), fmt.Sprintf("%s. [%d] %s", c.Name, c.Cost, withCritical(c.Text, c.Super)))
	}
	s.row("pick none", "Leave the rest")
	s.notes(notesIn(v.Found))
}

// level draws the map. Each stop has the number you'd type to go there.
func (s screen) level(m player.Map) {
	s.say("\nThe map of this level. Each path is one board to walk:")
	for i, stop := range m.Stops {
		s.say(" %s%d  %-7s %-46s %s", mark(m, i), i, stop.Name, paths(m, stop), stop.Text)
	}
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

// places draws every floor of the board.
func (s screen) places(v *player.Row, name func(player.RowCard) string) {
	s.board(v)
	for i := range v.Places {
		if i%v.Wide == 0 {
			s.floor(v, i/v.Wide)
		}
		s.place(v, i, name)
	}
}

// floor is the start of one, with what it asks for.
func (s screen) floor(v *player.Row, floor int) {
	if floor >= len(v.Asks) {
		s.say(" Floor %d", floor+1)
		return
	}
	a, so := v.Asks[floor], "not yet"
	switch {
	case a.Met:
		so = "done"
	case v.Phase != sim.Placing:
		so = "missed"
	}
	s.say(" Floor %d asks you to: %s [%s]. %s", a.Floor, a.Text, so, a.Then)
}

// place draws one of them, with what's on top of the card there.
func (s screen) place(v *player.Row, i int, name func(player.RowCard) string) {
	p, mark := v.Places[i], " "
	if i+1 == v.At {
		mark = "@"
	}
	join := map[string]string{"fight": "& ", "effect": "~ "}[p.Link]
	s.say(" %s%d  %s%s", mark, i+1, join, whatsAt(p))
	if p.Card == nil {
		return
	}
	s.reaching(v, i)
	for _, c := range onTop(*p.Card) {
		s.say("       + %s (%s)", describe(c), name(c))
	}
}

// board draws every floor at once, so you can see what's above what. The details of each
// place come after it.
func (s screen) board(v *player.Row) {
	s.say("\nThe board. Walk each floor from left to right, then take the stairs down to the next:")
	for from := 0; from < len(v.Places); from += v.Wide {
		line := ""
		for i, p := range v.Places[from : from+v.Wide] {
			line += fmt.Sprintf(" %-24s", inShort(from+i+1, p.Card))
		}
		s.say(" %s", strings.TrimRight(line, " "))
	}
	s.say("")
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

// reaching is what a card touches, leaving out the empty places.
func (s screen) reaching(v *player.Row, i int) {
	c := v.Places[i].Card
	if len(c.Reaches) == 0 {
		return
	}
	var near []string
	for _, at := range c.Reaches[i] {
		if other := v.Places[at-1].Card; other != nil {
			near = append(near, fmt.Sprintf("%s at %d", other.Name, at))
		}
	}
	if len(near) > 0 {
		s.say("       touches %s", strings.Join(near, ", "))
	}
}

func whatsAt(p player.Spot) string {
	switch {
	case p.Card != nil:
		return describe(*p.Card)
	case p.Rest != "":
		return "empty. " + p.Rest
	}
	return "empty"
}

func onTop(c player.RowCard) []player.RowCard {
	all := slices.Concat(c.Tools, c.Pile)
	if c.Given != nil {
		all = append(all, *c.Given)
	}
	return all
}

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
	if v.NoWalk != "" {
		s.say("You can't set off yet: %s", v.NoWalk)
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
	for _, p := range a.Prizes {
		s.prize(p)
	}
	for _, o := range a.Odds {
		s.gamble(o)
	}
	for _, j := range a.Judged {
		s.say("  Challenge at %d, %s: %s. Fights it goes by: %d", j.Place, j.Name, j.Text, j.Fights)
	}
	if a.Keeper {
		s.say("  Threat fills up before the round is over, and the Keeper comes")
	}
	if a.Dies {
		s.say("  It would kill you")
	}
}

func (s screen) gamble(o player.Odds) {
	s.say("  %s at %d: %d of its %d marks are good. Well: %s. Badly: %s", o.Name, o.Place, o.Good, o.Marks, o.Well, o.Badly)
	if o.Left > 0 {
		s.say("    You'd have to leave behind %d of the items", o.Left)
	}
}

func (s screen) prize(p player.Prize) {
	if len(p.Gives) == 0 {
		s.say("  %s at %d touches no fights, so it's worth nothing", p.Name, p.Place)
		return
	}
	s.say("  %s at %d, for %d danger: %s", p.Name, p.Place, p.Danger, strings.Join(p.Gives, ", "))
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
	}{{"health", a.Health}, {"threat", a.Threat}, {"Strain", a.Strain}, {"items to find", a.Items}, {"experience", a.Experience}, {"memories", a.Memories}, {"items left behind, with no room for them", a.Left}} {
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
		text += ", the dungeon's, so you can't leave it out"
	}
	if c.Floor > 0 {
		text += fmt.Sprintf(", and it stays on floor %d", c.Floor)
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
	all := slices.Clone(v.Hand)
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

// showMap is for looking at it on the way somewhere, or in a fight.
func (s screen) showMap() {
	if s.v.Row == nil {
		s.say("There's no map here.")
		return
	}
	s.level(s.v.Row.Map)
	s.heading(s.v.Row.Map)
}
