package sim

import "slices"

// Legal lists the commands you could give right now, for tests and bots.
// Clearing a card only offers giving up one or two others, which is enough for
// every negative card so far.
func (f *Fight) Legal() []Command {
	all := append([]Command{{Kind: EndTurn}}, f.waysToUse(f.Adventurer.kind(f.Catalog).Active, Command{Kind: UseAbility})...)
	for i, card := range f.Hand {
		all = append(all, f.waysToUse(f.kind(card), Command{Kind: PlayCard, Index: i})...)
		all = append(all, f.waysToClear(i)...)
	}
	for i, card := range f.Equipped {
		all = append(all, f.waysToUse(f.kind(card).Gear.Active, Command{Kind: Activate, Index: i})...)
	}
	all = append(all, f.waysToShift()...)
	return slices.DeleteFunc(all, func(c Command) bool { return f.Check(c) != nil })
}

// Cards, equipment activations and abilities share targeting. Generate
// candidates in display order and let Check apply all the usual restrictions.
func (f *Fight) waysToUse(card CardKind, c Command) []Command {
	if card.Targeted {
		var all []Command
		for at := range Rank(Ranks) {
			c.Target = at
			all = append(all, c)
		}
		if card.Strikes() {
			c.Target, c.Way = 0, Absorb
			all = append(all, c)
		}
		return all
	}
	return f.waysToChoose(card.Choose, c)
}

// Finding cards expands a single choice into each distinct set of draws.
func (f *Fight) waysToChoose(choices Choices, c Command) []Command {
	var all []Command
	ways := choices.Ways()
	if ways == nil {
		return []Command{c}
	}
	for _, w := range ways {
		c.Way = w
		if w != Find {
			all = append(all, c)
			continue
		}
		for _, found := range combinations(f.Draw, f.Finds(choices)) {
			choice := c
			choice.Find = found
			all = append(all, choice)
		}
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
