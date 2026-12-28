package headless

import (
	"fmt"
	"slices"

	"knifedrop/sim"
)

// targeted uses the action's aim only for already equipped gear.
func targeted(f *sim.Fight, card sim.Card, kind sim.CommandKind) bool {
	if kind == sim.Activate {
		return card.Kind(f.Catalog).Gear.Active.Targeted
	}
	return f.Kind(card).Targeted
}

// loadout finds the piece you mean. You can merge one whether or not you're wearing it.
func (l Line) loadout(r *sim.Run) (sim.Command, error) {
	if l.Merge != "" {
		num, err := l.Merge.yours(r)
		return sim.Command{Kind: sim.Merge, Num: num}, err
	}
	gear := r.Loadout()
	if l.Unequip != "" {
		i, err := l.Unequip.in(r.Catalog, "loadout", gear)
		if err != nil {
			return sim.Command{}, err
		}
		return sim.Command{Kind: sim.Unequip, Num: gear[i].Num}, nil
	}
	available := slices.DeleteFunc(slices.Clone(r.Cards), func(c sim.Card) bool { return slices.Contains(r.Worn, c.Num) })
	i, err := l.Equip.in(r.Catalog, "deck", available)
	if err != nil {
		return sim.Command{}, err
	}
	return sim.Command{Kind: sim.Equip, Num: available[i].Num}, nil
}

// recordGear names the exact copy, so it replays the same.
func recordGear(r *sim.Run, c sim.Command) Line {
	i := slices.IndexFunc(r.Cards, func(card sim.Card) bool { return card.Num == c.Num })
	ref := numbered(r.Cards[i].ID, c.Num)
	switch c.Kind {
	case sim.Merge:
		return Line{Merge: ref}
	case sim.Unequip:
		return Line{Unequip: ref}
	}
	return Line{Equip: ref}
}

// oneOfEach refuses 2 copies of a piece, for a fight where you choose exactly what you hold. A deck puts
// the others in your inventory instead.
func oneOfEach(cat *sim.Catalog, cards []sim.CardID) error {
	seen := map[sim.CardID]bool{}
	for _, id := range cards {
		if id.Kind(cat).Item() && seen[id] {
			return fmt.Errorf("you can only have 1 %s in a fight", id)
		}
		seen[id] = true
	}
	return nil
}

// canMerge is every piece that you have enough spares for.
func canMerge(r *sim.Run) []sim.CardID {
	all := []sim.CardID{}
	for _, c := range r.Cards {
		if r.Check(sim.Command{Kind: sim.Merge, Num: c.Num}) == nil {
			all = append(all, c.ID)
		}
	}
	return all
}

// copiesFound is which of the things you're choosing from you have already.
func copiesFound(r *sim.Run) []sim.CardID {
	all := []sim.CardID{}
	if len(r.Delve.Found) > 0 {
		all = append(all, r.Delve.Found[0].Cards...)
	}
	if r.Delve.Visit != nil {
		for _, w := range r.Delve.Visit.Wares {
			all = append(all, w.Card)
		}
	}
	return slices.DeleteFunc(all, func(id sim.CardID) bool { return id == "" || !id.Kind(r.Catalog).Item() || !owns(r, id) })
}

func owns(r *sim.Run, id sim.CardID) bool {
	return slices.ContainsFunc(r.Cards, func(c sim.Card) bool { return c.ID == id })
}
