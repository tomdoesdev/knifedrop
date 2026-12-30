package sim

import (
	"cmp"
	"slices"
)

// Paying for a card: which dice you could use, which to suggest, and what using them does.

// chosenDice finds dice by their numbers, in the order you chose them.
func (f *Fight) chosenDice(nums []int) ([]Die, error) {
	var dice []Die
	for i, num := range nums {
		d, ok := find(f.Dice, func(d Die) bool { return d.Num == num })
		if !ok || slices.Contains(nums[:i], num) {
			return nil, ErrNoDie
		}
		dice = append(dice, d)
	}
	return dice, nil
}

func (f *Fight) spendDice(nums []int) {
	f.Dice = slices.DeleteFunc(slices.Clone(f.Dice), func(d Die) bool { return slices.Contains(nums, d.Num) })
}

// canPay checks the dice for a card you're about to play.
func (f *Fight) canPay(card Card, target Subject, nums []int) error {
	if !f.RollsDice() {
		return errorIf(len(nums) > 0, ErrNoDice)
	}
	dice, err := f.chosenDice(nums)
	if err != nil {
		return err
	}
	return f.diceCostOn(card, target).check(shown(dice))
}

func (f *Fight) canCharge(c chargeInput) error {
	i := cardIndex(f.Hand, c.Num)
	switch {
	case !f.RollsDice():
		return ErrNoDice
	case i < 0:
		return ErrNoCard
	}
	p, k := f.DiceCost(f.Hand[i]), f.kind(f.Hand[i])
	if p.Charge == 0 || k.Play == nil || k.Has(Unplayable) {
		return ErrNoCharge
	}
	dice, err := f.chosenDice(c.Dice)
	if err != nil {
		return err
	}
	return p.charge(shown(dice))
}

// charge puts some dice towards a card. It stays in your hand, even once it's full.
func (f *Fight) charge(c chargeInput) {
	dice := f.putOn(c.Num, c.Dice)
	card := &f.Hand[cardIndex(f.Hand, c.Num)]
	card.Charge += min(f.DiceCost(*card).Left(), sumOfFaces(shown(dice)))
	f.used += len(c.Dice)
	e := cardEvent(f.Catalog, CardCharged, *card)
	e.Amount, e.Blocked, e.Dice = card.Charge, f.DiceCost(*card).Charge, dice
	f.emit(e)
	f.diceDo(onDieSpent, dice)
	f.settle()
}

// Payments is every different way to pay for a card with the dice you have, from the lowest. Two dice that are the
// same in every way are the same choice.
func (f *Fight) Payments(card Card, at Rank) [][]int {
	p := f.diceCostOn(card, f.playedTarget(card, at))
	var ways [][]int
	for _, nums := range f.diceSets(len(p.Sockets)) {
		if dice, _ := f.chosenDice(nums); p.check(shown(dice)) == nil {
			ways = append(ways, nums)
		}
	}
	slices.SortStableFunc(ways, func(a, b []int) int { return f.total(a) - f.total(b) })
	return ways
}

func (f *Fight) total(nums []int) int {
	return sumOf(f.Dice, func(d Die) int { return countIf(slices.Contains(nums, d.Num), d.Shows) })
}

// diceSets is every different set of n dice you could choose.
func (f *Fight) diceSets(n int) [][]int {
	dice := slices.SortedStableFunc(slices.Values(plainestFirst(f.Dice)), func(a, b Die) int { return a.Shows - b.Shows })
	first := func(d Die) int { return slices.IndexFunc(dice, d.like) }
	slices.SortStableFunc(dice, func(a, b Die) int { return cmp.Compare(first(a), first(b)) })
	kinds := project(dice, first)
	return project(chooseMore(nil, kinds, n), func(some []int) []int {
		var nums []int
		for i, kind := range some { // the next one that's just like it
			nums = append(nums, dice[kind+countWhere(some[:i], func(k int) bool { return k == kind })].Num)
		}
		return nums
	})
}

// Suggest pays for a card with the lowest dice that work, if you haven't chosen any. If something enchants a die you
// choose, it's the lowest one left. It leaves anything else alone.
func (f *Fight) Suggest(c Command) Command { return f.suggestDie(f.kindFor(c), f.SuggestPayment(c)) }

// SuggestPayment only chooses the dice that pay for a card.
func (f *Fight) SuggestPayment(c Command) Command {
	if c.Kind != PlayCard || len(c.Dice) > 0 || !f.RollsDice() {
		return c
	}
	if i := cardIndex(f.Hand, c.Num); i >= 0 {
		card := f.Hand[i]
		dice := plainestFirst(f.Dice)
		at, _ := f.diceCostOn(card, f.playedTarget(card, c.Target)).Cheapest(shown(dice), 0)
		c.Dice = project(at, func(i int) int { return dice[i].Num })
	}
	return c
}

// Affords is whether you have the dice to play a card, whoever you'd aim it at.
func (f *Fight) Affords(card Card) bool {
	return !f.RollsDice() || len(f.Payments(card, 0)) > 0
}

// withDice turns each command into every way of doing it with the dice you have.
func (f *Fight) withDice(all []Command) []Command {
	if !f.RollsDice() {
		return all
	}
	var ways []Command
	for _, c := range all {
		for _, way := range f.waysWithDice(c) {
			ways = append(ways, f.waysToPick(f.kindFor(c), way)...)
		}
	}
	for _, card := range f.Hand {
		for _, one := range f.diceSets(1) {
			ways = append(ways, Command{Kind: Charge, Num: card.Num, Dice: one})
		}
	}
	return append(ways, f.waysToBorrow()...)
}

func (f *Fight) waysWithDice(c Command) []Command {
	switch {
	case c.Kind == UseAbility:
		return f.waysToBend(c)
	case c.Kind != PlayCard:
		return []Command{c}
	}
	return project(f.Payments(CardByNumber(f.Hand, c.Num), c.Target), func(nums []int) Command {
		c.Dice = nums
		return c
	})
}
