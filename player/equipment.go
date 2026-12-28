package player

import (
	"fmt"
	"slices"

	"knifedrop/sim"
)

// Copies is how close a piece of equipment is to its next star.
type Copies struct {
	Own    bool `json:"own"` // it's in your deck
	Spares int  `json:"spares"`
	Needs  int  `json:"needs"`  // how many spares its next star takes, or 0 if it has them all
	Can    bool `json:"can"`    // merge it now
	Alters bool `json:"alters"` // its next star changes what it does
}

func copiesOf(r *sim.Run, id sim.CardID) *Copies {
	i := slices.IndexFunc(r.Cards, func(c sim.Card) bool { return c.ID == id })
	if i < 0 {
		return &Copies{}
	}
	held := r.Cards[i]
	return &Copies{Own: true, Spares: r.SparesOf(id), Needs: r.Delve.Plan().Loot.ToMerge(held),
		Can: r.Check(sim.Command{Kind: sim.Merge, Num: held.Num}) == nil, Alters: held.Kind(r.Catalog).Changes(held.Stars() + 1)}
}

// Describe is what you have already, and what more it would take.
func (c *Copies) Describe() string {
	switch {
	case c == nil:
		return ""
	case !c.Own:
		return "You don't have this yet"
	case c.Needs == 0:
		return "This has the most stars it can have"
	case !c.Alters:
		return fmt.Sprintf("Spare copies: %d. The next star needs %d, but doesn't change what this does yet", c.Spares, c.Needs)
	}
	return fmt.Sprintf("Spare copies: %d. The next star needs %d", c.Spares, c.Needs)
}

// showLoadout is each piece you have. You only ever have 1 of each, and the rest are spares.
func (v *View) showLoadout(r *sim.Run) {
	for _, held := range r.Loadout() {
		v.Equipped = append(v.Equipped, ownGear(r, held))
	}
	for _, held := range r.Cards {
		if !held.Kind(r.Catalog).Item() || slices.Contains(r.Worn, held.Num) {
			continue
		}
		c := ownGear(r, held)
		c.Playable = r.Check(sim.Command{Kind: sim.Equip, Num: held.Num}) == nil
		v.Pack = append(v.Pack, c)
	}
	v.CanMerge = slices.ContainsFunc(slices.Concat(v.Equipped, v.Pack), func(c Card) bool { return c.Copies.Can })
}

// ownGear displays a single piece with its current stars and available spares.
func ownGear(r *sim.Run, held sim.Card) Card {
	d := display{r.Catalog}
	k := held.Kind(r.Catalog)
	c := Card{ID: held.ID, Num: held.Num, Name: k.Name, Face: d.grownFace(k, held.Growth), Cost: k.Cost,
		Text: k.Description.String(), Item: true, Uses: held.UsesLeft(r.Catalog), Copies: copiesOf(r, held.ID)}
	c.previewGrant(d, k.Gear)
	return c
}

// swapping is the spares you could give for something on sale. They can't be of the same piece.
func (o *Offer) swapping(r *sim.Run, n int) {
	if o.Swap = n; n == 0 {
		return
	}
	var all []sim.CardID
	for _, held := range r.Cards {
		count := r.SparesOf(held.ID)
		if count == 0 || held.ID == o.Card.ID {
			continue
		}
		spare := display{r.Catalog}.viewDeck(sim.DeckEntry{Card: held.ID, From: "spare", Count: count})
		o.Spares = append(o.Spares, spare)
		all = append(all, slices.Repeat([]sim.CardID{held.ID}, count)...)
	}
	o.CanSwap = len(all) >= n && r.Check(sim.Command{Kind: sim.TakeOffer, Index: o.Index, Give: all[:n]}) == nil
}

// previewGrant exposes the printed bonus card without drawing anything.
func (c *Card) previewGrant(d display, g *sim.Equipment) {
	if g.Grants != "" {
		preview := d.viewDeck(sim.DeckEntry{Card: g.Grants, Count: 1, From: c.Name})
		c.Grant = &preview
	}
}

// equipment distinguishes equipping a drawn card from using it.
func (c *Card) equipment(d display, g *sim.Equipment, use sim.Command) {
	c.previewGrant(d, g)
	if use.Kind == sim.Activate {
		c.Quick, c.Cost, c.Overexerts, c.Targeted = g.Active.Play != nil, 0, false, g.Active.Targeted
	}
}
