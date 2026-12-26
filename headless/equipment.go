package headless

import (
	"knifedrop/sim"
	"slices"
)

// targeted uses the action's aim only for already equipped gear.
func targeted(f *sim.Fight, card sim.Card, kind sim.CommandKind) bool {
	if kind == sim.Activate {
		return card.Kind().Gear.Active.Targeted
	}
	return f.Kind(card).Targeted
}

// loadout chooses an unworn copy by default so duplicate rewards are usable.
func (l Line) loadout(r *sim.Run) (sim.Command, error) {
	gear := r.Loadout()
	if l.Unequip != "" {
		i, err := l.Unequip.in("loadout", gear)
		if err != nil {
			return sim.Command{}, err
		}
		return sim.Command{Kind: sim.Unequip, Num: gear[i].Num}, nil
	}
	available := slices.DeleteFunc(slices.Clone(r.Cards), func(c sim.Card) bool { return slices.Contains(r.Worn, c.Num) })
	i, err := l.Equip.in("deck", available)
	if err != nil {
		return sim.Command{}, err
	}
	return l.removing(sim.Command{Kind: sim.Equip, Num: available[i].Num}, gear)
}

// removing consumes each reference once, even if two pieces share a name.
func (l Line) removing(c sim.Command, gear []sim.Card) (sim.Command, error) {
	gear = slices.Clone(gear)
	for _, ref := range l.Remove {
		i, err := ref.in("equipment", gear)
		if err != nil {
			return c, err
		}
		c.Remove = append(c.Remove, gear[i].Num)
		gear = slices.Delete(gear, i, i+1)
	}
	return c, nil
}

// removed records physical copies so later charges and swaps replay exactly.
func removed(gear []sim.Card, nums []int) []CardRef {
	var refs []CardRef
	for _, n := range nums {
		i := slices.IndexFunc(gear, func(c sim.Card) bool { return c.Num == n })
		refs = append(refs, numbered(gear[i].ID, n))
	}
	return refs
}

func recordGear(r *sim.Run, c sim.Command) Line {
	ref := removed(r.Cards, []int{c.Num})[0]
	if c.Kind == sim.Unequip {
		return Line{Unequip: ref}
	}
	return Line{Equip: ref, Remove: removed(r.Loadout(), c.Remove)}
}
