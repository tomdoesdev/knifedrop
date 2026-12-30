package look

import (
	"math"
	"testing"
)

// Validate authoring errors at load time without trying to animate invalid rigs.
func TestInvalidPuppetStructure(t *testing.T) {
	for name, p := range map[string]Puppet{
		"cycle":        {Scale: 1, Bones: map[string]Bone{"arm": {On: "shoulder"}, "shoulder": {On: "arm"}}},
		"missing":      {Scale: 1, Bones: map[string]Bone{"arm": {On: "shoulder"}}},
		"nonfinite":    {Scale: math.Inf(1)},
		"negative":     {Scale: -1},
		"zero scale":   {Bones: map[string]Bone{"arm": {}}, Parts: []Part{{Bone: "arm", File: "arm"}}},
		"unknown hand": {Scale: 1, Bones: map[string]Bone{"arm": {}}, Parts: []Part{{Bone: "arm", Hand: "opne"}}},
	} {
		if err := p.check(); err == nil {
			t.Errorf("%s accepted", name)
		}
	}
}

func TestSharedRigParent(t *testing.T) {
	p := Puppet{Scale: 1, Bones: map[string]Bone{"body": {}, "arm": {On: "body"}, "leg": {On: "body"}}}
	if err := p.check(); err != nil {
		t.Fatal(err)
	}
}

// The fingers switch at mid-gesture in both directions, including the return to idle.
func TestHandChangesDuringClip(t *testing.T) {
	p := Puppet{Moves: Moves{Poses: map[string]Turns{"reach": {Open: true}, "idle": {}}}}
	clip := Clip{{Pose: "reach", Takes: 100}, {Pose: "idle", Takes: 100}}
	for at, open := range map[float64]bool{49: false, 50: true, 149: true, 150: false, 200: false} {
		if p.At(clip, Turns{}, at).Open != open {
			t.Errorf("at %gms expected open=%v", at, open)
		}
	}
}
