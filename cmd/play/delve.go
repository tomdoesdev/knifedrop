package main

import (
	"cmp"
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
	if v.Collars > 0 {
		s.say("Because of the collars you found, %s", s.catalog.Collared(v.Collars))
	}
}

// cards draws the board, what's ahead of you, and what you're holding.
func (s screen) cards(v *player.Row) {
	if v.Stacks != nil {
		s.table(v)
		return
	}
	name := namer(v)
	s.summary(v)
	switch v.Phase {
	case sim.Choosing:
		s.found(v)
	default:
		s.level(v)
		s.stair(v, name)
		s.visit(v.Visit, s.v.Memories)
		s.ahead(v.Ahead)
	}
	s.holding(v, name)
}

// found is a reward before accepting it.
func (s screen) found(v *player.Row) {
	s.say("\nReward. Cards you can take: %d. You keep them for the rest of the run:", v.Picks)
	for _, c := range v.Found {
		s.row("pick "+string(c.ID), c.Name+". "+s.costing(c.Item, c.Cost, c.Dice)+withCritical(c.Text, c.Super)+having(&c))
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

// level is every grid on this one, and what each ends with.
func (s screen) level(v *player.Row) {
	s.say("\nThe grids on this level, and what each ends with:")
	for i, g := range v.Grids {
		mark := " "
		if i+1 == v.Round {
			mark = "@"
		}
		s.say(" %s%d  %s", mark, i+1, cmp.Or(strings.Join(g.Names(), ", then "), "nothing extra"))
	}
}

func inShort(place int, c *player.RowCard) string {
	switch {
	case c == nil:
		return fmt.Sprintf("%d -", place)
	case c.Level > 1 && c.Kind != sim.Stopping:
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
	s.loadout(v.Phase == sim.Placing || v.Visit != nil)
	if v.NoWalk != "" {
		s.say("You can't start yet: %s", v.NoWalk)
	}
	if v.Waiting > 0 {
		s.say("Any monsters still in your hand will fight beside the Keeper")
	}
}

func (s screen) ahead(a player.Ahead) {
	if a.Unknown {
		s.say("Nobody can tell where this route leads")
		return
	}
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
	if a.Dies {
		s.say("  This would kill you")
	}
}

func (s screen) prize(p player.Prize) {
	if len(p.Gives) == 0 {
		s.say("  %s at %d gives nothing unless you win a fight on this route", p.Name, p.Place)
		return
	}
	s.say("  %s at %d, with %d danger: %s", p.Name, p.Place, p.Danger, strings.Join(p.Gives, ", "))
}

func changes(a player.Ahead) string {
	var parts []string
	for _, n := range []struct {
		what string
		n    int
	}{{"health", a.Health}, {"threat", a.Threat}, {"items to find", a.Items}, {"memories", a.Memories}} {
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
		arrival := ""
		if f.Rested {
			arrival = ", arrive rested"
		}
		where += fmt.Sprintf(" (danger %d%s)", f.Danger, arrival)
	}
	s.say("  Fight %s: %s", where, f.Who)
	for _, why := range f.Why {
		s.say("    %s", why)
	}

}

func describe(c player.RowCard) string {
	if c.Kind == sim.Stopping {
		return c.Name + ". " + c.Text
	}
	text := fmt.Sprintf("%s, level %d", c.Name, c.Level)
	if c.Fixed {
		text += ", fixed"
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
	if v.Stacks != nil {
		return stackFaces(v.Stacks)
	}
	all := slices.Clone(v.Hand)
	for _, p := range v.Places {
		if p.Card != nil {
			all = append(all, *p.Card)
		}
	}
	return all
}

// showLevel is for looking at it in a fight.
func (s screen) showLevel() {
	if r := s.v.Row; r != nil && r.Stacks != nil {
		s.say("%s", whereabouts(r))
		s.stackSummary(r)
		return
	}
	if s.v.Row == nil {
		s.say("There are no grids here.")
		return
	}
	s.level(s.v.Row)
	for _, g := range s.v.Row.Grids {
		for _, c := range g.Ends {
			s.say("  %s", describe(c))
		}
	}
}
