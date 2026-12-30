package main

import (
	"testing"

	"github.com/hajimehoshi/ebiten/v2"

	"knifedrop/headless"
	"knifedrop/internal/check"
	"knifedrop/player"
	"knifedrop/sim"
)

// What the lamp says a card will do is what happens when you play it, whether or not it overexerts you.
func TestTheLampKeepsItsWord(t *testing.T) {
	c := newBoard(t, headless.Bringing{Deck: []sim.CardID{"debug_dear_hit", "debug_dear_hit"}}, oneFight("debug_pack[debug_ogre+debug_ogre]"))
	c.commitFight(t)
	c.settle(t)
	for i, over := range []bool{false, true} {
		left := c.combat().oilNow().left
		c.key(t, ebiten.Key1)
		c.frame(t, c.at(t, rankID(sim.Rank(i)))) // someone new each time, so nobody's defeated
		said := c.combat().oilNow()
		check.FatalIf(t, said.over != over || said.left != left || said.next == nil, "holding a card, the lamp says %+v", said)
		c.key(t, ebiten.KeyEnter)
		c.settle(t)
		if over {
			now := sim.Bar{Used: c.view.Exertion, Locked: c.view.Locked}
			check.ErrorIf(t, now != *said.next || said.then != 0 || said.locks == 0, "the lamp said %+v, then %+v, and now it's %+v", said, *said.next, now)
			return
		}
		check.ErrorIf(t, c.view.Left() != said.then || c.view.Next() != *said.next, "the lamp said %+v, then %+v, and now you have %d left, then %+v", said, *said.next, c.view.Left(), c.view.Next())
	}
}

// Nothing locks if the blow that overexerts you would defeat someone.
func TestAKillingBlowDoesNotLock(t *testing.T) {
	c := newBoard(t, headless.Bringing{Deck: []sim.CardID{"debug_dear_hit", "debug_dear_hit"}}, oneFight("debug_pack[debug_rat+debug_ogre+debug_ogre]"))
	c.commitFight(t)
	c.settle(t)
	c.key(t, ebiten.Key1)
	c.frame(t, c.at(t, rankID(2)))
	c.key(t, ebiten.KeyEnter)
	c.settle(t)
	c.key(t, ebiten.Key1)
	for i, locks := range []bool{false, true} {
		c.frame(t, c.at(t, rankID(sim.Rank(i))))
		o := c.combat().oilNow()
		check.ErrorIf(t, !o.over || (o.locks > 0) != locks, "aiming at rank %d, the lamp says %+v", i, o)
	}
}

// Before you aim, next turn is only shown if it's the same whoever you choose.
func TestNextTurnIsOnlyShownIfItsCertain(t *testing.T) {
	to := func(used int) player.Target {
		return player.Target{Then: sim.Aftermath{Next: &sim.Bar{Used: used}}}
	}
	same := sameNext([]player.Target{to(3), to(3)})
	check.ErrorIf(t, same == nil || same.Used != 3, "it's the same for both, but it says %+v", same)
	for _, each := range [][]player.Target{nil, {to(3), to(4)}, {to(3), {}}, {{}, to(3)}} {
		if got := sameNext(each); got != nil {
			t.Errorf("%+v says %+v", each, *got)
		}
	}
}

// The flame's outside the panel, so it has to keep to the left of your health and your block.
func TestTheFlameKeepsOff(t *testing.T) {
	const most, half = .62 + .5, 36.0 // as big as it gets
	right, block := flameX+half*most, youAt-146-31.0
	check.ErrorIf(t, right > block, "the flame reaches %.0f, and your block starts at %.0f", right, block)
}

// Passing would kill you. An overexerting block already includes the enemy
// response, so both the health bar and the death warning must use it directly.
func TestBlockReplacesLethalForecast(t *testing.T) {
	a := fighting(t, `"health":2,"hand":["debug_block"],"exertion":9,"enemies":[{"id":"debug_rat","at":"r1","step":1}]`)
	c := a.scene.(*combatScene)
	if _, dies := c.wouldLose(); !dies {
		t.Fatal("expected a lethal attack before choosing a card")
	}
	c.pickUp("hand", 0)
	lost, dies := c.wouldLose()
	a.watch(t, `{"play":"debug_block"}`)
	if lost != 0 || dies || a.view.Health != 2 || a.view.Round != 2 {
		t.Fatalf("loss %d, death %t, actually %d health in round %d", lost, dies, a.view.Health, a.view.Round)
	}
}

// Once nothing more can lock, the lamp warns you that overexerting would lose you your next turn. A blow that
// defeats someone costs you nothing, and neither does one that wins the fight.
func TestTheLampWarnsOfALostTurn(t *testing.T) {
	const ogre, dying = `{"id":"debug_ogre","at":"r1"}`, `{"id":"debug_ogre","at":"r1","health":1}`
	for _, tc := range []struct {
		name, setup string
		locks       int
		costly      bool
	}{
		{"nothing left to lock", `"locked":6,"enemies":[` + ogre + `]`, 0, true},
		{"defeating someone", `"locked":6,"enemies":[` + dying + `,{"id":"debug_ogre","at":"r2"}]`, 0, false},
		{"winning", `"locked":6,"enemies":[` + dying + `]`, 0, false},
		{"something left to lock", `"exertion":9,"enemies":[` + ogre + `]`, 3, false},
		{"winning with something left to lock", `"exertion":9,"enemies":[` + dying + `]`, 0, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := fighting(t, `"hand":["debug_dear_hit"],`+tc.setup).scene.(*combatScene)
			c.pickUp("hand", 0)
			c.keyed = true // aiming at the first of them
			o := c.oilNow()
			check.ErrorIf(t, !o.over || o.locks != tc.locks || o.costly != tc.costly, "the lamp says %+v", o)
		})
	}
}
