package main

import (
	"fmt"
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
	switch {
	case v.Left > 0:
		s.say("Offers you can still take: %d", v.Left)
	case v.Left == 0:
		s.say("You've chosen what to do here")
	}
	for _, o := range v.Offers {
		s.offer(o)
	}
}

func (s screen) offer(o player.Offer) {
	name := strings.ReplaceAll(strings.ToLower(o.Name), " ", "_")
	if o.Card != nil {
		name = string(o.Card.ID)
	}
	text := o.Text
	if o.Price > 0 {
		text = fmt.Sprintf("%d memories. %s", o.Price, text)
	}
	if o.Why != "" {
		text += fmt.Sprintf(" (you can't: %s)", o.Why)
	}
	s.row("take "+name, text)
	s.choices(o)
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
	name, card, _ := strings.Cut(strings.Join(words, "_"), "_on_")
	fragment := ""
	if at := strings.LastIndex(name, "_copy_"); at >= 0 { // an offer can be called that too
		name, fragment = name[:at], name[at+len("_copy_"):]
	}
	return headless.Line{Take: name, On: headless.CardRef(card), Copy: sim.FragmentID(fragment)}
}

func takeWords(l headless.Line) []any {
	words := []any{"take", l.Take}
	if l.On != "" {
		words = append(words, "on", l.On)
	}
	if l.Copy != "" {
		words = append(words, "copy", l.Copy)
	}
	return words
}
