package main

import (
	"fmt"
	"slices"
	"strings"

	"knifedrop/headless"
	"knifedrop/player"
	"knifedrop/sim"
)

// summary shows the planning advice that applies in this dungeon.
func (s screen) summary(v *player.Row) {
	advice := v.Advice
	if advice == "" {
		advice = fmt.Sprintf("An empty place has a %d%% chance of a bane, and %d%% of a boon", v.Bane, v.Boon)
	}
	s.say("Gold %d   Deck %d   %s", v.Gold, v.Deck, advice)
	if v.Fed > 0 || v.Collars > 0 {
		s.say("The Keeper hits %d harder from sacrifices, and takes %d more from hits because of collars", v.Fed, v.Collars)
	}
}

// cards draws the row, what's ahead of you, and what you're holding.
func (s screen) cards(v *player.Row) {
	name := namer(v)
	s.summary(v)
	if v.Phase == sim.Routing {
		s.level(v.Map)
	} else {
		s.heading(v.Map)
		s.places(v, name)
		s.ahead(v.Ahead)
	}
	if v.Choosing {
		s.say("\nTake one with you. A tool goes in your hand, and anything else in the deck:")
		for _, c := range v.Offer {
			s.offered(c, name(c))
		}
		s.row("pick none", "Take nothing")
	}
	s.holding(v, name)
}

func (s screen) offered(c player.RowCard, name string) {
	if c.NoPick != "" {
		s.say("  %s, but %s", describe(c), c.NoPick)
		return
	}
	s.row("pick "+name, fmt.Sprintf("%s. +%d threat", describe(c), c.Price))
}

// level draws the map. Each dash is a round, and each stop has the number you'd type
// to go there.
func (s screen) level(m player.Map) {
	s.say("\nThe map of this level. Each dash is a round:")
	for i, stop := range m.Stops {
		s.say(" %s%d  %-7s %-46s %s", mark(m, i), i, stop.Name, paths(m, stop), stop.Text)
	}
	if m.Shorter {
		s.say("If you don't rest here, your next path is a round shorter")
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
		s.say("On your way to the %s: %s left, with this one. %s", m.Stops[m.To].Name, player.Rounds(m.Left), m.Stops[m.To].Text)
	}
}

// paths is everywhere you can go from a stop, such as "-- 4 Camp".
func paths(m player.Map, from player.Stop) string {
	var all []string
	for _, p := range from.Paths {
		all = append(all, fmt.Sprintf("%s %d %s", strings.Repeat("-", p.Rounds), p.To, m.Stops[p.To].Name))
	}
	return strings.Join(all, ", ")
}

// places draws the row itself, or every floor of a board.
func (s screen) places(v *player.Row, name func(player.RowCard) string) {
	if v.Floors > 1 {
		s.board(v)
	} else {
		s.say("\nThe row:")
	}
	for i := range v.Places {
		if v.Floors > 1 && i%v.Wide == 0 {
			s.say(" Floor %d", i/v.Wide+1)
		}
		s.place(v, i, name)
	}
}

// place draws one of them, with what's on top of the card there.
func (s screen) place(v *player.Row, i int, name func(player.RowCard) string) {
	p, mark := v.Places[i], " "
	if i+1 == v.At {
		mark = "@"
	}
	join := map[string]string{"fight": "& ", "effect": "~ "}[p.Link]
	s.say(" %s%d  %s%s", mark, i+1, join, whatsAt(p))
	s.background(p)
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

// reaching is what a card on a board touches, leaving out the empty places.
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

// background is what's waiting in a place, and what it does for whatever's there.
func (s screen) background(p player.Spot) {
	switch {
	case p.Ground == "":
	case p.Card == nil && p.With != "":
		s.say("       %s", p.With)
	case p.Card != nil && p.Under != "":
		s.say("       on a %s. %s", p.Ground, p.Under)
	case p.Card != nil:
		s.say("       covers a %s", p.Ground)
	}
}

func whatsAt(p player.Spot) string {
	switch {
	case p.Card != nil:
		return describe(*p.Card)
	case p.Ground != "":
		return fmt.Sprintf("empty, with a %s. Left empty: %s", p.Ground, p.Text)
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
		reward := fmt.Sprintf("%d memories", p.Memories)
		if p.Memories == 1 {
			reward = "1 memory"
		}
		s.say("  Prize at %d, danger %d → %s", p.Place, p.Danger, reward)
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
	}{{"health", a.Health}, {"threat", a.Threat}, {"Strain", a.Strain}, {"gold", a.Gold}, {"items to find", a.Items}, {"items left behind, with no room for them", a.Left}} {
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
		if f.Tired {
			arrival = "arrive tired"
		}
		where += fmt.Sprintf(" (danger %d, %s)", f.Danger, arrival)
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
	if c.Forced {
		text += ", the dungeon's, so you can't leave it out"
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

// showMap is for looking at it on the way somewhere, or in a fight.
func (s screen) showMap() {
	if s.v.Row == nil {
		s.say("There's no map here.")
		return
	}
	s.level(s.v.Row.Map)
	s.heading(s.v.Row.Map)
}
