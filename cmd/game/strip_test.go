package main

import (
	"testing"

	"knifedrop/headless"
	"knifedrop/internal/check"
	"knifedrop/look"
	"knifedrop/player"
	"knifedrop/sim"
)

// Nothing in the strip can cover anything else, however much you're carrying or holding.
func TestTheStripFits(t *testing.T) {
	for gear := range 9 {
		for _, cards := range []int{1, 5, 10} {
			a := &combatScene{playfield: &playfield{}}
			a.view.Equipped, a.view.Hand = make([]player.Card, gear), make([]player.Card, cards)
			if gear > 0 {
				last := gearX(gear-1, gear) + gearStep(gear)
				check.ErrorIf(t, last > a.abilityX(), "with %d pieces of equipment, the last one ends at %.0f, and your ability starts at %.0f", gear, last, a.abilityX())
			}
			first, _, _, k, gap := a.inRow(0)
			last, _, _, _, _ := a.inRow(cards - 1)
			half := cardWide * k / 2
			check.ErrorIf(t, first-half < a.panelEnd() || last+half > endAt-165, "with %d pieces of equipment, %d cards go from %.0f to %.0f", gear, cards, first-half, last+half)
			check.ErrorIf(t, gap < 60, "with %d pieces of equipment, you can only see %.0f of each of %d cards", gear, gap, cards)
		}
	}
}

// Your health, and theirs, are always between the people and your cards.
func TestCardsKeepOffHealth(t *testing.T) {
	a := &combatScene{playfield: &playfield{}}
	a.w, a.h = wide, high
	a.view.Hand = make([]player.Card, 5)
	_, y, _, k, _ := a.inRow(0)
	check.ErrorIf(t, y-cardHigh*k < coinsEnd-lift, "your cards start at %.0f, and what's stuck to people ends at %.0f", y-cardHigh*k, coinsEnd-lift)
}

// Before you play a card, the totals over your head are what would be left.
func TestAimingShowsWhatWouldBeLeft(t *testing.T) {
	c := newBoard(t, headless.Bringing{Deck: []sim.CardID{"debug_dear_hit", "debug_block"}}, twoRats)
	c.commitFight(t)
	c.settle(t)
	now, _ := c.combat().wouldLose()
	check.FatalIf(t, now == 0 || now != c.view.Loses, "you'd lose %d, and the screen says %d", c.view.Loses, now)
	for i, card := range c.view.Hand {
		c.click(t, cardZone(i))
		if card.Targeted {
			c.frame(t, c.at(t, rankID(card.Targets[0].At)))
		}
		then, _ := c.combat().wouldLose()
		check.ErrorIf(t, then >= now, "%s would leave you losing %d, and it's %d now", card.ID, then, now)
		c.letGo()
	}
}

// People are bigger than the effects were drawn for, so those have to grow too.
func TestEffectsGrowWithPeople(t *testing.T) {
	e := grown(look.Effect{Size: 100, Falls: 10})
	check.ErrorIf(t, e.Size != 100*bigger || e.Falls != 10*bigger, "%+v", e)
}
