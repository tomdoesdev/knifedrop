package main

import (
	"math"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"

	"knifedrop/internal/check"
	"knifedrop/look"
	"knifedrop/player"
	"knifedrop/sim"
)

// A halo goes wherever their head goes, and it's never too big or in the floor.
func TestAHaloStaysOnTheirHead(t *testing.T) {
	a := fighting(t, `"hand":[],"enemies":[{"id":"debug_ogre","at":"r1"}]`)
	you := a.people[sim.You]
	at := func(most float64) (x, y, wide float64) {
		p, wide := pen{kit: a.kit, alpha: 1}.standing(you, 0, look.Tall, a.now).crowned(you, look.Tall, most)
		x, y = p.m.Apply(0, 0)
		return x, y, wide
	}
	x, y, wide := at(1000)
	check.ErrorIf(t, y+wide/2 > 0 || y > -look.Tall/2, "it's at %v, and %v wide", y, wide)
	you.lunge += 300
	moved, _, _ := at(1000)
	check.ErrorIf(t, math.Abs(moved-x-300) > .01, "they moved 300, and it moved %v", moved-x)
	you.pose.By = map[string]float64{"head": 40}
	turnedX, turnedY, _ := at(1000)
	check.ErrorIf(t, turnedX == moved && turnedY == y, "their head turned, and it didn't move")
	_, _, small := at(20)
	check.ErrorIf(t, small != 20, "it can be 20 wide at most, and it's %v", small)
}

// It has a part on their own picture, which starts again whenever they get more.
func TestWhatLastsKnowsWhenItStarted(t *testing.T) {
	a := fighting(t, `"hand":[],"enemies":[{"id":"debug_ogre","at":"r1"}]`)
	a.w, a.h = wide, high
	you, now := a.people[sim.You], a.now
	a.next = &player.View{Auras: []player.Aura{{ID: "debug_haloed", Stacks: 1}}}
	for _, later := range []float64{0, 500} {
		a.now = now + later
		a.timeline = a.planEvents([]sim.Event{{Kind: sim.AuraGained, Who: sim.You, Aura: "debug_haloed", Text: "another label"}})
		a.playOut()
		check.FatalIf(t, len(you.ails) != 1 || you.ails[0].since != a.now || you.ails[0].goal != 1, "at %v it shows %+v", a.now, you.ails)
	}
	a.now += 50
	a.suffer(you, a.next.Auras)
	check.ErrorIf(t, you.ails[0].since == a.now, "they haven't got any more, and it started again")
	you.ails[0].is = 1
	a.Draw(ebiten.NewImage(wide, high))
	check.ErrorIf(t, a.kit.mirror == nil, "it wasn't drawn on their picture")
	a.next.Auras = nil
	a.timeline = a.planEvents([]sim.Event{{Kind: sim.AuraEnded, Who: sim.You, Aura: "debug_haloed"}})
	a.playOut()
	check.ErrorIf(t, you.ails[0].goal != 0, "the overlay should fade when the aura ends")
}
