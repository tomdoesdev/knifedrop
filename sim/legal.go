package sim

import "slices"

// Legal lists the commands you could give right now, for tests and bots.
// Clearing a card only offers giving up one or two others, which is enough to
// clear anything.
func (f *Fight) Legal() []Command {
	all := []Command{{Kind: EndTurn}, {Kind: Rummage}, {Kind: UseAbility}}
	aimed := func(id CardID, c Command) {
		switch card := id.Card(); {
		case card.Targeted:
			for _, e := range f.Enemies {
				c.Target = e.At
				all = append(all, c)
			}
		case card.AppliesTo != nil:
			for _, s := range f.ApplyTo(id) {
				c.On = s
				all = append(all, c)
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
	for i := range f.Satchel {
		all = append(all, Command{Kind: TakeItem, Index: i})
	}
	for _, pile := range f.carried() {
		for _, id := range *pile {
			all = append(all, Command{Kind: DropItem, Item: id})
		}
	}
	return slices.DeleteFunc(all, func(c Command) bool { return f.Check(c) != nil })
}
