package sim

import (
	"math/rand/v2"
	"slices"
)

// dealStacks gives each pile an independent stream. Editing a service pool
// cannot change its neighbours' orders or spend a future reward roll.
func (v *delver) dealStacks() {
	d := v.Delve
	var piles [3][]*DelveCard
	for i, pile := range d.plan().Stacks.Piles {
		stream := 3<<48 | uint64(d.Level)<<8 | uint64(i)
		luck := rand.New(rand.NewPCG(v.seed, stream))
		piles[i] = pile.deal(luck, d.Level, d.Seen)
	}
	v.dealExactStacks(piles)
}

// Each entry is a physical draw, even if two entries name the same room.
// The weight changes its odds, never the number of copies supplied.
func (p StackPile) eligible(level, tier int) []weightedID[DelveCardID] {
	var draws []weightedID[DelveCardID]
	for _, draw := range p.pool {
		if draw.level <= level && draw.tier <= tier {
			draws = append(draws, weightedID[DelveCardID]{draw.id, draw.weight})
		}
	}
	return draws
}

func (p StackPile) deal(luck *rand.Rand, level, tier int) []*DelveCard {
	draws := p.eligible(level, tier)
	var cards []*DelveCard
	for _, id := range pickOne(luck, p.orders) {
		if id == drawService {
			i := drawIndex(luck, draws)
			id = draws[i].id
			draws = slices.Delete(draws, i, i+1)
		}
		cards = append(cards, &DelveCard{ID: id, Level: 1})
	}
	return cards
}

// drawIndex selects a copy rather than a kind, so duplicate IDs can have
// different weights. The loader proves a draw is available in every slot.
func drawIndex(luck *rand.Rand, draws []weightedID[DelveCardID]) int {
	roll := luck.IntN(totalWeight(draws))
	for i, draw := range draws {
		roll -= draw.weight
		if roll < 0 {
			return i
		}
	}
	panic("missing stack draw")
}

// discloseStack runs exactly once for a visible or deliberately peeked copy.
// Only resolve identity and team here. Reaching, shopping and rewarding are
// separate commands, so a tool never takes something on the player's behalf.
func (v *delver) discloseStack(c *DelveCard) {
	k := c.kind(v.Catalog)
	switch {
	case k.Kind == Stopping:
		if choices := StopID(c.ID).kind(v.Catalog).OneOf; len(choices) > 0 {
			c.Was, c.ID = c.ID, DelveCardID(pickOne(v.luck(), choices))
		}
	case k.Hidden && k.elite():
		c.Was, c.ID = c.ID, v.stackElite()
	case k.Hidden:
		c.Was, c.ID = c.ID, v.stackMonster(c)
	}
	v.gather(c)
}

// gather settles who's in a fight, and how strong they are. More threat changes
// the cards you haven't seen yet, and never one that you have.
func (v *delver) gather(c *DelveCard) {
	d, k := v.Delve, c.kind(v.Catalog)
	if k.Kind == Stopping {
		c.Level = min(TopLevel, d.Level) // there's more there as you go down
	}
	if k.Kind != Monsters {
		return
	}
	if k.elite() {
		c.Level = max(c.Level, eliteLevel(d.Level))
	}
	c.Level = max(c.Level, leastLevel(d.Seen))
	if len(c.Band) == 0 {
		c.Band = slices.Clone(k.Teams[min(d.Seen/2, len(k.Teams)-1)])
	}
}

// Rotate at revelation, not victory, so concurrent offers show different
// leaders and a peeked elite still offers the promised class.
func (v *delver) stackElite() DelveCardID {
	d := v.Delve
	leaders := slices.DeleteFunc(slices.Clone(d.level().LedBy), func(id DelveCardID) bool {
		return !id.kind(v.Catalog).Appears(d.Seen)
	})
	fresh := slices.DeleteFunc(slices.Clone(leaders), func(id DelveCardID) bool {
		return slices.Contains(d.Led, id)
	})
	if len(fresh) == 0 {
		d.Led, fresh = nil, leaders
	}
	id := pickOne(v.luck(), fresh)
	d.Led = append(d.Led, id)
	return id
}

// A pile can specialize its encounters. Looking up the physical copy keeps
// that choice stable when the Hook swaps the first two positions.
func (d *Delve) stackMeets(c *DelveCard) []DelveCardID {
	p := d.plan()
	if d.early() {
		return p.Early.Meets
	}
	for i, pile := range d.Stacks.Piles {
		if overrides := p.Stacks.Piles[i].meets; len(overrides) > 0 && slices.Contains(pile, c) {
			return overrides
		}
	}
	return d.level().Meets
}

// Notice entries compete with one ordinary draw per remaining win. A
// generic entry draws from the usual pool. A Hound uses up its own ticket.
// Both leave the pile size and all previously shown cards unchanged.
func (v *delver) noticeMonster() DelveCardID {
	d := v.Delve
	if d.early() || len(d.Notices) == 0 {
		return ""
	}
	i := v.luck().IntN(len(d.Notices) + max(1, d.Stacks.Goal-d.Stacks.Wins))
	if i >= len(d.Notices) {
		return ""
	}
	k := d.Notices[i].kind(v.Catalog)
	if !k.Appears(d.Seen) {
		return ""
	}
	d.Notices = slices.Delete(d.Notices, i, i+1)
	if k.Hidden {
		return ""
	}
	return k.ID
}

func (v *delver) stackMonster(c *DelveCard) DelveCardID {
	if id := v.noticeMonster(); id != "" {
		return id
	}
	d := v.Delve
	possible := slices.DeleteFunc(slices.Clone(d.stackMeets(c)), func(id DelveCardID) bool {
		return !id.kind(v.Catalog).Appears(d.Seen)
	})
	return pickOne(v.luck(), possible)
}
