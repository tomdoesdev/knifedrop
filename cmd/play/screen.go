package main

import (
	"cmp"
	"fmt"
	"io"
	"maps"
	"slices"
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

func (s screen) draw() {
	v := s.v
	threat := fmt.Sprintf("Threat %d", v.Threat)
	if v.Row != nil {
		s.say("%s: level %d of %d, round %d", v.Row.Name, v.Row.Level, v.Row.Levels, v.Row.Round)
		threat += fmt.Sprintf(" (level %d, next at %d)", v.Row.Seen, v.Row.NextAt)
	}
	s.say("%s   Health %d/%d   %s   Weight %d (comfortable up to %d)", v.Adventurer.Name, v.Health, v.MaxHealth, threat, v.Weight, v.Load)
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
	s.say("\nBelt: %s\nPack: %s\nBaggage: %s", counted(v.Belt, func(c player.Card) sim.CardID { return c.ID }), counted(v.Pack, itemID), counted(v.Baggage, itemID))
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
	s.say("\nRound %d   Block %d   Exertion %d of %d (%d blocked by weight), and %d next turn if you stop now", v.Round, v.Block, v.Exertion, v.BarSize, v.Blocked, v.NextBar)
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
		s.say("  %s  %s %d/%d: %s%s", e.At, e.Name, e.Health, e.MaxHealth, e.Plan, auras(e.Auras))
	}
	if len(v.Waiting) > 0 {
		s.say("  Waiting behind them: %s", strings.Join(v.Waiting, ", "))
	}
	s.held()
	if len(v.Rummaged) > 0 {
		s.rummaged() // and you can't do anything else until you choose
		return
	}
	s.otherwise()
}

// held is everything you could use, or will soon.
func (s screen) held() {
	v := s.v
	s.say("\nHand:")
	for _, c := range v.Hand {
		s.card("play", c)
	}
	if len(v.Belt) > 0 {
		s.say("Belt:")
	}
	for _, c := range v.Belt {
		s.card("belt", c)
	}
	s.say("Pack: %s", counted(v.Pack, itemID))
	if len(v.Aside) > 0 {
		s.say("In your hand next turn: %s", counted(v.Aside, itemID))
	}
}

func (s screen) rummaged() {
	s.say("Take one of these, and it's in your hand next turn:")
	for _, i := range s.v.Rummaged {
		s.row("take "+string(i.ID), i.Name+": "+i.Text+uses(i.Uses)+". "+rummageNoise(s.v))
	}
	s.row("refuse", "Take nothing. No noise, and next time you'll find the next few")
}

// otherwise is what you can do apart from using what you're holding.
func (s screen) otherwise() {
	v := s.v
	s.say("You can also:")
	if v.CanAbility {
		s.row("ability", v.Adventurer.AbilityName+": "+v.Adventurer.Ability)
	}
	if v.CanRummage {
		s.row("rummage", "Find items in your pack. If you take one: "+rummageNoise(v))
	}
	s.drops()
	end := "End your turn"
	if v.Sheds >= 0 && v.Sheds < len(v.Hand) {
		end += ", which clears the " + v.Hand[v.Sheds].Name
	}
	s.row("end", end)
	if !v.Quick {
		s.say("You've used your quick action")
	}
	for _, slot := range slices.Sorted(maps.Keys(v.Applied)) {
		s.say("On your %s: %s", slot, v.Applied[slot])
	}
}

// drops is each kind of baggage you could leave behind.
func (s screen) drops() {
	all := s.v.Baggage
	for i, b := range all {
		if b.Drops && !slices.ContainsFunc(all[:i], func(o player.Item) bool { return o.ID == b.ID }) {
			s.row("drop "+string(b.ID), fmt.Sprintf("Frees up %d weight", b.Weight))
		}
	}
}

// card shows each way to use something, or why there isn't one.
func (s screen) card(verb string, c player.Card) {
	typed, about := verb+" "+string(c.ID), fmt.Sprintf("%s. %s", c.Name, c.Text)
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
		s.row("("+string(c.ID)+")", about)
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

func rummageNoise(v player.View) string {
	if v.RummageNoise == 0 {
		return "silent"
	}
	return fmt.Sprintf("+%d threat", v.RummageNoise)
}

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
