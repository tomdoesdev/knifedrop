package main

import (
	"os"
	"slices"
	"testing"

	"knifedrop/engine"
	"knifedrop/internal/check"
)

// Shoving has a card that pushes the front enemy to the back, past one that hurts it.
func shoving(t *testing.T) (*app, engine.Command) {
	t.Helper()
	lua, err := os.ReadFile("../../testdata/kdh/shoving.lua")
	check.NoError(t, err)
	a := sceneGame(t, 1, string(lua))
	return a, a.picked(t, "play")
}

// InPlace checks that everyone alive stands at their rank, and that you'd click
// whoever you see there.
func (a *app) inPlace(t *testing.T) {
	t.Helper()
	a.zones = nil
	a.foeAreas(a.view.Combat.Foes)
	for i, e := range a.view.Combat.Foes {
		if e.HP == 0 {
			continue
		}
		check.ErrorIf(t, a.people[e.ID].x != spot(i), "%s stands at %v, not at rank %d", e.Name, a.people[e.ID].x, i+1)
		z := slices.IndexFunc(a.zones, func(z zone) bool { return z.kind == "foe" && z.x < spot(i) && spot(i) < z.x+z.w })
		check.ErrorIf(t, z < 0 || a.zones[z].id != e.ID, "%s isn’t what you click at rank %d", e.Name, i+1)
	}
}

// Everyone is at their rank before the next step plays, so a hit lands where the
// enemy has gone.
func TestWalkingToAPlace(t *testing.T) {
	a, push := shoving(t)
	who := push.Target
	a.moved(t, push)
	walks := 0
	for n, last := 0, ""; a.busy(); n++ {
		check.FatalIf(t, n > 3000, "still moving: %v", a.running)
		a.ticks(t, 1)
		if a.current.Kind != last {
			if last == "shift" {
				walks++
				a.inPlace(t)
			}
			last = a.current.Kind
		}
	}
	a.inPlace(t)
	check.ErrorIf(t, walks != 2 || a.view.Combat.Foes[2].ID != who, "%d walks, %+v", walks, a.view.Combat.Foes)
}

// A push of two places is two steps, with nothing in between. Whoever was passed in the
// first has arrived, and stands still in the second.
func TestOnlyWhoeverMovesWalks(t *testing.T) {
	a := sceneGame(t, 1, `{enemies={{id="post"},{id="post"},{id="post"}}, hand={"shove"}, deck={"shove"}, faces={6,5,4,3}, add={
		cards={shove={name="Shove",class="pugilist",art="jab",cost="any",effects={{when="played",op="push",amount=2}}}},
		enemies={post={name="Post",art="skeleton_warrior",hp=30,moves={"wait"}}}, moves={wait={name="Wait",damage=1,turns=9}}}}`)
	passed := a.view.Combat.Foes[1].ID
	a.moved(t, a.picked(t, "play"))
	var left []float64
	for n := 0; a.busy(); n++ {
		check.FatalIf(t, n > 3000, "still moving: %v", a.running)
		a.ticks(t, 1)
		if trip := a.people[passed].trip; trip.from != trip.to && !slices.Contains(left, trip.left) {
			left = append(left, trip.left)
		}
	}
	check.ErrorIf(t, len(left) != 1, "it set off at %v", left)
	a.inPlace(t)
}

func TestWalkingSettles(t *testing.T) {
	a, push := shoving(t)
	a.moved(t, push)
	ended := a.settle(t)
	check.ErrorIf(t, !slices.ContainsFunc(ended, func(m animation) bool { return m.kind == "walk" }), "nobody walked: %v", ended)
	a.inPlace(t)
}

// Skipping puts everyone where they were going.
func TestSkippingAWalk(t *testing.T) {
	a, push := shoving(t)
	a.moved(t, push)
	for n := 0; a.current.Kind != "shift"; n++ {
		check.FatalIf(t, n > 3000, "nobody walked")
		a.ticks(t, 1)
	}
	a.ticks(t, 3)
	a.skip()
	a.inPlace(t)
	a.still(t)
	a.inPlace(t)
}
