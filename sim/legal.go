package sim

import (
	"slices"
)

// Legal lists the commands you could give right now, for tests and bots.
// Clearing a card only offers giving up one or two others, which is enough for
// every negative card so far.
func (f *Fight) Legal() []Command {
	if f.Drop > 0 {
		return f.waysToDrop()
	}
	all := []Command{{Kind: EndTurn}, {Kind: UseAbility}}
	for i, card := range f.Hand {
		all = append(all, f.waysToUse(card, Command{Kind: PlayCard, Index: i})...)
		all = append(all, f.waysToClear(i)...)
	}
	for i, card := range f.Equipped {
		all = append(all, f.waysToUse(card, Command{Kind: Activate, Index: i})...)
	}
	all = append(all, f.waysToShift()...)
	return slices.DeleteFunc(all, func(c Command) bool { return f.Check(c) != nil })
}

// waysToUse is a command to use something, once for everything it could be aimed
// at, or chosen to do.
func (f *Fight) waysToUse(held Card, c Command) []Command {
	var all []Command
	switch card := f.Kind(held); {
	case c.Kind == Activate:
		if card.Gear.Active.Targeted {
			return f.waysToAim(card, c)
		}
		return []Command{c}
	case card.Item():
		for _, off := range f.Adventurer.Replacements(f.Equipped, held) {
			c.Remove = off
			all = append(all, c)
		}
	case card.Targeted:
		return f.waysToAim(card, c)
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

// waysToAim is every rank it could be aimed at, or taking it in yourself.
func (f *Fight) waysToAim(card CardKind, c Command) []Command {
	var all []Command
	for at := range Rank(Ranks) {
		c.Target = at
		all = append(all, c)
	}
	if c.Target, c.Way = 0, Absorb; card.Strikes() {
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

// waysToDrop is every different way to discard as many cards as you have to.
func (f *Fight) waysToDrop() []Command {
	var spare []int
	for i, card := range f.Hand {
		if card.Spare() {
			spare = append(spare, i)
		}
	}
	var all []Command
	for _, cards := range picks(spare, f.Drop) {
		all = append(all, Command{Kind: DropCards, Discard: cards})
	}
	return all
}

// picks is every way to pick n of some numbers.
func picks(from []int, n int) [][]int {
	if n == 0 {
		return [][]int{nil}
	}
	var all [][]int
	for i, first := range from {
		for _, rest := range picks(from[i+1:], n-1) {
			all = append(all, append([]int{first}, rest...))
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
