package main

import (
	"reflect"
	"testing"

	"knifedrop/engine"
	"knifedrop/internal/check"
)

// The marker shows the whole move: one total, how it splits into hits, and a
// symbol for everything else.
func TestMarkerShowsEveryPart(t *testing.T) {
	guard := engine.MovePart{Sign: "shield", Rank: 2, Protection: 50}
	cry := engine.Enemy{Attack: true, Damage: 12, Parts: []engine.MovePart{{Harm: true, Hits: []int{4, 4, 4}}, guard, {Sign: "star"}}}
	check.ErrorIf(t, hitsLabel(cry) != "4 × 3", "%q", hitsLabel(cry))
	check.ErrorIf(t, !reflect.DeepEqual(sideParts(cry), []sign{{"shield", "2", aqua}, {"star", "", aqua}}), "%+v", sideParts(cry))
	alone := engine.Enemy{Parts: []engine.MovePart{guard}}
	check.ErrorIf(t, sideParts(alone)[0].text != "Rank 2 · 50%", "%+v", sideParts(alone))
	sap := engine.MovePart{Sign: "hurt", Harm: true, Amount: 3}
	check.ErrorIf(t, sideParts(engine.Enemy{Parts: []engine.MovePart{sap, guard}})[0] != sign{"hurt", "3", red}, "what hurts you is red")
	check.ErrorIf(t, sideParts(engine.Enemy{Attack: true, Parts: []engine.MovePart{{Hits: []int{1}}, sap}})[0].tint != red, "also next to an attack")
	vain := guard
	vain.Vain = "nobody is there now"
	check.ErrorIf(t, sideParts(engine.Enemy{Parts: []engine.MovePart{vain}})[0].tint != fog, "a guard for nobody isn’t grey")
	uneven := engine.Enemy{Parts: []engine.MovePart{{Hits: []int{4}}, {Hits: []int{9}}}}
	check.ErrorIf(t, hitsLabel(uneven) != "2 hits", "%q", hitsLabel(uneven))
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
