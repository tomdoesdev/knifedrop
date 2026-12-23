package main

import (
	"cmp"
	"fmt"
	"io"
	"maps"
	"slices"
	"strconv"
	"strings"

	"knifedrop/headless"
	"knifedrop/player"
	"knifedrop/sim"
)

// screen draws what the player knows as text. Anything you could type is shown the
// way you'd type it.
type screen struct {
	io.Writer
	v player.View
}

func (s screen) say(format string, args ...any) { fmt.Fprintf(s, format+"\n", args...) }

// row is something you could type, and what it does.
func (s screen) row(typed, about string) { s.say("  %-26s %s", typed, about) }

// whereabouts is how far you've got. There's no round while you choose a path.
func whereabouts(row *player.Row) string {
	level := fmt.Sprintf("%s: level %d of %d", row.Name, row.Level, row.Levels)
	if row.Phase == sim.Routing {
		return level
	}
	return fmt.Sprintf("%s, round %d", level, row.Round)
}

func (s screen) draw() {
	v := s.v
	threat := fmt.Sprintf("Threat %d", v.Threat)
	if v.Row != nil {
		s.say("%s", whereabouts(v.Row))
		threat += fmt.Sprintf(" (level %d, next at %d)", v.Row.Seen, v.Row.NextAt)
	}
	health := fmt.Sprintf("Health %d/%d", v.Health, v.MaxHealth)
	if !v.Between {
		health += fmt.Sprintf("   Block %d", v.Block)
	}
	s.say("%s   %s   %s", v.Adventurer.Name, health, threat)
	if v.Strains > 0 || v.Exhaustion > 0 {
		s.say("Strain %d (%d make you exhausted)   Exhaustion %d", v.Strains, v.ExhaustedAt, v.Exhaustion)
	}
	for _, a := range v.Auras {
		s.say("You're %s. %s", aura(a), a.Text)
	}
	switch {
	case v.Ending != "":
		s.say("\n%s", v.Ending)
	case v.Between:
		s.between()
	default:
		s.fight()
	}
}

func (s screen) between() {
	v := s.v
	if v.Row != nil {
		s.cards(v.Row)
	}
	s.say("\nYou can:")
	for _, c := range v.Choices {
		s.row(write(headless.Record(nil, c.Command)), c.Name+". "+c.Note)
	}
	for _, o := range v.Offer {
		s.technique(o)
	}
	if len(v.Offer) > 0 {
		s.row("refuse", "Learn nothing")
	}
	s.say("\nTo eat when you rest: %s", counted(v.Baggage, itemID))
}

// technique draws one you could learn, and each card you could swap for it.
func (s screen) technique(o player.Offer) {
	s.say("  Learn %s, for your %s: %s", o.Name, o.From, o.Text)
	for _, r := range o.Replaces {
		if r.Why == "" {
			s.row(fmt.Sprintf("learn %s %s", o.ID, r.ID), "In place of "+r.Name)
		}
	}
}

func (s screen) fight() {
	v := s.v
	s.say("\nRound %d   Exertion %d of %d, and %d next turn if you stop now", v.Round, v.Exertion, v.BarSize, v.NextBar)
	switch {
	case v.Dies:
		s.say("If you stop now, you'll DIE")
	case v.Loses > 0:
		s.say("If you stop now, you'll lose %d health", v.Loses)
	}
	if v.Winded {
		s.say("You're winded, so all you can do is end your turn")
	}
	if v.Warning != "" {
		s.say("%s", v.Warning)
	}
	s.say("\nEnemies, in single file. The front %d ranks can hit you up close, and are the easiest to reach:", v.FrontRanks)
	for _, e := range v.Enemies {
		s.say("  %s  %s %d/%d: %s%s%s", e.At, e.Name, e.Health, e.MaxHealth, e.Plan, breaks(e), auras(e.Auras))
	}
	if len(v.Waiting) > 0 {
		s.say("  Waiting behind them: %s", strings.Join(v.Waiting, ", "))
	}
	s.coming()
	s.held()
	s.otherwise()
}

// breaks says what it takes to stop an enemy doing what it's doing.
func breaks(e player.Enemy) string {
	if e.Breaks == 0 {
		return ""
	}
	return fmt.Sprintf(". %d damage breaks it", e.Breaks)
}

// coming is how hard they'll all hit on each of the next few turns, as far as you know.
func (s screen) coming() {
	if len(s.v.Coming) == 0 {
		return
	}
	var later []string
	for _, n := range s.v.Coming[1:] {
		later = append(later, strconv.Itoa(n))
	}
	now := "this turn"
	if s.v.Block > 0 {
		now += fmt.Sprintf(" after your %d block", s.v.Block)
	}
	s.say("Together they'll hit for %d %s, then %s on the turns after, not counting what they haven't started", s.v.Coming[0], now, strings.Join(later, ", "))
}

// held is everything you could use.
func (s screen) held() {
	v := s.v
	s.say("\nHand:")
	for _, c := range v.Hand {
		s.card("play", string(c.ID), c)
	}
	if len(v.Belt) > 0 {
		s.say("Belt:")
	}
	for _, c := range v.Belt {
		s.card("belt", itemName(v.Belt, c), c)
	}
}

// otherwise is what you can do apart from using what you're holding.
func (s screen) otherwise() {
	v := s.v
	s.say("You can also:")
	if v.CanAbility {
		s.row("ability", v.Adventurer.AbilityName+": "+v.Adventurer.Ability)
	}
	end := "End your turn"
	if v.Sheds >= 0 && v.Sheds < len(v.Hand) {
		end += ", which clears the " + v.Hand[v.Sheds].Name
	}
	s.row("end", end)
	switch {
	case v.FreeBelt:
		s.say("Using your belt is free until your turn ends")
	case !v.Quick:
		s.say("You've used your quick action")
	}
	for _, slot := range slices.Sorted(maps.Keys(v.Applied)) {
		s.say("On your %s: %s", slot, v.Applied[slot])
	}
}

// itemName is what you'd type for something on your belt, which only needs a number
// if there's another like it.
func itemName(belt []player.Card, c player.Card) string {
	if slices.ContainsFunc(belt, func(o player.Card) bool { return o.ID == c.ID && o.Num != c.Num }) {
		return fmt.Sprintf("%s#%d", c.ID, c.Num)
	}
	return string(c.ID)
}

// card shows each way to use something, or why there isn't one.
func (s screen) card(verb, name string, c player.Card) {
	typed, about := verb+" "+name, fmt.Sprintf("%s. %s", c.Name, c.Text)
	if !c.Item && !c.Negative {
		about = fmt.Sprintf("[%d] %s", c.Cost, about)
	}
	about += uses(c.Uses)
	if c.Bonus > 0 {
		about += fmt.Sprintf(" (+%d damage now)", c.Bonus)
	}
	switch {
	case c.Clears:
		s.row("clear "+string(c.ID)+" ...", about+" (and name the cards you give up)")
	case !c.Playable:
		s.row("("+name+")", about)
	case len(c.Targets) > 0:
		s.say("  %s", about)
		s.targets(typed, c)
	case len(c.Slots) > 0:
		s.say("  %s", about)
		for _, slot := range c.Slots {
			s.row(fmt.Sprintf("%s on %s", typed, slot), "")
		}
	case len(c.Ways) > 0:
		s.say("  %s", about)
		s.ways(typed, c)
	default:
		s.row(typed, about+over(c.Overexerts))
	}
}

func (s screen) targets(typed string, c player.Card) {
	for _, t := range c.Targets {
		does := fmt.Sprintf("costs %d, takes %d health", t.Cost, t.Loses)
		if c.Item {
			does = fmt.Sprintf("takes %d health", t.Loses)
		}
		if t.Dies {
			does += ", and kills"
		} else if t.Breaks {
			does += ", and breaks what it's doing"
		}
		s.row(fmt.Sprintf("%s %s", typed, t.At), does+over(t.Overexerts))
	}
}

func (s screen) ways(typed string, c player.Card) {
	for _, w := range c.Ways {
		if !w.Works {
			continue
		}
		which := ""
		if w.Finds > 0 {
			which = fmt.Sprintf(" (and name %d from your draw pile)", w.Finds)
		}
		s.row(fmt.Sprintf("%s choose %s", typed, w.Way), w.Text+which)
	}
}

func over(exerts bool) string {
	if exerts {
		return ", and you'd overexert"
	}
	return ""
}

func (s screen) deck() {
	for _, c := range s.v.Deck {
		cleared := ""
		if c.Cleared > 0 {
			cleared = fmt.Sprintf(", %d cleared", c.Cleared)
		}
		s.say("  %d %-18s [%d] %s (%s%s)", c.Count, c.ID, c.Cost, c.Text, c.From, cleared)
	}
}

func (s screen) piles() {
	s.say("Draw pile, in no order: %s", strings.Join(s.v.Draw, ", "))
	s.say("Discard pile: %s", strings.Join(s.v.Discard, ", "))
	s.say("Graveyard: %s", strings.Join(s.v.Graveyard, ", "))
}

func aura(a player.Aura) string {
	name := strings.ToLower(a.Name)
	if a.Stacks > 0 {
		name += fmt.Sprintf(" (%d)", a.Stacks)
	}
	if a.Left > 0 {
		name += fmt.Sprintf(" for %d more turns", a.Left)
	}
	return name
}

func auras(all []player.Aura) string {
	text := ""
	for _, a := range all {
		text += "; " + aura(a)
	}
	return text
}

func itemID(i player.Item) sim.CardID { return i.ID }

func uses(left int) string {
	if left == 0 {
		return ""
	}
	return fmt.Sprintf(" (%d left)", left)
}

// counted lists things by the name you'd type.
func counted[T any](all []T, id func(T) sim.CardID) string {
	count := map[sim.CardID]int{}
	for _, each := range all {
		count[id(each)]++
	}
	var parts []string
	for _, id := range slices.Sorted(maps.Keys(count)) {
		part := string(id)
		if count[id] > 1 {
			part = fmt.Sprintf("%d %s", count[id], id)
		}
		parts = append(parts, part)
	}
	return cmp.Or(strings.Join(parts, ", "), "nothing")
}
