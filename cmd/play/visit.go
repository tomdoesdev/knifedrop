package main

import (
	"fmt"
	"slices"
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
	return headless.Line{Take: name, On: headless.CardRef(card), Copy: sim.FragmentID(fragment), Give: give}
}

func takeWords(l headless.Line) []any {
	words := []any{"take", l.Take}
	if l.On != "" {
		words = append(words, "on", l.On)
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
