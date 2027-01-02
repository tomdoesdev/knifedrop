package main

import (
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"

	"knifedrop/engine"
	"knifedrop/internal/check"
)

// The marker shows the whole move: one total, how it splits into hits, and a
// symbol for everything else.
func TestMarkerShowsEveryPart(t *testing.T) {
	guard := engine.MovePart{Sign: "shield", Rank: 2, Protection: 50}
	cry := engine.Enemy{Attack: true, Damage: 12, Parts: []engine.MovePart{{Harm: true, Hits: []int{4, 4, 4}}, guard, {Sign: "star"}}}
	check.ErrorIf(t, hitsLabel(cry) != "4 × 3", "%q", hitsLabel(cry))
	check.ErrorIf(t, !reflect.DeepEqual(sideParts(cry), []sign{{"guard", "", aqua}, {"star", "", aqua}}), "%+v", sideParts(cry))
	alone := engine.Enemy{Parts: []engine.MovePart{guard}}
	check.ErrorIf(t, sideParts(alone)[0] != (sign{symbol: "guard", tint: aqua}), "%+v", sideParts(alone))
	sap := engine.MovePart{Sign: "hurt", Harm: true, Amount: 3}
	check.ErrorIf(t, sideParts(engine.Enemy{Parts: []engine.MovePart{sap, guard}})[0] != sign{"hurt", "3", red}, "what hurts you is red")
	check.ErrorIf(t, sideParts(engine.Enemy{Attack: true, Parts: []engine.MovePart{{Hits: []int{1}}, sap}})[0].tint != red, "also next to an attack")
	vain := guard
	vain.Vain = "nobody is there now"
	check.ErrorIf(t, sideParts(engine.Enemy{Parts: []engine.MovePart{vain}})[0].tint != fog, "a guard for nobody isn’t grey")
	uneven := engine.Enemy{Parts: []engine.MovePart{{Hits: []int{4}}, {Hits: []int{9}}}}
	check.ErrorIf(t, hitsLabel(uneven) != "2 hits", "%q", hitsLabel(uneven))
}

// Exercise the actual text passed to the renderer. The empty case must
// suppress both the forecast and any crossed-out comparison while aiming.
func TestIncomingMarker(t *testing.T) {
	a := sandboxGame(t)
	canvas := ebiten.NewImage(500, 300)
	defer canvas.Deallocate()
	p := pen{kit: a.kit, on: canvas, alpha: 1}
	for _, tc := range []struct {
		base int
		then engine.Forecast
		want []string
	}{
		{0, engine.Forecast{}, nil},
		{7, engine.Forecast{}, nil},
		{0, engine.Forecast{Incoming: 7}, []string{"7"}},
		{7, engine.Forecast{Incoming: 4}, []string{"4", "7"}},
		{0, engine.Forecast{Incoming: -2}, []string{"2"}},
		{7, engine.Forecast{Uncertain: true}, []string{"?"}},
		{7, engine.Forecast{Open: true}, []string{"?"}},
	} {
		a.kit.prints = recent[lettering, *printing]{}
		a.incoming(p, engine.Forecast{Incoming: tc.base}, tc.then)
		var got []string
		for _, key := range a.kit.prints.keys {
			got = append(got, key.text)
		}
		check.ErrorIf(t, !slices.Equal(got, tc.want), "from %d: got %q, want %q", tc.base, got, tc.want)
	}
}

// An enemy at full health still announces the authored healing amount.
// Hovering its marker must identify the source without relying on the name.
func TestHealingMarker(t *testing.T) {
	a := sceneGame(t, 1, `{enemies={{id="medic"}},add={
		enemies={medic={name="Medic",art="archer",hp=40,moves={"mend"}}},
		moves={mend={name="Mend",turns=2,parts={{op="heal",amount=19}}}}
	}}`)
	e := a.view.Combat.Foes[0]
	want := []sign{{"heal", "19", green}}
	check.ErrorIf(t, !slices.Equal(sideParts(e), want), "healing marker: %v", sideParts(e))
	a.foeAreas(a.view.Combat.Foes)
	a.in = input{x: a.people[e.ID].x, y: a.timeline(e)}
	check.ErrorIf(t, a.under().id != e.ID || !strings.Contains(engine.Intent(e), "Mend"), "marker lost hover details")
}

// A line stands out only while a living enemy's move is on it.
func TestLineWithAMove(t *testing.T) {
	a := &screens{}
	rows := a.countdownRows()
	lit := func(foes ...engine.Enemy) (on [4]float64) {
		a.view.Combat = &engine.Combat{Foes: foes}
		for i, y := range rows {
			on[i] = a.waiting(y)
		}
		return on
	}
	check.ErrorIf(t, lit(engine.Enemy{HP: 5, Due: 1, Intent: "Cut"}, engine.Enemy{HP: 5, Due: 3, Intent: "Cut"}) != [4]float64{1, 0, 1, 0}, "%v", lit())
	check.ErrorIf(t, lit(engine.Enemy{Due: 2, Intent: "Cut"}, engine.Enemy{HP: 5}) != [4]float64{}, "a dead enemy or one without a move still has a line")
	foe := engine.Enemy{ID: 4, HP: 5, Due: 2, Intent: "Cut"}
	a.current, a.now = engine.Event{Kind: "countdown", Source: 4}, 100
	on := lit(foe)
	check.ErrorIf(t, on[1] <= 0 || on[1] >= 1, "it jumped: %v", on)
}

// The same dots should brighten and dim smoothly as a marker moves.
func TestCountdownGuideTint(t *testing.T) {
	var a screens
	a.view.Combat = &engine.Combat{Foes: []engine.Enemy{{ID: 1, HP: 5, Due: 2, Intent: "Cut"}}}
	rows := a.countdownRows()
	dots, urgency := a.guideTints(rows)
	check.ErrorIf(t, urgency != .3 || dots[0] != faint(blood, .85*.3), "empty red row: %v", dots[0])
	check.ErrorIf(t, dots[1] != faint(white, .5) || dots[2] != faint(bone, .17), "future rows: %v", dots[1:])
	a.current, a.now = engine.Event{Kind: "countdown", Source: 1}, 100
	mid, _ := a.guideTints(rows)
	check.ErrorIf(t, mid[1].A <= dots[2].A || mid[1].A >= dots[1].A, "no fade: %v", mid[1])
	a.view.Combat.Foes[0].Due, a.now = 1, 205
	dots, urgency = a.guideTints(rows)
	check.ErrorIf(t, urgency != 1 || dots[0] != faint(blood, .85), "active red row: %v", dots[0])
}

// A move stays on the line while it happens, when it's due in 0 turns.
func TestMarkerWhileAMoveLands(t *testing.T) {
	a := &screens{}
	check.ErrorIf(t, a.timeline(engine.Enemy{Due: 0}) != a.timeline(engine.Enemy{Due: 1}), "the marker moved")
}

// Pointing at an enemy says when it changes its plan.
func TestTraitsShowPlans(t *testing.T) {
	out := traits(engine.Enemy{Effects: []string{"first"}, Plans: []string{"At 30% health or less, it changes its plan"}})
	check.ErrorIf(t, len(out) != 2 || out[1].text != "At 30% health or less, it changes its plan", "%+v", out)
}
