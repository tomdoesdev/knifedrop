package player

import (
	"fmt"
	"knifedrop/sim"
	"slices"
	"strings"
)

// showLoadout keeps duplicate cards separate, including those still in the deck.
func (v *View) showLoadout(r *sim.Run) {
	gear := r.Loadout()
	for _, held := range gear {
		c := gearCard(held)
		v.Hands += c.Hands
		v.Equipped = append(v.Equipped, c)
	}
	for _, held := range r.Cards {
		if !held.Kind().Item() || slices.Contains(r.Worn, held.Num) {
			continue
		}
		c := gearCard(held)
		c.Swaps = swaps(r.Adventurer, gear, held, sim.Command{Kind: sim.Equip, Num: held.Num})
		v.Pack = append(v.Pack, c)
	}
}

// gearCard is the physical version of the grouped deck entry.
func gearCard(held sim.Card) Card {
	k := held.Kind()
	c := Card{ID: held.ID, Num: held.Num, Name: k.Name, Face: faceOf(k), Cost: k.Cost, Text: k.Description.String(), Item: true, Uses: held.UsesLeft(), Hands: k.Gear.Hands}
	c.previewGrant(k.Gear)
	return c
}

// previewGrant exposes the printed bonus card without drawing anything.
func (c *Card) previewGrant(g *sim.Equipment) {
	if g.Grants != "" {
		preview := viewDeck(sim.DeckEntry{Card: g.Grants, Count: 1, From: c.Name})
		c.Grant = &preview
	}
}

// equipment distinguishes equipping a drawn card from using its quick action.
func (c *Card) equipment(f *sim.Fight, held sim.Card, use sim.Command) {
	g := held.Kind().Gear
	c.Hands = g.Hands
	c.previewGrant(g)
	if use.Kind == sim.Activate {
		c.Quick, c.Cost, c.Overexerts, c.Targeted = g.Active.Play != nil, 0, false, g.Active.Targeted
		return
	}
	c.Swaps = swaps(f.Adventurer, f.Equipped, held, use)
}

// swaps names exact outgoing copies so both clients can confirm a replacement.
func swaps(who sim.AdventurerID, gear []sim.Card, held sim.Card, use sim.Command) []Choice {
	var choices []Choice
	for _, off := range who.Replacements(gear, held) {
		if len(off) == 0 {
			continue
		}
		use.Remove = off
		choices = append(choices, Choice{Name: "Remove " + outgoing(gear, off, use.Kind == sim.PlayCard), Command: use})
	}
	return choices
}

// outgoing labels duplicates with their permanent numbers so a player can keep the charged copy.
func outgoing(gear []sim.Card, off []int, fighting bool) string {
	var names []string
	for slot, c := range gear {
		if !slices.Contains(off, c.Num) {
			continue
		}
		name := fmt.Sprintf("%s #%d", c.Kind().Name, c.Num)
		if fighting {
			name += fmt.Sprintf(" (slot %d%s)", slot+1, chargesLeft(c))
		}
		names = append(names, name)
	}
	return strings.Join(names, " + ")
}

// chargesLeft is nothing for equipment that has no quick action.
func chargesLeft(c sim.Card) string {
	if c.Kind().Charges == 0 {
		return ""
	}
	return fmt.Sprintf(", %d/%d", c.UsesLeft(), c.Kind().Charges)
}
