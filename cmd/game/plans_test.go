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
	guard := engine.Plan{Sign: "shield", Rank: 2, Protection: 50}
	cry := engine.Enemy{Attack: true, Damage: 12, Parts: []engine.Plan{{Harm: true, Hits: []int{4, 4, 4}}, guard, {Sign: "star"}}}
	check.ErrorIf(t, hitsLabel(cry) != "4 × 3", "%q", hitsLabel(cry))
	check.ErrorIf(t, !reflect.DeepEqual(sidePlans(cry), []sign{{"shield", "2", aqua}, {"star", "", aqua}}), "%+v", sidePlans(cry))
	alone := engine.Enemy{Parts: []engine.Plan{guard}}
	check.ErrorIf(t, sidePlans(alone)[0].text != "Rank 2 · 50%", "%+v", sidePlans(alone))
	sap := engine.Plan{Sign: "hurt", Harm: true, Amount: 3}
	check.ErrorIf(t, sidePlans(engine.Enemy{Parts: []engine.Plan{sap, guard}})[0] != sign{"hurt", "3", red}, "what hurts you is red")
	check.ErrorIf(t, sidePlans(engine.Enemy{Attack: true, Parts: []engine.Plan{{Hits: []int{1}}, sap}})[0].tint == blood, "it can't be seen on the plate")
	uneven := engine.Enemy{Parts: []engine.Plan{{Hits: []int{4}}, {Hits: []int{9}}}}
	check.ErrorIf(t, hitsLabel(uneven) != "2 hits", "%q", hitsLabel(uneven))
}

// A move stays on the line while it happens, when it's due in 0 turns.
func TestMarkerWhileAMoveLands(t *testing.T) {
	a := &screens{}
	check.ErrorIf(t, a.timeline(engine.Enemy{Due: 0}) != a.timeline(engine.Enemy{Due: 1}), "the marker moved")
	check.ErrorIf(t, planLabel(engine.Enemy{Intent: "Cry"}) != "Cry · now", "%q", planLabel(engine.Enemy{Intent: "Cry"}))
}
