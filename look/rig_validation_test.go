package look

import (
	"math"
	"testing"
)

// Validate authoring errors at load time without trying to animate invalid rigs.
func TestInvalidPuppetStructure(t *testing.T) {
	for name, p := range map[string]Puppet{
		"cycle":      {Scale: 1, Bones: map[string]Bone{"arm": {On: "shoulder"}, "shoulder": {On: "arm"}}},
		"missing":    {Scale: 1, Bones: map[string]Bone{"arm": {On: "shoulder"}}},
		"nonfinite":  {Scale: math.Inf(1)},
		"negative":   {Scale: -1},
		"zero scale": {Bones: map[string]Bone{"arm": {}}, Parts: []Part{{Bone: "arm", File: "arm"}}},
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
