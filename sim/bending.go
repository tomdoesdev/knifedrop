package sim

import (
	"fmt"
	"slices"
)

// Bending is changing a die you've already rolled. Nothing about it is random, so you always know
// what you'll get. A class's ability does it, with the deeds here.

// bending is what a deed does to dice you choose.
type bending struct {
	takes  int  // how many dice you choose
	raises bool // you choose a number for it too
	can    func(f *Fight, d Deed, dice []Die, to int) error
	do     func(f *Fight, d Deed, dice []Die, to int)
}

// bends makes a deed that changes the dice you chose for the ability it's part of.
func bends(spec ActionSpec, b bending, say wording) *deedKind {
	return &deedKind{ActionSpec: spec.forOwners(anAbility), bend: &b, say: say, do: func(f *Fight, _ Subject, _ moment, d Deed, _ int) {
		dice, _ := f.chosenDice(f.bent.Dice)
		b.do(f, d, dice, f.bent.To)
	}}
}

var (
	matching = bending{takes: 2, can: func(_ *Fight, _ Deed, dice []Die, _ int) error {
		return errorIf(dice[0].Shows == dice[1].Shows, ErrSameDice)
	}, do: func(f *Fight, _ Deed, dice []Die, _ int) { f.turnDie(dice[0], dice[1].Shows) }}

	flipping = bending{takes: 1, do: func(f *Fight, _ Deed, dice []Die, _ int) { f.turnDie(dice[0], dice[0].opposite()) }}

	raising = bending{takes: 1, raises: true, can: func(f *Fight, d Deed, dice []Die, to int) error {
		if to <= dice[0].Shows || !slices.Contains(dice[0].faces[:], to) {
			return ErrRaise
		}
		return errorIf(raiseCost(d, dice[0], to) >= f.Health, ErrTooHurt)
	}, do: func(f *Fight, d Deed, dice []Die, to int) {
		f.turnDie(dice[0], to)
		f.payHealth(raiseCost(d, dice[0], to))
	}}

	keeping = bending{takes: 1, do: func(f *Fight, _ Deed, dice []Die, _ int) {
		f.spendDice([]int{dice[0].Num})
		f.Kept = append(slices.Clone(f.Kept), dice[0])
		f.emit(Event{Kind: DieKept, Amount: dice[0].Shows, Dice: dice})
	}}
)

func raiseCost(d Deed, die Die, to int) int { return (to - die.Shows) * d.Amount.Fixed }

func (f *Fight) turnDie(die Die, to int) {
	f.Dice = slices.Clone(f.Dice)
	for i := range f.Dice {
		if f.Dice[i].Num == die.Num {
			f.Dice[i].Shows = to
			f.emit(Event{Kind: DieTurned, Blocked: die.Shows, Amount: to, Dice: []Die{f.Dice[i]}})
		}
	}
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
		return errorIf(len(c.Dice) > 0 || c.To != 0, errArguments)
	}
	if len(c.Dice) != b.takes {
		return fmt.Errorf("choose %d %s for this", b.takes, pick(b.takes == 1, "die", "dice"))
	}
	if c.To != 0 && !b.raises {
		return errArguments
	}
	dice, err := f.chosenDice(c.Dice)
	if err != nil || b.can == nil {
		return err
	}
	return b.can(f, *active.bends, dice, c.To)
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
			ways = append(ways, c)
		}
	}
	return ways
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
	Before int  // what the die shows
	After  int  // what it would show
	Loses  int  // health
	Keeps  bool // you'd have it next turn, and not now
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
		return Bend{Command: c, Before: before.Shows, After: after.Shows, Loses: f.Health - g.Health, Keeps: !now}, true
	})
}
