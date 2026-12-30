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

// bendsWith is everything you could still do, once you've chosen these dice. Two that are the same are one
// choice, so the view only lists one of them.
func (a *combatScene) bendsWith(nums []int) []sim.Bend {
	if !a.usesDice() {
		return nil
	}
	return slices.DeleteFunc(slices.Clone(a.view.Dice.Bends), func(b sim.Bend) bool {
		return len(b.Dice) < len(nums) || !a.view.Dice.Alike(b.Dice[:len(nums)], nums)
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
	if all := a.bendsWith(a.bent); len(all[0].Dice) == len(a.bent) && all[0].To == 0 && all[0].Side == 0 {
		a.do(sim.Command{Kind: sim.UseAbility, Dice: a.bent})
	}
}

// raises is the numbers you could choose for the die you've chosen.
func (a *combatScene) raises() []sim.Bend {
	if a.from != "bend" || len(a.bent) == 0 {
		return nil
	}
	return slices.DeleteFunc(a.bendsWith(a.bent), func(b sim.Bend) bool { return b.To == 0 && b.Side == 0 || len(b.Dice) != len(a.bent) })
}

// bendingNow says what to do next, over your cards.
func (a *combatScene) bendingNow(p pen) {
	if a.from != "bend" {
		return
	}
	a.asks(p, a.bendWords())
	at := 640.0
	for _, b := range a.raises() {
		words := b.Into
		if b.Loses > 0 {
			words += fmt.Sprintf(": lose %d health", b.Loses)
		}
		at += a.option(p, at, raiseZone(b), words, true, func() {
			a.do(sim.Command{Kind: sim.UseAbility, Dice: a.bent, To: b.To, Side: b.Side})
		}, saying(a.view.Adventurer.AbilityName, fmt.Sprintf("Your %d becomes a %s", b.Before.Shows, b.Into))) + 24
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
		return fmt.Sprintf("Your %d becomes a %s", b.Before.Shows, b.Into)
	}
	switch {
	case len(a.bent) == 0:
		return a.view.Adventurer.AbilityName + ": choose a die to change"
	case len(a.raises()) > 0:
		return "Choose what it should show"
	}
	return "Choose the die it should match"
}

// raiseZone names a choice of number. It only needs the side if you have to choose between a few.
func raiseZone(b sim.Bend) string {
	if b.Side > 0 {
		return fmt.Sprintf("raise%d.%d", b.To, b.Side)
	}
	return fmt.Sprintf("raise%d", b.To)
}
