package sim

import (
	"cmp"
	"errors"
	"slices"
)

var (
	ErrNoItem  = errors.New("you don't have that equipment here")
	ErrReplace = errors.New("choose what to remove to fit your slots and two hands")
)

// Slots includes the default for custom fights without an adventurer.
func (id AdventurerID) Slots() int { return cmp.Or(id.Kind().Slots, 3) }

// checkGear is shared by scenarios, saves and both ways of equipping cards.
func (id AdventurerID) checkGear(gear []Card) error {
	hands := 0
	for _, c := range gear {
		if !c.ID.Known() || !c.Kind().Item() {
			return ErrNoItem
		}
		hands += c.Kind().Gear.Hands
	}
	if hands > 2 || len(gear) > id.Slots() {
		return ErrReplace
	}
	return nil
}

// CheckEquipment validates explicit scenario gear before making physical copies.
func (id AdventurerID) CheckEquipment(ids []CardID) error {
	var gear []Card
	for _, k := range ids {
		gear = append(gear, Card{ID: k})
	}
	return id.checkGear(gear)
}

// Loadout resolves permanent card numbers in slot order. Combat gets its own
// values, so spending charges and replacing gear cannot change the next fight.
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

// changeGear preserves the other slots and returns displaced copies separately.
func changeGear(gear []Card, add Card, off []int) (kept, removed []Card) {
	for _, c := range gear {
		if slices.Contains(off, c.Num) {
			removed = append(removed, c)
		} else {
			kept = append(kept, c)
		}
	}
	if add.ID != "" {
		kept = append(kept, add)
	}
	return kept, removed
}

// Replacements lists only the smallest legal removals. Even a two-handed
// weapon never requires taking off more than two pieces.
func (id AdventurerID) Replacements(gear []Card, add Card) [][]int {
	var all [][]int
	for n := 0; n <= 2 && len(all) == 0; n++ {
		for _, off := range picks(gearNumbers(gear), n) {
			next, _ := changeGear(gear, add, off)
			if id.checkGear(next) == nil {
				all = append(all, off)
			}
		}
	}
	return all
}

// checkSwap requires an explicit choice, even when only one replacement fits.
func (id AdventurerID) checkSwap(gear []Card, add Card, off []int) error {
	for _, option := range id.Replacements(gear, add) {
		if len(option) == len(off) && !slices.ContainsFunc(option, func(n int) bool { return !slices.Contains(off, n) }) {
			return nil
		}
	}
	return ErrReplace
}

// gearCommands provides the same choices to clients and the legal move list.
func (p *Person) gearCommands() []Command {
	var all []Command
	gear := p.Loadout()
	for _, c := range p.Cards {
		if !c.Kind().Item() {
			continue
		}
		if slices.Contains(p.Worn, c.Num) {
			all = append(all, Command{Kind: Unequip, Num: c.Num})
			continue
		}
		for _, off := range p.Adventurer.Replacements(gear, c) {
			all = append(all, Command{Kind: Equip, Num: c.Num, Remove: off})
		}
	}
	return all
}

func (r *Run) checkLoadout(c Command) error {
	if r.Delve == nil || r.Delve.Phase != Placing {
		return ErrNotNow
	}
	worn := slices.Contains(r.Worn, c.Num)
	if c.Kind == Unequip && worn && len(c.Remove) == 0 {
		return nil
	}
	item, ok := find(r.Cards, func(t Card) bool { return t.Num == c.Num })
	if !ok || !item.Kind().Item() || worn || c.Kind != Equip {
		return ErrNoItem
	}
	return r.Adventurer.checkSwap(r.Loadout(), item, c.Remove)
}

// dress changes only the saved selection. Ownership never moves out of Cards.
func (p *Person) dress(c Command) {
	if c.Kind == Unequip {
		p.Worn = slices.DeleteFunc(p.Worn, func(n int) bool { return n == c.Num })
		return
	}
	p.Worn = slices.DeleteFunc(p.Worn, func(n int) bool { return slices.Contains(c.Remove, n) })
	p.Worn = append(p.Worn, c.Num)
}

// wear retires displaced copies for this fight, including their spent charges.
func (f *Fight) wear(card Card, off []int) {
	kept, removed := changeGear(f.Equipped, card.afterHolding(), off)
	f.Equipped = kept
	f.Graveyard = append(f.Graveyard, removed...)
	f.endAuras(takenOff, true, func(g grant) bool { return g.from.worn != 0 && slices.Contains(off, g.from.worn) })
	f.as(card.worn(), func() {
		for _, a := range card.Kind().Gear.auras {
			f.giveAura(You, a.Aura, a.Stacks, Term{})
		}
	})
}

// worn is a piece of equipment giving you something for as long as you wear it. Two copies are
// two sources, so taking one off leaves what the other gives you.
func (c Card) worn() source { return source{name: string(c.ID), worn: c.Num} }
