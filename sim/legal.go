package sim

import "slices"

// Legal lists the commands you could give right now, for tests and bots.
func (f *Fight) Legal() []Command {
	all := append([]Command{{Kind: EndTurn}}, f.waysToUse(f.Adventurer.kind(f.Catalog).Active, Command{Kind: UseAbility})...)
	for _, card := range f.Hand {
		k := f.kind(card)
		if k.ClearedByDiscarding() {
			all = append(all, f.waysToClear(card.Num, k)...)
		}
		all = append(all, f.waysToUse(k, Command{Kind: PlayCard, Num: card.Num})...)
	}
	for _, card := range f.Equipped {
		all = append(all, f.waysToUse(f.kind(card).Gear.Active, Command{Kind: Activate, Num: card.Num})...)
	}
	all = append(all, f.waysToShift()...)
	for _, card := range f.Hand { // you can redraw several at once too, but that's every combination of them
		all = append(all, Command{Kind: Redraw, Discard: []int{card.Num}})
	}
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
		for _, found := range findChoices(f.Draw, f.Finds(choices)) {
			choice := c
			choice.Find = found
			all = append(all, choice)
		}
	}
	return all
}

// Generate exactly the payments accepted by this card's Lua clear rule.
func (f *Fight) waysToClear(num int, k CardKind) []Command {
	var spares []int
	for _, c := range f.Hand {
		if c.Num != num && c.Spare(f.Catalog) && (k.clearAttacks == 0 || c.kind(f.Catalog).attack()) {
			spares = append(spares, c.Num)
		}
	}
	sets := chooseMore(nil, spares, k.clearCards+k.clearAttacks)
	return project(sets, func(pay []int) Command { return Command{Kind: ClearCard, Num: num, Discard: pay} })
}

// Generate the same choices as the search panel. Equal variants have one
// button, which always spends their lowest remaining copy number first.
func findChoices(pile []Card, n int) [][]int {
	kinds := Together(pile)
	var groups []int
	for i, k := range kinds {
		groups = append(groups, slices.Repeat([]int{i}, k.Count)...)
	}
	sets := chooseMore(nil, groups, n)
	for _, set := range sets {
		// Equal groups are adjacent. Count copies without allocating a
		// deck-sized counter for every possible pair.
		last, used := -1, 0
		for i, group := range set {
			if group != last {
				last, used = group, 0
			}
			set[i] = kinds[group].Numbers[used]
			used++
		}
	}
	return sets
}

// chooseMore is every way to go from what's chosen so far to n cards.
func chooseMore[T comparable](chosen, left []T, n int) [][]T {
	if len(chosen)+len(left) < n {
		return nil
	}
	if len(chosen) == n {
		return [][]T{chosen}
	}
	var all [][]T
	for i, id := range left {
		if i == 0 || id != left[i-1] { // another of the same card is the same choice
			all = append(all, chooseMore(append(slices.Clone(chosen), id), left[i+1:], n)...)
		}
	}
	return all
}
