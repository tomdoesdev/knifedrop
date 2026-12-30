package sim

import (
	"slices"
	"testing"

	"knifedrop/internal/check"
)

// Opened out, a die has the numbers it can really show, and each enchantment is where it works.
func TestDieNet(t *testing.T) {
	f := withDice(t, 1, "debug_keeper", enchanted(t, "debug_spirit_die:debug_jagged", "plain_die:debug_cracked:debug_weighted@2"), "debug_any")
	for _, d := range f.Dice {
		n := f.Net(d)
		check.ErrorIf(t, n.Up == 0 || n.Sides[n.Up-1].Shows != d.Shows, "side %d of %+v is up, and it shows %d", n.Up, n, d.Shows)
		check.ErrorIf(t, len(n.Marks) != 1, "it has %+v on all of it", n.Marks)
		for _, m := range n.Working() {
			check.ErrorIf(t, m.Turns != 0, "%s ends after %d turns, but it's yours", m.Name, m.Turns)
		}
	}
	spirit, weighted := f.Net(f.Dice[0]), f.Net(f.Dice[1])
	check.ErrorIf(t, spirit.Kind != "debug_spirit_die", "it's a %s", spirit.Kind)
	check.ErrorIf(t, weighted.Sides[1].Shows != 6 || len(weighted.Sides[1].Marks) != 1, "side 2 is %+v", weighted.Sides[1])
	check.ErrorIf(t, !weighted.Marks[0].Bad, "you can't tell it's a curse")
}

// A die counts down what will end, and says nothing of what's been added for longer.
func TestDieNetCountsDown(t *testing.T) {
	f := withDice(t, 1, "debug_keeper", enchanted(t, "plain_die:debug_jagged"), "debug_any")
	f.enchantDie(f.Dice[0], Enchanted{ID: "debug_jagged"}, 2)
	f.remakeDice()
	turns := func(n DieNet) []int { return project(n.Marks, func(m DieMark) int { return m.Turns }) }
	check.ErrorIf(t, !slices.Equal(turns(f.Net(f.Dice[0])), []int{0, 2}), "they have %v left, not %v", turns(f.Net(f.Dice[0])), []int{0, 2})
	check.ErrorIf(t, !slices.Equal(turns(f.ComingDice()[0]), []int{0, 1}), "they have %v left, not %v", turns(f.ComingDice()[0]), []int{0, 1})
}

// What you'll roll next turn is only which dice, and never what they'll show.
func TestComingDiceKeepTheirSecret(t *testing.T) {
	f := withDice(t, 1, "debug_keeper", enchanted(t, "debug_spirit_die", "plain_die"), "debug_any")
	coming := f.ComingDice()
	check.FatalIf(t, len(coming) != 2, "you'd roll %d dice", len(coming))
	for i, want := range []DieKindID{"debug_spirit_die", PlainDie} {
		check.ErrorIf(t, coming[i].Kind != want || coming[i].Up != 0, "die %d is %+v", i, coming[i])
	}
}
