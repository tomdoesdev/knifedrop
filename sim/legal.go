package sim

import (
	"slices"
)

// Legal lists the commands you could give right now, for tests and bots.
// Clearing a card only offers giving up one or two others, which is enough for
// every negative card so far.
func (f *Fight) Legal() []Command {
	all := []Command{{Kind: EndTurn}, {Kind: Rummage}, {Kind: TakeNothing}, {Kind: UseAbility}}
	aimed := func(item Card, c Command) {
		switch card := item.Kind(); {
		case card.Targeted:
			for _, e := range f.Enemies {
				c.Target = e.At
				all = append(all, c)
			}
		case card.AppliesTo != nil:
			for _, s := range f.ApplyTo(item) {
				c.On = s
				all = append(all, c)
			}
		case card.Choose.Ways() != nil:
			for _, c.Way = range card.Choose.Ways() {
				if c.Way != Find {
					all = append(all, c)
					continue
				}
				for _, found := range combinations(f.Draw, f.Finds(card.Choose)) {
					c.Find = found
					all = append(all, c)
				}
				c.Find = nil
			}
		default:
			all = append(all, c)
		}
	}
	for i, id := range f.Hand {
		aimed(id, Command{Kind: PlayCard, Index: i})
		for j := range f.Hand {
			all = append(all, Command{Kind: ClearCard, Index: i, Discard: []int{j}})
			for k := range j {
				all = append(all, Command{Kind: ClearCard, Index: i, Discard: []int{j, k}})
			}
		}
	}
	for i, id := range f.Belt {
		aimed(id, Command{Kind: UseBelt, Index: i})
	}
	for i := range f.OnShow {
		all = append(all, Command{Kind: TakeItem, Index: i})
	}
	for _, pile := range f.carried() {
		for _, card := range *pile {
			all = append(all, Command{Kind: DropItem, Item: card.ID})
		}
	}
	return slices.DeleteFunc(all, func(c Command) bool { return f.Check(c) != nil })
}

// combinations is every different way to choose n cards, whatever order they're in.
func combinations(pile []Card, n int) [][]CardID {
	var ids []CardID
	for _, card := range pile {
		ids = append(ids, card.ID)
	}
	slices.Sort(ids)
	var all [][]CardID
	var add func(chosen, left []CardID)
	add = func(chosen, left []CardID) {
		if len(chosen) == n {
			all = append(all, slices.Clone(chosen))
			return
		}
		for i, id := range left {
			if i == 0 || id != left[i-1] { // another of the same card is the same choice
				add(append(slices.Clone(chosen), id), left[i+1:])
			}
		}
	}
	add(nil, ids)
	return all
}
