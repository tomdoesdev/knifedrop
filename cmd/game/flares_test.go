package main

import (
	"math"
	"slices"
	"strings"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"

	"knifedrop/internal/check"
	"knifedrop/look"
	"knifedrop/sim"
)

// flared plays something out, and gives every debug effect that was shown. The rest are the game's own,
// such as for blocking.
func (a *app) flared(t *testing.T, line string) []flare {
	t.Helper()
	const frame, most = 1000.0 / 60, 60 * 10
	if err := a.line(line, false); err != nil || a.trouble != "" {
		t.Fatal(err, a.trouble)
	}
	var all []flare
	for range most {
		if a.next == nil {
			return slices.DeleteFunc(all, func(f flare) bool { return !strings.HasPrefix(f.ID, "debug_") })
		}
		a.dt = frame
		a.now += frame
		a.rolling()
		all = append(all, slices.DeleteFunc(slices.Clone(a.flares), func(f flare) bool { return seen(all, f) })...)
		a.move()
	}
	t.Fatal("it's still being shown ten seconds later")
	return nil
}

func seen(all []flare, f flare) bool {
	return slices.ContainsFunc(all, func(o flare) bool { return o.seed == f.seed })
}

const cleaving = `"auras":{"debug_cleaving":3},"hand":["debug_hit"],"enemies":[{"id":"debug_ogre","at":"r1"},{"id":"debug_ogre","at":"r2"}]`

func TestAJumpGoesFromWhoeverYouHit(t *testing.T) {
	a := fighting(t, cleaving)
	all := a.flared(t, `{"play":"debug_hit","at":"r1"}`)
	check.FatalIf(t, len(all) != 1 || all[0].ID != "debug_jump", "it should jump once, and not %+v", all)
	if from, to := all[0].from[0], all[0].to[0]; math.Abs(from-rankX(0)) > 10 || math.Abs(to-rankX(1)) > 10 { // they're still walking in
		t.Errorf("it went from %v to %v", from, to)
	}
}

// Whoever it jumps from can be gone before it's shown.
func TestAJumpFromSomeoneWhoDied(t *testing.T) {
	a := fighting(t, `"auras":{"debug_cleaving":3},"hand":["debug_hit"],"enemies":[{"id":"debug_ogre","at":"r1","health":1},{"id":"debug_ogre","at":"r2"}]`)
	if all := a.flared(t, `{"play":"debug_hit","at":"r1"}`); len(all) != 1 {
		t.Errorf("it should still jump, and not %+v", all)
	}
}

func TestEnemiesHaveEffects(t *testing.T) {
	a := fighting(t, `"hand":[],"enemies":[{"id":"debug_rat","at":"r1"},{"id":"debug_drummer","at":"r2"}]`)
	if ids, want := shownIn(a.flared(t, `{"end":true}`)), []string{"debug_blade", "debug_shout"}; !slices.Equal(ids, want) {
		t.Errorf("got %q, and not %q", ids, want)
	}
}

func shownIn(all []flare) (ids []string) {
	for _, f := range all {
		ids = append(ids, f.ID)
	}
	return ids
}

func TestCardsHaveEffects(t *testing.T) {
	const two = `"enemies":[{"id":"debug_ogre","at":"r1"},{"id":"debug_ogre","at":"r2"}]`
	for name, c := range map[string]struct {
		setup, play string
		want        []string
	}{
		"on you, and everyone it hits": {`"hand":["debug_sweep"],` + two, `{"play":"debug_sweep","at":"r1"}`, []string{"debug_shine", "debug_blade", "debug_blade"}},
		"not an attack":                {`"hand":["debug_block"],` + two, `{"play":"debug_block"}`, []string{"debug_shine"}},
		"its movement's own":           {`"hand":["debug_hit"],` + two, `{"play":"debug_hit","at":"r1"}`, nil},
	} {
		t.Run(name, func(t *testing.T) {
			if ids := shownIn(fighting(t, c.setup).flared(t, c.play)); !slices.Equal(ids, c.want) {
				t.Errorf("got %q, and not %q", ids, c.want)
			}
		})
	}
}

// Something that crosses the room has to get there before it does anything.
func TestAShotLandsBeforeItHurts(t *testing.T) {
	a := fighting(t, `"hand":[],"enemies":[{"id":"debug_goblin","at":"r1"}]`)
	all := a.flared(t, `{"end":true}`)
	if ids, want := shownIn(all), []string{"debug_arrow", "debug_blade"}; !slices.Equal(ids, want) {
		t.Fatalf("got %q, and not %q", ids, want)
	}
	if waited := all[1].since - all[0].since; waited < 150 {
		t.Errorf("it hurt you %.0f after it was shot, and it takes 150 to land", waited)
	}
	if all[0].from[0] <= all[0].to[0] {
		t.Errorf("it went from %v to %v, and you're on the left", all[0].from, all[0].to)
	}
}

// Whatever's drawn as if you're hitting them is turned round when they hit you, or if it pulls.
func TestEffectsFaceTheRightWay(t *testing.T) {
	a := fighting(t, `"hand":[],"enemies":[{"id":"debug_ogre","at":"r1"}]`)
	turned := func(id string, who sim.Subject) bool {
		a.flareOn(id, who)
		return a.flares[len(a.flares)-1].flip
	}
	them := a.view.Enemies[0].Num
	check.ErrorIf(t, turned("debug_blade", them) == turned("debug_blade", sim.You), "it looks the same from both sides")
	check.ErrorIf(t, turned("debug_blade", them) == turned("debug_pull", them), "a pull goes the same way as a push")
}

// Something on a person's own picture is drawn with them, however much is moving.
func TestAnEffectOnSomeonesPicture(t *testing.T) {
	for name, still := range map[string]bool{"as usual": false, "less movement": true} {
		t.Run(name, func(t *testing.T) {
			a := fighting(t, `"hand":[],"enemies":[{"id":"debug_ogre","at":"r1"}]`)
			a.w, a.h, a.prefs.Still = wide, high, still
			them := a.view.Enemies[0].Num
			a.flareOn("debug_blade", them)
			a.Draw(ebiten.NewImage(wide, high))
			check.ErrorIf(t, a.kit.mirror != nil, "nothing's on their picture yet")
			for _, who := range []sim.Subject{sim.You, them} {
				a.flareOn("debug_glint", who)
				got := a.flares[len(a.flares)-1].on
				check.ErrorIf(t, got != who, "it's on %d, and not %d", got, who)
			}
			a.Draw(ebiten.NewImage(wide, high))
			check.ErrorIf(t, a.kit.mirror == nil, "it wasn't drawn")
		})
	}
}

func TestLessMovementHasNoSparks(t *testing.T) {
	for name, still := range map[string]bool{"as usual": false, "less movement": true} {
		t.Run(name, func(t *testing.T) {
			a := fighting(t, cleaving)
			a.prefs.Still = still
			all := a.flared(t, `{"play":"debug_hit","at":"r1"}`)
			check.ErrorIf(t, len(all) != 1 || (len(all[0].sparks) == 0) != still, "it showed %+v", all)
		})
	}
}

// A picture is gone by the end, and it's never bigger than its effect says.
func TestAPictureGrowsAndFades(t *testing.T) {
	last := 0.0
	for _, at := range []float64{0, .1, .2, .3, .5, .6} {
		size, seen := appears(at)
		check.ErrorIf(t, size < last || size > 1, "at %v it's %v, and it was %v", at, size, last)
		check.ErrorIf(t, at >= .3 && seen != 1, "at %v you can see %v of it", at, seen)
		last = size
	}
	_, first := appears(0)
	_, end := appears(1)
	check.ErrorIf(t, first != 0 || end > .001 || last != 1, "it starts at %v, ends at %v and grows to %v", first, end, last)
}

// You can gain block as you hit someone, and then step back.
func TestAPictureMovesWithWhoeverItIsOn(t *testing.T) {
	a := fighting(t, `"hand":[],"enemies":[{"id":"debug_ogre","at":"r1"}]`)
	you := a.people[sim.You]
	for id, want := range map[string]float64{"debug_picture": -260, "debug_shine": 0} {
		you.lunge = 300
		a.flareOn(id, sim.You)
		you.lunge = 40
		p := a.following(pen{}, a.flares[len(a.flares)-1])
		moved, _ := p.m.Apply(0, 0)
		check.ErrorIf(t, moved != want, "%s moved %v, and not %v", id, moved, want)
	}
}

func TestEffectsEnd(t *testing.T) {
	f := flare{Effect: look.Effect{Takes: 100, Sparks: look.Sparks{Takes: 300}}, since: 1000}
	for now, want := range map[float64]bool{900: false, 1050: false, 1200: false, 1301: true} {
		check.ErrorIf(t, f.over(now) != want, "at %v, over should be %v", now, want)
	}
}

// The shatter, skin and falling flakes all count from impact. They expire
// independently, and the same skin can also be used without the shatter.
func TestLayersAtImpact(t *testing.T) {
	a := fighting(t, `"hand":[],"enemies":[{"id":"debug_ogre","at":"r1"}]`)
	a.takeBlow(sim.Event{Amount: 1, After: sim.Vitals{Health: 10}}, "debug_shatter")
	want := []string{"debug_shatter", "debug_chill", "debug_flakes"}
	check.FatalIf(t, !slices.Equal(shownIn(a.flares), want), "impact showed %v", shownIn(a.flares))
	for i, delay := range []float64{0, 50, 120} {
		f := a.flares[i]
		check.ErrorIf(t, f.on != sim.You || f.since != a.now+delay, "%s on %d after %v", f.ID, f.on, f.since-a.now)
	}
	impact := a.now
	for i, elapsed := range []float64{101, 251, 421} {
		a.now = impact + elapsed
		a.move()
		check.ErrorIf(t, !slices.Equal(shownIn(a.flares), want[i+1:]), "after %vms, still showing %v", elapsed, shownIn(a.flares))
	}
	them := a.view.Enemies[0].Num
	a.flareOn("debug_chill", them)
	check.FatalIf(t, !slices.Equal(shownIn(a.flares), want[1:]), "standalone effect showed %v", shownIn(a.flares))
	check.ErrorIf(t, a.flares[0].on != them || a.flares[1].on != them, "the layers should both be on the enemy")
}

// Real effects can only use sounds that have been made.
func TestEffectsHaveTheirSounds(t *testing.T) {
	a, lib := newTestApp(t), newLibrary(t)
	for _, e := range a.kit.look.Effects() {
		if e.Sound != "" {
			a.hear(e.Sound)
		}
	}
	a.checkCues(t, lib)
}

func TestAPreparingEnemyUsesItsOwnSound(t *testing.T) {
	a := fighting(t, `"hand":[],"enemies":[{"id":"debug_drummer","at":"r1"},{"id":"debug_skeleton_mage","at":"r2"}]`)
	for who, want := range map[sim.Subject]string{1: "joined", 2: "cast"} {
		a.cues = nil
		e := sim.Event{Kind: sim.EnemyPrepared, Who: who}
		a.hearPrepared(e)
		a.flareOn(a.kit.look.Shown(a.kit.look.Prepares(string(a.foe(who).ID)), 0).Self, who)
		check.ErrorIf(t, len(a.cues) != 1 || a.cues[0][0] != want, "%d should sound like %s, and not %q", who, want, a.cues)
	}
}

// A joint rotates with its parent and changes position when the hand shuts.
// A free projectile must keep its launch point while a tether follows both ends.
func TestSpellsReleasedFromMovingHands(t *testing.T) {
	wrist, palm, fist := look.Point{150, 200}, look.Point{150, 120}, look.Point{150, 170}
	body := &look.Puppet{Bones: map[string]look.Bone{
		"hips": {}, "wrist": {On: "hips", At: wrist}, "hand": {On: "wrist", At: palm, Closed: &fist},
	}}
	caster := &actor{puppet: body, x: 300, pose: look.Turns{Open: true, By: map[string]float64{"wrist": 90}}}
	target := &actor{puppet: body, x: 800}
	a := &app{}
	a.kit = &kit{bones: map[string]look.Place{}}
	e := look.Effect{From: "hand", Goes: true}
	a.sendBetween(e, caster, target, look.Tall, look.Tall)
	e.Tied = true
	a.sendBetween(e, caster, target, look.Tall, look.Tall)
	a.prefs.Still = true
	a.sendBetween(e, caster, target, look.Tall, look.Tall)
	bolt, tether, still := a.flares[0], a.flares[1], a.flares[2]
	check.FatalIf(t, bolt.path != nil || tether.path == nil || still.path != nil, "only the moving tether should follow")
	caster.pose.Open, caster.lunge, target.x = false, -10, 600
	from, to := tether.path.ends(e, a.kit.bones)
	check.ErrorIf(t, bolt.from != (look.Point{380, floor - 150}) || bolt.to[0] != 800, "bolt moved: %v to %v", bolt.from, bolt.to)
	check.ErrorIf(t, from != (look.Point{320, floor - 150}) || to[0] != 600, "detached tether: %v to %v", from, to)
}

// Unjointed creatures can use the same spell. Ground spells stay level even
// when one actor towers over the other and the direction is reversed.
func TestSpellsWithoutACastingJoint(t *testing.T) {
	body := &look.Puppet{Parts: []look.Part{{Bone: "head", Y: 40}}}
	caster, target := &actor{puppet: body, x: 900}, &actor{puppet: body, x: 300}
	path := spellPath{caster, target, foeTall, youTall}
	start, end := path.ends(look.Effect{From: "missing"}, nil)
	check.ErrorIf(t, start != caster.chest(foeTall) || end != target.chest(youTall), "missing fallback: %v to %v", start, end)
	start, end = path.ends(look.Effect{Low: true}, nil)
	check.ErrorIf(t, start[1] != end[1] || end[1] < floor || start[0] <= end[0], "wrong ground path: %v to %v", start, end)
}
