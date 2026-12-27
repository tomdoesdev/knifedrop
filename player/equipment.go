package player

import (
	"knifedrop/sim"
	"slices"
)

// showLoadout keeps duplicate cards separate, including those still in the deck.
func (v *View) showLoadout(r *sim.Run) {
	for _, held := range r.Loadout() {
		v.Equipped = append(v.Equipped, gearCard(held))
	}
	for _, held := range r.Cards {
		if !held.Kind().Item() || slices.Contains(r.Worn, held.Num) {
			continue
		}
		c := gearCard(held)
		c.Playable = r.Check(sim.Command{Kind: sim.Equip, Num: held.Num}) == nil
		v.Pack = append(v.Pack, c)
	}
}

// gearCard is the physical version of the grouped deck entry.
func gearCard(held sim.Card) Card {
	k := held.Kind()
	c := Card{ID: held.ID, Num: held.Num, Name: k.Name, Face: grownFace(k, held.Growth), Cost: k.Cost, Text: k.Description.String(), Item: true, Uses: held.UsesLeft()}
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
func (c *Card) equipment(held sim.Card, use sim.Command) {
	g := held.Kind().Gear
	c.previewGrant(g)
	if use.Kind == sim.Activate {
		c.Quick, c.Cost, c.Overexerts, c.Targeted = g.Active.Play != nil, 0, false, g.Active.Targeted
	}
}
