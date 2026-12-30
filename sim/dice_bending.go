package sim

import (
	"cmp"
	"fmt"
	"slices"
)

// Bending is changing a die you've already rolled. Nothing about it is random, so you always know
// what you'll get. A class's ability does it, with the deeds here.

// bending is what a deed does to dice you choose.
type bending struct {
	takes  int                                     // how many dice you choose
	raises bool                                    // you choose a number for it too
	sides  func(dice []Die, to int) ([]int, error) // which you could turn the first of them to
	costs  func(d Deed, die Die, to int) int       // in health
}

// bends makes a deed that changes the dice you chose for the ability it's part of.
func bends(spec ActionSpec, b bending, say wording) *deedKind {
	return &deedKind{ActionSpec: spec.forOwners(anAbility), bend: &b, say: say, do: func(f *Fight, _ Subject, _ moment, d Deed, _ int) {
		dice, _ := f.chosenDice(f.bent.Dice)
		if b.sides == nil {
			f.keepDie(dice[0])
			return
		}
		side, _ := b.side(dice, f.bent)
		cost := b.cost(d, dice[0], side)
		f.turnDie(dice[0], side)
		if cost > 0 {
			f.payHealth(cost)
		}
	}}
}

// side is which one a die turns to. It's the first that would do, if you didn't say.
func (b bending) side(dice []Die, c abilityInput) (int, error) {
	sides, err := b.sides(dice, c.To)
	switch {
	case err != nil:
		return 0, err
	case c.Side == 0:
		return sides[0], nil
	}
	return c.Side, errorIf(!slices.Contains(sides, c.Side), ErrNoSide)
}

func (b bending) cost(d Deed, die Die, side int) int {
	if b.costs == nil {
		return 0
	}
	return b.costs(d, die, die.number(side))
}

var (
	matching = bending{takes: 2, sides: func(dice []Die, _ int) ([]int, error) {
		sides := dice[0].showing(dice[1].Shows)
		return sides, cmp.Or(errorIf(dice[0].Shows == dice[1].Shows, ErrSameDice), errorIf(len(sides) == 0, ErrNoSide))
	}}
	flipping = bending{takes: 1, sides: func(dice []Die, _ int) ([]int, error) { return []int{dice[0].opposite()}, nil }}
	raising  = bending{takes: 1, raises: true, costs: raiseCost, sides: func(dice []Die, to int) ([]int, error) {
		sides := dice[0].showing(to)
		return sides, errorIf(to <= dice[0].Shows || len(sides) == 0, ErrRaise)
	}}
	keeping = bending{takes: 1}
)

func (f *Fight) keepDie(die Die) {
	f.spendDice([]int{die.Num})
	f.Kept = append(slices.Clone(f.Kept), die)
	f.emit(Event{Kind: DieKept, Amount: die.Shows, Dice: []Die{die}})
}

func raiseCost(d Deed, die Die, to int) int { return (to - die.Shows) * d.Amount.Fixed }

func (f *Fight) turnDie(die Die, side int) {
	was := die.Shows
	die.turn(side)
	f.Dice = slices.Clone(f.Dice)
	f.Dice[slices.IndexFunc(f.Dice, func(d Die) bool { return d.Num == die.Num })] = die
	f.emit(Event{Kind: DieTurned, Blocked: was, Amount: die.Shows, Dice: []Die{die}, Text: die.says(f.Catalog)})
	f.dieDoes(onDieTurned, die)
}

// payHealth is a price, so nothing you have makes it any less.
func (f *Fight) payHealth(n int) {
	defer f.lostHealth(You, f.Health, n, "", true)()
	f.Health -= n
	f.emit(Event{Kind: Wounded, Amount: n, After: f.vitals()})
}

// bending is the deed that changes dice, if this has one.
func (c CardKind) bending() *bending {
	if c.bends == nil {
		return nil
	}
	return c.bends.kind().bend
}

// canBend checks the dice you chose for an ability, which is none if it doesn't change any.
func (f *Fight) canBend(active CardKind, c abilityInput) error {
	b := active.bending()
	if b == nil {
		return errorIf(len(c.Dice) > 0 || c.To != 0 || c.Side != 0, errArguments)
	}
	dice, err := f.chosenDice(c.Dice)
	if err := cmp.Or(b.check(c), err); err != nil || b.sides == nil {
		return err
	}
	side, err := b.side(dice, c)
	if err != nil {
		return err
	}
	cost := b.cost(*active.bends, dice[0], side)
	return errorIf(cost > 0 && cost >= f.Health, ErrTooHurt)
}

// check is whether you've chosen everything it needs, and nothing it doesn't.
func (b bending) check(c abilityInput) error {
	if len(c.Dice) != b.takes {
		return fmt.Errorf("choose %d %s for this", b.takes, pick(b.takes == 1, "die", "dice"))
	}
	return errorIf(c.To != 0 && !b.raises || c.Side != 0 && b.sides == nil, errArguments)
}

// waysToBend is every different thing an ability could do to your dice. Some of them aren't allowed.
func (f *Fight) waysToBend(c Command) []Command {
	b := f.who().Active.bending()
	if b == nil {
		return []Command{c}
	}
	var ways []Command
	for _, nums := range f.dieOrders(b.takes) {
		c.Dice = nums
		for to := range pick(b.raises, dieSides, 1) {
			c.To = pick(b.raises, to+1, 0)
			ways = append(ways, f.waysToTurn(*b, c)...)
		}
	}
	return ways
}

// waysToTurn is more than one way only if a die has the number on a few sides that aren't the same.
func (f *Fight) waysToTurn(b bending, c Command) []Command {
	if b.sides == nil {
		return []Command{c}
	}
	dice, _ := f.chosenDice(c.Dice)
	sides, err := b.sides(dice, c.To)
	if err != nil {
		return nil
	}
	sides = differentSides(dice[0], sides)
	if len(sides) == 1 {
		return []Command{c}
	}
	return project(sides, func(side int) Command { c.Side = side; return c })
}

// differentSides leaves out any that have the same enchantments as one before. They show the same number already.
func differentSides(d Die, sides []int) []int {
	var all []int
	seen := map[string]bool{}
	for _, side := range sides {
		d.turn(side)
		key := fmt.Sprint(d.Working())
		if !seen[key] {
			all = append(all, side)
		}
		seen[key] = true
	}
	return all
}

// dieOrders is every different way to choose 1 die, or 2 where it matters which is first.
func (f *Fight) dieOrders(takes int) [][]int {
	each := f.diceSets(1)
	if takes == 1 {
		return each
	}
	var pairs [][]int
	for _, one := range each {
		for _, other := range each {
			if other[0] != one[0] {
				pairs = append(pairs, []int{one[0], other[0]})
			}
		}
	}
	return pairs
}

// Bend is one thing you could do to your dice now, and exactly what would come of it.
type Bend struct {
	Command
	Before Die
	After  Die
	Names  []DieRef // what to call the dice you chose
	Into   string   // what it would show, with its enchantments
	Loses  int      // health
	Keeps  bool     // you'd have it next turn, and not now
}

// Bends is everything your ability could do to your dice now.
func (f *Fight) Bends() []Bend {
	active := f.who().Active
	b := active.bending()
	if b == nil || !f.RollsDice() {
		return nil
	}
	return collect(f.waysToBend(Command{Kind: UseAbility}), func(c Command) (Bend, bool) {
		if f.Check(c) != nil {
			return Bend{}, false
		}
		g := f.prediction()
		g.resolve(c, nil)
		same := func(d Die) bool { return d.Num == c.Dice[0] }
		before, _ := find(f.Dice, same)
		after, now := find(g.Dice, same)
		if !now {
			after, _ = find(g.Kept, same)
		}
		return Bend{Command: c, Before: before.clone(), After: after.clone(), Names: f.NameDice(c.Dice), Into: after.says(f.Catalog), Loses: f.Health - g.Health, Keeps: !now}, true
	})
}
