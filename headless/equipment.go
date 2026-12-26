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
	return sim.Command{Kind: sim.Equip, Num: available[i].Num}, nil
}

// recordGear names the exact copy, so it replays the same.
func recordGear(r *sim.Run, c sim.Command) Line {
	i := slices.IndexFunc(r.Cards, func(card sim.Card) bool { return card.Num == c.Num })
	ref := numbered(r.Cards[i].ID, c.Num)
	if c.Kind == sim.Unequip {
		return Line{Unequip: ref}
	}
	return Line{Equip: ref}
}
