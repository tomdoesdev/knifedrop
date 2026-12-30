package main

import (
	"fmt"
	"slices"

	"knifedrop/player"
	"knifedrop/sim"
)

// Your class's ability can change dice. You press it, and then choose which ones. If you have to choose a
// number too, that comes last.

// startBending is false if your ability does something else.
func (a *combatScene) startBending() bool {
	if !a.usesDice() || len(a.view.Dice.Bends) == 0 {
		return false
	}
	was := a.from
	a.letGo()
	if was != "bend" {
		a.from, a.which = "bend", -1
	}
	return true
}

// bendsWith is everything you could still do, once you've chosen these dice. Two that show the same number are the
// same choice, so the view only lists one of them.
func (a *combatScene) bendsWith(nums []int) []sim.Bend {
	if !a.usesDice() {
		return nil
	}
	shows := a.view.Dice.Show(nums)
	return slices.DeleteFunc(slices.Clone(a.view.Dice.Bends), func(b sim.Bend) bool {
		return len(b.Dice) < len(nums) || !slices.Equal(a.view.Dice.Show(b.Dice[:len(nums)]), shows)
	})
}

// couldBend is whether you could choose this die next.
func (a *combatScene) couldBend(num int) bool {
	return a.from == "bend" && !slices.Contains(a.bent, num) && len(a.bendsWith(append(slices.Clone(a.bent), num))) > 0
}

func (a *combatScene) bendDie(num int) {
	if slices.Contains(a.bent, num) { // you've changed your mind
		a.bent = nil
		return
	}
	if !a.couldBend(num) {
		a.refuse("That die can't change like that.")
		return
	}
	a.bent = append(slices.Clone(a.bent), num)
	if all := a.bendsWith(a.bent); len(all[0].Dice) == len(a.bent) && all[0].To == 0 {
		a.do(sim.Command{Kind: sim.UseAbility, Dice: a.bent})
	}
}

// raises is the numbers you could choose for the die you've chosen.
func (a *combatScene) raises() []sim.Bend {
	if a.from != "bend" || len(a.bent) == 0 {
		return nil
	}
	return slices.DeleteFunc(a.bendsWith(a.bent), func(b sim.Bend) bool { return b.To == 0 || len(b.Dice) != len(a.bent) })
}

// bendingNow says what to do next, over your cards.
func (a *combatScene) bendingNow(p pen) {
	if a.from != "bend" {
		return
	}
	const y, edge = 758.0, 22.0
	x, words := 960.0, a.bendWords()
	w := p.kit.width(label, 26, words)
	p.notched(x-w/2-edge, y-29, w+2*edge, 58, 10, ink)
	p.write(label, 26, x, y, bone, middle, words)
	at := 640.0
	for _, b := range a.raises() {
		words := fmt.Sprintf("%d: lose %d health", b.To, b.Loses)
		at += a.option(p, at, fmt.Sprintf("raise%d", b.To), words, true, func() {
			a.do(sim.Command{Kind: sim.UseAbility, Dice: a.bent, To: b.To})
		}, saying(a.view.Adventurer.AbilityName, fmt.Sprintf("Your %d becomes a %d", b.Before, b.After))) + 24
	}
}

func (a *combatScene) bendWords() string {
	if d := first(a.view.Dice.Now, func(d player.Die) bool { return a.hot(dieZone(d.Num)) || a.which == d.Num }); d != nil && a.couldBend(d.Num) {
		b := a.bendsWith(append(slices.Clone(a.bent), d.Num))[0]
		switch {
		case len(b.Dice) > len(a.bent)+1 || b.To > 0:
			return fmt.Sprintf("Change this %d", d.Shows)
		case b.Keeps:
			return fmt.Sprintf("Keep this %d for next turn", d.Shows)
		}
		return fmt.Sprintf("Your %d becomes a %d", b.Before, b.After)
	}
	switch {
	case len(a.bent) == 0:
		return a.view.Adventurer.AbilityName + ": choose a die to change"
	case len(a.raises()) > 0:
		return "Choose what it should show"
	}
	return "Choose the die it should match"
}
