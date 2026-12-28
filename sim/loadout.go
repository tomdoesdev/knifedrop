package sim

import (
	"errors"
	"math"
	"slices"
)

// Slots are only for before a fight. Whatever's in one is on you from the start, and any other
// equipment is a card in your deck, which you can play during a fight without needing a slot.

var (
	ErrNoItem    = errors.New("you don't have that equipment here")
	ErrNoSlot    = errors.New("you don't have a free equipment slot")
	ErrMostSlots = errors.New("you can't have any more equipment slots")
)

const (
	nobodysSlots = 3             // for custom fights without an adventurer
	mostSlots    = math.MaxInt32 // there's no limit yet. Lower this to set one
)

// startingSlots is how many slots someone begins a run with. It can be none.
func (id AdventurerID) startingSlots() int {
	if id == "" {
		return nobodysSlots
	}
	return id.Kind().Slots
}

// CheckEquipment makes sure all of these are equipment. Scenarios and saves share it.
func CheckEquipment(gear []CardID) error {
	if slices.ContainsFunc(gear, func(id CardID) bool { return !id.Known() || !id.Kind().Item() }) {
		return ErrNoItem
	}
	return nil
}

// Loadout resolves permanent card numbers in slot order. Combat gets its own
// values, so spending charges cannot change the next fight.
func (p *Person) Loadout() []Card {
	var gear []Card
	for _, num := range p.Worn {
		if c, ok := find(p.Cards, func(c Card) bool { return c.Num == num }); ok {
			gear = append(gear, c)
		}
	}
	return gear
}

func gearNumbers(gear []Card) []int {
	var ids []int
	for _, c := range gear {
		ids = append(ids, c.Num)
	}
	return ids
}

// gearCommands provides the same choices to clients and the legal move list.
func (p *Person) gearCommands() []Command {
	var all []Command
	for _, c := range p.Cards {
		if c.Kind().Item() {
			all = append(all, Command{Kind: Merge, Num: c.Num})
		}
		switch {
		case !c.Kind().Item():
		case slices.Contains(p.Worn, c.Num):
			all = append(all, Command{Kind: Unequip, Num: c.Num})
		default:
			all = append(all, Command{Kind: Equip, Num: c.Num})
		}
	}
	return all
}

// canDress is whether you have time to see to your equipment. That's as you plan a stair, or on the map.
func (d *Delve) canDress() bool { return d.Phase == Placing || d.Phase == Routing }

func (r *Run) checkLoadout(c Command) error {
	if r.Delve == nil || !r.Delve.canDress() {
		return ErrNotNow
	}
	item, ok := find(r.Cards, func(t Card) bool { return t.Num == c.Num })
	worn := slices.Contains(r.Worn, c.Num)
	switch {
	case !ok || !item.Kind().Item():
		return ErrNoItem
	case c.Kind == Merge:
		return r.canMerge(item)
	case worn != (c.Kind == Unequip):
		return ErrNoItem
	case c.Kind == Equip && len(r.Worn) >= r.Slots:
		return ErrNoSlot
	}
	return nil
}

// dress changes only the saved selection. Ownership never moves out of Cards.
func (p *Person) dress(c Command) {
	if c.Kind == Unequip {
		p.Worn = slices.DeleteFunc(p.Worn, func(n int) bool { return n == c.Num })
		return
	}
	p.Worn = append(p.Worn, c.Num)
}

// wear puts equipment on for the rest of this fight. It never takes anything else off.
func (f *Fight) wear(card Card) {
	f.Equipped = append(f.Equipped, card.afterHolding())
	f.as(card.worn(), func() {
		for _, a := range card.Kind().Gear.auras {
			f.giveAura(You, a.Aura, a.Stacks, Term{})
		}
	})
}

// worn is a piece of equipment giving you something for as long as you wear it. Two pieces that give
// you the same thing are two sources, so each has its own go at anything that happens once a turn.
func (c Card) worn() source { return source{name: string(c.ID), worn: c.Num} }
