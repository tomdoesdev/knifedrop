package main

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"knifedrop/headless"
	"knifedrop/player"
	"knifedrop/sim"
)

// visit is what the stop you've reached has for you.
func (s screen) visit(v *player.Visit, memories int) {
	if v == nil {
		return
	}
	s.say("\n%s. %s. You have %d memories.", v.Name, v.Text, memories)
	if v.Merchant && v.Threat > 0 {
		s.say("Only your first purchase or trade here adds %d threat. %s", v.Threat, v.Warning)
	}
	switch {
	case v.Left > 0:
		s.say("Offers you can still take: %d", v.Left)
	case v.Left == 0:
		s.say("You've chosen what to do here")
	}
	for _, o := range v.Offers {
		s.offer(o, !v.Merchant || v.Threat != o.Threat)
	}
}

func (s screen) offer(o player.Offer, showCost bool) {
	name := strings.ReplaceAll(strings.ToLower(o.Name), " ", "_")
	if o.Card != nil {
		name = string(o.Card.ID)
	}
	if o.Sold {
		s.row("(sold)", o.Name)
		return
	}
	text := o.Text + having(o.Card)
	if o.Price > 0 {
		text = fmt.Sprintf("%d memories. %s", o.Price, text)
	}
	if showCost && o.Threat > 0 {
		text += stackCost(text, o.Threat, false, o.Warning)
	}
	if o.Why != "" {
		text += fmt.Sprintf(" (you can't: %s)", o.Why)
	}
	s.row("take "+name, text)
	s.choices(o)
	s.swaps(o)
}

// swaps is which spares you could give for it instead.
func (s screen) swaps(o player.Offer) {
	if !o.CanSwap {
		return
	}
	var spares []string
	for _, c := range o.Spares {
		spares = append(spares, fmt.Sprintf("%s (you have %d)", c.ID, c.Count))
	}
	s.say("      or give %d spares: %s", o.Swap, strings.Join(spares, ", "))
}

// choices is what an offer could be for.
func (s screen) choices(o player.Offer) {
	for _, c := range o.Cards {
		if c.After != nil && c.Can {
			s.say("      on %s#%d, for %d memories: %s", c.Now.ID, c.Num, c.Price, c.After.Text)
		}
	}
	s.forDice(o)
	for _, f := range o.Fragments {
		s.say("      copy %s: %s", f.ID, f.Text)
	}
}

// readTake reads the name of an offer, and then what it's for.
func readTake(words []string) headless.Line {
	var give []sim.CardID
	if at := slices.Index(words, "give"); at > 0 {
		words, give = words[:at], cards[sim.CardID](words[at+1:])
	}
	name, card, _ := strings.Cut(strings.Join(words, "_"), "_on_")
	fragment := ""
	if at := strings.LastIndex(name, "_copy_"); at >= 0 { // an offer can be called that too
		name, fragment = name[:at], name[at+len("_copy_"):]
	}
	l := headless.Line{Take: name, Copy: sim.FragmentID(fragment), Give: give}
	if !readDie(strings.Split(card, "_"), &l.OwnDie, &l.Side) {
		l.On = headless.CardRef(card)
	}
	return l
}

// readDie reads "die 2", or "die 2 side 5".
func readDie(words []string, die, side *int) bool {
	if len(words) != 2 && (len(words) != 4 || words[2] != "side") || words[0] != "die" {
		return false
	}
	n, err := strconv.Atoi(words[1])
	if err != nil {
		return false
	}
	if len(words) == 4 {
		if *side, err = strconv.Atoi(words[3]); err != nil {
			return false
		}
	}
	*die = n
	return true
}

func dieWords(die, side int) []any {
	words := []any{"die", die}
	if side > 0 {
		words = append(words, "side", side)
	}
	return words
}

// forDice is only worth listing if you can take it.
func (s screen) forDice(o player.Offer) {
	if !o.Can {
		return
	}
	for _, d := range o.Dice {
		s.forDie(d)
	}
}

// forDie is what an offer could do to one of your dice.
func (s screen) forDie(d player.ForDie) {
	name := fmt.Sprintf("on die %d", d.Own)
	if !d.Can {
		s.say("      %s, your %s: you can't, because %s", name, aboutDie(d.Now), d.Why)
		return
	}
	var sides []string
	for _, w := range d.Ways {
		if w.Can && w.Side > 0 {
			sides = append(sides, strconv.Itoa(w.Side))
		}
	}
	if len(sides) > 0 {
		name += " side " + strings.Join(sides, "|")
	}
	s.say("      %s, your %s", name, aboutDie(d.Now))
}

// ownDice is every die you have for the run, and what's on it.
func (s screen) ownDice() {
	for i, n := range s.v.OwnDice {
		if i == 0 {
			s.say("\nYour dice, for the whole run")
		}
		s.say("  %d. %s. Room for %d more", i+1, aboutDie(n), n.Room)
	}
	for _, m := range sim.EveryMark(s.v.OwnDice...) {
		if m.Text != "" {
			s.say("  %s: %s", m.Name, m.Text)
		}
	}
}

// aboutDie is its kind, its numbers, and what's on it.
func aboutDie(n sim.DieNet) string {
	var numbers []string
	for i, side := range n.Sides {
		text := strconv.Itoa(side.Shows)
		if len(side.Marks) > 0 {
			text += fmt.Sprintf(" %s (side %d)", marksOn(side.Marks), i+1)
		}
		numbers = append(numbers, text)
	}
	text := n.Name + " with " + strings.Join(numbers, ", ")
	if len(n.Marks) > 0 {
		text += ". On all of it: " + marksOn(n.Marks)
	}
	return text
}

func marksOn(marks []sim.DieMark) string {
	var names []string
	for _, m := range marks {
		names = append(names, m.Name)
	}
	return strings.Join(names, " and ")
}

func takeWords(l headless.Line) []any {
	words := []any{"take", l.Take}
	if l.On != "" {
		words = append(words, "on", l.On)
	}
	if l.OwnDie != 0 {
		words = append(append(words, "on"), dieWords(l.OwnDie, l.Side)...)
	}
	if l.Copy != "" {
		words = append(words, "copy", l.Copy)
	}
	if l.Give != nil {
		words = append(words, "give")
	}
	for _, id := range l.Give {
		words = append(words, id)
	}
	return words
}

// having is how many copies you have of some equipment you could take, or nothing for anything else.
func having(c *player.DeckCard) string {
	if c == nil || c.Copies == nil {
		return ""
	}
	return " (" + c.Copies.Describe() + ")"
}
