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

// Check the shipped visual mapping separately from the synthetic aura tests.
// Both effects use the same picture and only Vulnerability should split it.
func TestVulnerabilityUsesSplitGuard(t *testing.T) {
	a := newTestApp(t)
	mark, ok := a.kit.look.Wears("vulnerability")
	block, found := a.kit.look.Moment("block")
	check.FatalIf(t, !ok || !found || mark.ID != "split_guard" || !mark.Overhead || mark.Split == "" || mark.Shader != "", "unexpected vulnerability effect %+v", mark)
	check.ErrorIf(t, mark.Picture == "" || mark.Picture != block.Picture || block.Overhead || block.Split != "", "unexpected Block effect %+v", block)
}

// A rotated head's highest corner determines clearance even during a lunge.
func TestOverheadTracksTheDrawing(t *testing.T) {
	a := fighting(t, `"hand":[],"enemies":[{"id":"debug_ogre","at":"r1"}]`)
	who := a.you()
	who.pose.By = map[string]float64{"head": 41}
	who.lunge = 180
	point := a.overheadAt(who, youTall, 48, 0, 0)
	h := a.kit.head(who.puppet)
	bone := who.puppet.Stand(who.pose)[h.bone]
	for _, x := range []float64{h.left, h.right} {
		for _, y := range []float64{h.top, h.bottom} {
			at := bone.Move(look.Point{x, y})
			top := floor + (at[1]-look.Feet[1])*youTall/look.Tall
			check.ErrorIf(t, point[1]+24 >= top, "marker at %v crosses head at %v", point, top)
		}
	}
	who.lunge += 130
	moved := a.overheadAt(who, youTall, 48, 0, 0)
	check.ErrorIf(t, math.Abs(moved[0]-point[0]-130) > .01, "symbol was left behind from %v to %v", point, moved)
}

// Simulate a headless rig without changing the shared drawing.
func TestOverheadUsesTheChestWithoutAHead(t *testing.T) {
	a := fighting(t, `"hand":[],"enemies":[{"id":"debug_ogre","at":"r1"}]`)
	who := a.you()
	body := *who.puppet
	body.Parts = nil
	for _, part := range who.puppet.Parts {
		if part.Bone == "chest" {
			body.Parts = append(body.Parts, part)
		}
	}
	who.puppet = &body
	next := a.overheadAt(who, youTall, 48, 0, 0)
	check.ErrorIf(t, a.kit.head(&body).bone != "chest" || !(next[1] > 0 && next[1] < floor), "missing chest fallback %v", next)
}

// Both one-shot paths recompute their target while a pose is playing.
func TestShortOverheadPicturesAndShadersFollowThePose(t *testing.T) {
	a := fighting(t, `"hand":[],"enemies":[{"id":"debug_ogre","at":"r1"}]`)
	who := a.you()
	who.lunge = 140
	for _, id := range []string{"debug_badge", "debug_overhead"} {
		a.flareOn(id, sim.You)
		f := a.flares[len(a.flares)-1]
		who.lunge += 80
		who.pose.Hips[1] += 20
		p := a.following(pen{}, f)
		dx, dy := p.m.Apply(0, 0)
		check.ErrorIf(t, math.Abs(dx-80) > .01 || math.Abs(dy-20*youTall/look.Tall) > .01, "%s followed by %v, %v", id, dx, dy)
	}
}

// Signs briefly claim the centre, then release it. The next marker also
// needs clearance from the previous one's outside edge, regardless of size.
func TestOverheadMakesRoom(t *testing.T) {
	a := fighting(t, `"hand":[],"enemies":[{"id":"debug_ogre","at":"r1"}]`)
	who := a.you()
	a.riseOver(sim.You, 60, sim.Sign{Means: sim.SignDamaging, N: 24})
	w, pop := a.floats[0].dimensions(a.kit, a.now)
	at := a.overheadAt(who, youTall, 48, 0, 0)
	check.ErrorIf(t, math.Abs(at[0]-who.x) < w*pop/2+24, "marker %v covers the sign", at)
	next := a.overheadAt(who, youTall, 30, 0, at[0]+who.away()*24)
	check.ErrorIf(t, math.Abs(at[0]-next[0]) < 39, "two markers overlap at %v and %v", at, next)
	a.now += floatTakes
	settled := a.overheadAt(who, youTall, 48, 0, 0)
	check.ErrorIf(t, math.Abs(settled[0]-who.x) >= math.Abs(at[0]-who.x), "marker stayed out after the sign faded")
}

// A spirit and a marker can arrive from one card. Keep the original
// flight destination and use the space above it for the marker.
func TestOverheadClearsAHoveringSpirit(t *testing.T) {
	a := fighting(t, `"hand":[],"enemies":[{"id":"debug_ogre","at":"r1"}]`)
	foe := a.people[a.view.Enemies[0].Num]
	tall := foeHeight(a.view.Enemies[0])
	spirit := a.afflict(foe, player.Aura{ID: "debug_crosses", Stacks: 1})
	settle(foe)
	at := a.hoversAt(foe, tall, *spirit)
	marker := a.overheadAt(foe, tall, 48, 0, 0)
	check.ErrorIf(t, marker[1]+24 > at[1]-spirit.Size/2, "marker at %v covers spirit at %v", marker, at)
}

// A gain breaks the shield, view reconciliation leaves it open, and a
// second gain restarts the cut. Expiry uses the existing fade and cleanup.
func TestSplitGuardLifetime(t *testing.T) {
	a := fighting(t, `"hand":[],"enemies":[{"id":"debug_ogre","at":"r1"}]`)
	who := a.you()
	aura := player.Aura{ID: "debug_exposed", Stacks: 3}
	a.next = &player.View{Auras: []player.Aura{aura}}
	a.catches(sim.You, aura)
	settle(who)
	o := who.ails[0]
	impact := o.guardAt(a.now+240, false, true)
	a.now += 2000
	a.suffer(who, a.next.Auras)
	resting := who.ails[0].guardAt(a.now, false, true)
	check.ErrorIf(t, impact.kick < .9 || impact.height <= resting.height || resting.open != 1 || resting.height != o.Size, "unexpected impact %+v or rest %+v", impact, resting)
	still := o.guardAt(o.since, true, true)
	check.ErrorIf(t, still.open != 1 || still.kick != 0 || still != o.guardAt(a.now, true, true), "less movement must show a steady break")
	a.catches(sim.You, aura)
	check.FatalIf(t, len(who.ails) != 1 || who.ails[0].since != a.now, "reapplication should restart a single marker")
	a.now += 300
	p := pen{kit: a.kit, on: ebiten.NewImage(wide, high), alpha: 1}
	a.ailing(p, who, youTall)
	a.ailing(p, who, youTall)
	check.ErrorIf(t, len(a.kit.plates.pages) != 2, "expected two reusable halves")
	a.loses(sim.Event{Who: sim.You, Aura: aura.ID})
	who.ail(80)
	check.FatalIf(t, len(who.ails) != 1 || who.ails[0].guardAt(a.now, false, true).alpha >= 1, "missing fade")
	settle(who)
	check.ErrorIf(t, len(who.ails) != 0, "the marker survived expiry")
	a.kit.retire(true)
	check.ErrorIf(t, len(a.kit.plates.pages) != 0, "cached plates survived the run")
}
