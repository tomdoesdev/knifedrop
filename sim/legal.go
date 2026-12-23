package sim

import (
	"slices"
)

// Legal lists the commands you could give right now, for tests and bots.
// Clearing a card only offers giving up one or two others, which is enough for
// every negative card so far.
func (f *Fight) Legal() []Command {
	all := []Command{{Kind: EndTurn}, {Kind: Rummage}, {Kind: TakeNothing}, {Kind: UseAbility}}
	for i, card := range f.Hand {
		all = append(all, f.waysToUse(card, Command{Kind: PlayCard, Index: i})...)
		all = append(all, f.waysToClear(i)...)
	}
	for i, card := range f.Belt {
		all = append(all, f.waysToUse(card, Command{Kind: UseBelt, Index: i})...)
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

// waysToUse is a command to use something, once for everything it could be aimed
// at, applied to, or chosen to do.
func (f *Fight) waysToUse(held Card, c Command) []Command {
	var all []Command
	switch card := held.Kind(); {
	case card.Targeted:
		for _, e := range f.Enemies {
			c.Target = e.At
			all = append(all, c)
		}
	case card.AppliesTo != nil:
		for _, s := range f.ApplyTo(held) {
			c.On = s
			all = append(all, c)
		}
	case card.Choose.Ways() != nil:
		for _, w := range card.Choose.Ways() {
			c.Way = w
			all = append(all, f.waysToChoose(card.Choose, c)...)
		}
	default:
		all = append(all, c)
	}
	return all
}

// waysToChoose is only ever one, unless you also choose which cards to find.
func (f *Fight) waysToChoose(choices Choices, c Command) []Command {
	if c.Way != Find {
		return []Command{c}
	}
	var all []Command
	for _, found := range combinations(f.Draw, f.Finds(choices)) {
		c.Find = found
		all = append(all, c)
	}
	return all
}

// waysToClear is giving up each card in your hand, and each two.
func (f *Fight) waysToClear(i int) []Command {
	var all []Command
	for j := range f.Hand {
		all = append(all, Command{Kind: ClearCard, Index: i, Discard: []int{j}})
		for k := range j {
			all = append(all, Command{Kind: ClearCard, Index: i, Discard: []int{j, k}})
		}
	}
	return all
}

// combinations is every different way to choose n cards, whatever order they're in.
func combinations(pile []Card, n int) [][]CardID {
	ids := idsOf(pile)
	slices.Sort(ids)
	return chooseMore(nil, ids, n)
}

// chooseMore is every way to go from what's chosen so far to n cards.
func chooseMore(chosen, left []CardID, n int) [][]CardID {
	if len(chosen) == n {
		return [][]CardID{chosen}
	}
	var all [][]CardID
	for i, id := range left {
		if i == 0 || id != left[i-1] { // another of the same card is the same choice
			all = append(all, chooseMore(append(slices.Clone(chosen), id), left[i+1:], n)...)
		}
	}
	return all
}
