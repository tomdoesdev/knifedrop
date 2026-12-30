package main

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"knifedrop/internal/check"
	"knifedrop/session"
	"knifedrop/sim"
)

// fighting starts a fight with some cards in your hand.
func fighting(t *testing.T, setup string) *app {
	t.Helper()
	return scriptedFight(t, `"draw":["debug_block","debug_block","debug_block","debug_block","debug_block","debug_block"],`+setup)
}

// Some controls depend on the exact variants left in the draw pile.
func scriptedFight(t *testing.T, setup string) *app {
	t.Helper()
	a := newTestApp(t)
	line := fmt.Sprintf(`{"setup":{"seed":1,%s}}`, setup)
	s, err := session.Replay(a.catalog, a.dir, "a fight", strings.NewReader(line))
	check.NoError(t, err)
	a.enter(s)
	a.keepsHand()
	t.Cleanup(func() {
		if err := a.close(); err != nil {
			t.Error(err)
		}
	})
	return a
}

// watched is what you saw of one card.
type watched struct {
	clips []string // each time you started one
	near  float64  // the closest the camera got
	took  float64  // how long, in milliseconds that don't slow down
}

func (a *app) watch(t *testing.T, line string) watched {
	t.Helper()
	const frame, most = 1000.0 / 60, 60 * 10
	if err := a.line(line, false); err != nil || a.trouble != "" {
		t.Fatal(err, a.trouble)
	}
	var w watched
	was := a.you().since
	for range most {
		if a.next == nil {
			return w
		}
		a.dt = a.camera.passes(frame)
		a.now += a.dt
		a.rolling()
		a.move()
		was = w.see(a, was)
		w.took += frame
	}
	t.Fatal("it's still being shown ten seconds later")
	return w
}

// see notices a new clip, and says when the latest one started.
func (w *watched) see(a *app, was float64) float64 {
	w.near = max(w.near, a.camera.near)
	you := a.you()
	if you.clip != "" && you.since != was {
		w.clips = append(w.clips, you.clip)
		return you.since
	}
	return was
}

func TestEachBlowIsASwing(t *testing.T) {
	for name, c := range map[string]struct {
		setup, play string
		want        []string
	}{
		"three blows":     {`"hand":["debug_three_hits"],"enemies":[{"id":"ogre","at":"r1"}]`, `{"play":"debug_three_hits"}`, []string{"jab", "cross", "hook"}},
		"one blow":        {`"hand":["debug_chain_hit"],"enemies":[{"id":"ogre","at":"r1"}]`, `{"play":"debug_chain_hit"}`, []string{"jab"}},
		"a sweep":         {`"hand":["debug_sweep"],"enemies":[{"id":"ogre","at":"r1"},{"id":"ogre","at":"r2"}]`, `{"play":"debug_sweep","at":"r1"}`, []string{"kick"}},
		"not an attack":   {`"hand":["debug_block"],"enemies":[{"id":"ogre","at":"r1"}]`, `{"play":"debug_block"}`, []string{"block"}},
		"the second ends": {`"hand":["debug_three_hits"],"enemies":[{"id":"rat","at":"r1","health":2},{"id":"ogre","at":"r3"}]`, `{"play":"debug_three_hits","at":"r1"}`, []string{"jab", "rising_fist"}},
	} {
		t.Run(name, func(t *testing.T) {
			if got := fighting(t, c.setup).watch(t, c.play).clips; !slices.Equal(got, c.want) {
				t.Errorf("you did %q, and it should be %q", got, c.want)
			}
		})
	}
}

// A partial dodge has two player reactions, but the attacker winds up once.
func TestPartialDodgeHasOneSwing(t *testing.T) {
	a := fighting(t, `"hand":["debug_hit"],"exertion":8,"auras":{"debug_fleet_footed":1},"enemies":[{"id":"debug_giant_rat","at":"r1","step":1}]`)
	a.cues = nil
	clips := a.watch(t, `{"end":true}`).clips
	check.ErrorIf(t, !slices.Equal(clips, []string{"dodge", "hurt"}), "played %q", clips)
	want := []cue{{"end"}, {"discard"}, {"swing"}, {"dodge"}, {"hurt"}, {"turn"}}
	check.ErrorIf(t, !slices.EqualFunc(a.cues, want, slices.Equal[cue]), "heard %q, want %q", a.cues, want)
}

const twoLeft = `"hand":["debug_hit"],"enemies":[{"id":"rat","at":"r1","health":%d},{"id":"ogre","at":"r3"}]`

// punching is a fight of its own, so that each of them starts from the same place.
func punching(t *testing.T, name, setup string, still bool) (w watched, after camera) {
	t.Helper()
	t.Run(name, func(t *testing.T) {
		a := fighting(t, setup)
		a.prefs.Still = still
		w = a.watch(t, `{"play":"debug_hit","at":"r1"}`)
		after = a.camera
	})
	return w, after
}

// mostTime is 3 seconds, without the pause that a run has at the end of a fight.
const mostTime = 3000 - 620

// quick checks that a finisher comes in close, and then goes back without holding you up.
// near is how close it has to get, and longer is the most time that can take.
func quick(t *testing.T, setup string, near, longer float64) {
	t.Helper()
	kill, after := punching(t, "filmed", setup, false)
	plain, _ := punching(t, "less movement", setup, true)
	check.ErrorIf(t, kill.near < near || kill.took > plain.took+longer, "it got %.2f closer, and took %.0f instead of %.0f", kill.near, kill.took, plain.took)
	check.ErrorIf(t, kill.took > mostTime, "it took %.0f, and it can't be more than %d", kill.took, mostTime)
	check.ErrorIf(t, after.on != nil || after.near > .05, "it's over, and the camera's still %.2f closer", after.near)
	check.ErrorIf(t, plain.near != 0 || !slices.Contains(plain.clips, "haymaker"), "with less movement, it got %.2f closer, and you did %q", plain.near, plain.clips)
}

func TestFinishersAreQuick(t *testing.T) {
	quick(t, fmt.Sprintf(twoLeft, 1), .2, 550)
}

func TestTheLastFinisherIsCloser(t *testing.T) {
	quick(t, `"hand":["debug_hit"],"enemies":[{"id":"rat","at":"r1","health":1}]`, .4, 900)
}

// This is the longest there is: two blows, and then the last kill.
func TestAFlurryIsQuickToo(t *testing.T) {
	a := fighting(t, `"hand":["debug_three_hits"],"enemies":[{"id":"rat","at":"r1","health":3}]`)
	if w := a.watch(t, `{"play":"debug_three_hits"}`); w.took > mostTime || w.near < .4 {
		t.Errorf("it took %.0f, and got %.2f closer", w.took, w.near)
	}
}

func TestNobodyDyingIsNotAFinisher(t *testing.T) {
	if blow, _ := punching(t, "a blow", fmt.Sprintf(twoLeft, 40), false); blow.near != 0 {
		t.Errorf("it got %.2f closer, and nobody died", blow.near)
	}
}

func TestSkippingPutsTheCameraBack(t *testing.T) {
	a := fighting(t, fmt.Sprintf(twoLeft, 1))
	check.NoError(t, a.line(`{"play":"debug_hit","at":"r1"}`, true))
	check.ErrorIf(t, a.camera != (camera{}), "it's still %+v", a.camera)
}

// The finisher starts at wind-up, even if an aura reacts before EnemyDied.
func TestFinisherSurvivesAnInterveningReaction(t *testing.T) {
	a := fighting(t, `"hand":["debug_hit"],"enemies":[{"id":"debug_rat","at":"r1"}]`)
	foe, held := a.view.Enemies[0], a.view.Hand[0]
	card := sim.Card{ID: held.ID, Num: held.Num}
	line := a.planEvents([]sim.Event{
		{Kind: sim.CardPlayed, Card: card, Target: foe.At, Play: &sim.PlayResult{Aim: foe.Num, Defeated: map[int][]sim.Subject{1: {foe.Num}}}},
		{Kind: sim.EnemyHurt, Who: foe.Num, Card: card, Swing: 1, Lethal: true, Amount: foe.Health},
		{Kind: sim.AuraEnded, Who: foe.Num, Aura: "debug_haloed"},
		{Kind: sim.EnemyDied, Who: foe.Num},
	})
	check.ErrorIf(t, a.camera.on != nil || len(a.view.Hand) != 1, "planning changed the stage")
	line.advance(0)
	check.ErrorIf(t, a.camera.on != a.people[foe.Num], "the camera missed the lethal hit")
}

// keepsHand is happy with your first hand, for a test about what comes after.
func (a *app) keepsHand() {
	if fight, ok := a.scene.(*combatScene); ok {
		fight.kept = true
	}
}
