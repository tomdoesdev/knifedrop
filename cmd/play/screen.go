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
	noise := fmt.Sprintf("Attention %d (next level at %d)", v.Attention, v.NextLevel)
	switch {
	case v.Place != nil:
		s.say("Floor %d of %d: %s", v.Place.Depth, v.Place.Floors, v.Place.Name)
	case v.Row != nil:
		s.say("%s: level %d of %d, round %d", v.Row.Name, v.Row.Level, v.Row.Levels, v.Row.Round)
		noise = fmt.Sprintf("Threat %d (level %d, next at %d)", v.Attention, v.Row.Seen, v.Row.NextAt)
	default:
		s.say("Fight %d of %d", v.Fight, v.FightCount)
	}
	s.say("%s   Health %d/%d   %s   Weight %d (comfortable up to %d)", v.Adventurer.Name, v.Health, v.MaxHealth, noise, v.Weight, v.Load)
	if v.Strains > 0 || v.Exhaustion > 0 {
		s.say("Strain %d (%d make you exhausted)   Exhaustion %d", v.Strains, v.ExhaustedAt, v.Exhaustion)
	}
	if v.Ambush > 0 {
		s.say("Extra enemies waiting in the next fight: %d", v.Ambush)
	}
	for _, a := range v.Auras {
		s.say("You're %s. %s", aura(a), a.Text)
	}
	switch {
	case v.Ending != "":
		s.say("\n%s", v.Ending)
	case v.Between:
		s.explore()
	default:
		s.fight()
	}
}

func (s screen) explore() {
	v := s.v
	if v.Place != nil {
		s.floor(v.Place)
	}
	if v.Row != nil {
		s.cards(v.Row)
	}
	s.say("\nYou can:")
	if v.Place != nil {
		s.row("explore", "Until something happens")
	}
	for _, c := range v.Choices {
		s.row(write(headless.Record(nil, c.Command)), c.Name+". "+c.Note)
	}
	for _, g := range v.Found {
		instead := "nothing"
		if g.Instead != nil {
			instead = g.Instead.Name + " (" + cardNames(g.Instead.Cards) + ")"
		}
		s.row("wear "+g.ID, fmt.Sprintf("%s (%s), instead of %s", g.Name, cardNames(g.Cards), instead))
	}
	for _, o := range v.Offer {
		s.say("  Learn %s, for your %s: %s", o.Name, o.From, o.Text)
		for _, r := range o.Replaces {
			if r.Why == "" {
				s.row(fmt.Sprintf("learn %s %s", o.ID, r.ID), "In place of "+r.Name)
			}
		}
	}
	if len(v.Offer) > 0 {
		s.row("refuse", "Learn nothing")
	}
	s.say("\nBelt: %s\nPack: %s\nBaggage: %s", counted(v.Belt, func(c player.Card) sim.CardID { return c.ID }), counted(v.Pack, itemID), counted(v.Baggage, itemID))
}

func (s screen) floor(p *player.Place) {
	s.say("")
	drawMap(s, p)
	s.say("\nYou're at %d %d, on %s", p.At.X, p.At.Y, p.Tiles[p.Map[p.At.Y][p.At.X:p.At.X+1]])
	if k := p.Keeper; k != nil && k.Behind > 0 {
		s.say("The Keeper follows you in %d turns. Don't let him reach you", k.Behind)
	} else if k != nil {
		s.say("The Keeper at %d %d: %d steps away, or %d rounds of a fight. Don't let him reach you", k.At.X, k.At.Y, k.Steps, k.Rounds)
	}
	for _, pack := range p.Packs {
		var who []string
		for _, e := range pack.Who {
			who = append(who, fmt.Sprintf("%s at %d %d", e.Name, e.At.X, e.At.Y))
		}
		s.say("%s: %s", strings.Join(who, ", "), mood(pack))
	}
	for _, l := range p.Items {
		where := fmt.Sprintf("at %d %d", l.At.X, l.At.Y)
		if l.At == p.At {
			where = "here"
		}
		s.say("%s %s: %s", l.Name, where, l.Text)
	}
}

func mood(p player.Pack) string {
	text := map[sim.Mood]string{
		sim.Asleep:    "asleep. Attack for a free turn",
		sim.Wandering: fmt.Sprintf("hasn't seen you. Notices within %d", p.Notices),
		sim.Hunting:   "hunting you",
	}[p.Mood]
	if p.Mood == sim.Asleep && p.Notices > 0 {
		text = fmt.Sprintf("asleep. Wakes if you're within %d", p.Notices)
	}
	if p.Memory {
		text += ", when you last looked"
	}
	return text
}

// drawMap draws the part of the floor you know, with numbers for "to". You're @,
// items are !, the Keeper is K, and enemies are their first letter, which is small if
// you only remember them.
func drawMap(w io.Writer, p *player.Place) {
	m := make([][]byte, len(p.Map))
	left, right, top, bottom := len(p.Map[0]), 0, len(p.Map), 0
	for y, row := range p.Map {
		m[y] = []byte(row)
		for x := range row {
			if row[x] != sim.Unknown {
				left, right, top, bottom = min(left, x), max(right, x), min(top, y), max(bottom, y)
			}
		}
	}
	put := func(at sim.Point, tile byte) { m[at.Y][at.X] = tile }
	for _, l := range p.Items {
		put(l.At, '!')
	}
	for _, pack := range p.Packs {
		for _, e := range pack.Who {
			letter := e.Name[:1]
			if pack.Memory {
				letter = strings.ToLower(letter)
			}
			put(e.At, letter[0])
		}
	}
	if p.Keeper != nil && p.Keeper.Behind == 0 {
		put(p.Keeper.At, 'K')
	}
	put(p.At, '@')
	across := ""
	for x := left; x <= right; x++ {
		if x%5 == 0 {
			across = fmt.Sprintf("%-*s%d", x-left, across, x)
		}
	}
	fmt.Fprintf(w, "     %s\n", across)
	for y := top; y <= bottom; y++ {
		fmt.Fprintln(w, strings.TrimRight(fmt.Sprintf("%3d  %s", y, m[y][left:right+1]), " "))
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
	if v.Ranks > 0 {
		s.say("\nEnemies, in single file. The front %d ranks can hit you up close, and are the easiest to reach:", sim.FrontRanks)
	} else {
		s.say("\nEnemies:")
	}
	for _, e := range v.Enemies {
		s.say("  %s  %s %d/%d: %s%s", e.At, e.Name, e.Health, e.MaxHealth, e.Plan, auras(e.Auras))
	}
	if len(v.Waiting) > 0 {
		s.say("  Waiting behind them: %s", strings.Join(v.Waiting, ", "))
	}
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
	if len(v.Rummaged) > 0 {
		s.say("Take one of these, and it's in your hand next turn:")
		for _, i := range v.Rummaged {
			s.row("take "+string(i.ID), i.Name+": "+i.Text+uses(i.Uses)+". "+rummageNoise(v))
		}
		s.row("refuse", "Take nothing. No noise, and next time you'll find the next few")
		return
	}
	s.say("You can also:")
	if v.CanAbility {
		s.row("ability", v.Adventurer.AbilityName+": "+v.Adventurer.Ability)
	}
	if v.CanRummage {
		s.row("rummage", "Find items in your pack. If you take one: "+rummageNoise(v))
	}
	for i, b := range v.Baggage {
		if b.Drops && !slices.ContainsFunc(v.Baggage[:i], func(o player.Item) bool { return o.ID == b.ID }) {
			s.row("drop "+string(b.ID), fmt.Sprintf("Frees up %d weight", b.Weight))
		}
	}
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
	over := func(yes bool) string {
		if yes {
			return ", and you'd overexert"
		}
		return ""
	}
	switch {
	case c.Clears:
		s.row("clear "+string(c.ID)+" ...", about+" (and name the cards you give up)")
	case !c.Playable:
		s.row("("+string(c.ID)+")", about)
	case len(c.Targets) > 0:
		s.say("  %s", about)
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
	case len(c.Slots) > 0:
		s.say("  %s", about)
		for _, slot := range c.Slots {
			s.row(fmt.Sprintf("%s on %s", typed, slot), "")
		}
	case len(c.Ways) > 0:
		s.say("  %s", about)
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
	default:
		s.row(typed, about+over(c.Overexerts))
	}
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

func cardNames(cards []player.DeckCard) string {
	var names []string
	for _, c := range cards {
		names = append(names, fmt.Sprintf("%d %s", c.Count, c.Name))
	}
	return strings.Join(names, ", ")
}

func itemID(i player.Item) sim.CardID { return i.ID }

func rummageNoise(v player.View) string {
	if v.RummageNoise == 0 {
		return "silent"
	}
	return fmt.Sprintf("+%d attention", v.RummageNoise)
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
