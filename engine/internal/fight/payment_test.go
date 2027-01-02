package fight

import (
	"testing"

	core "knifedrop/content"
)

func TestSocketAssignments(t *testing.T) {
	p := &core.Pack{Dice: map[string]core.Die{"d": {Faces: []int{1, 2, 3, 4, 5, 6}}}}
	kind := die{Copy: copyID{Key: "d"}}
	for _, tc := range []struct {
		cost string
		a, b int
		ok   bool
	}{
		{"odd and odd", 1, 3, true}, {"even and even", 2, 4, true}, {"odd and odd", 2, 3, false},
		{"5 and 5", 5, 5, true}, {"5 and 5", 5, 4, false}, {"any and 5", 5, 1, true},
		{"2-4 and even", 4, 2, true}, {"mark:ember and 4", 4, 4, true},
		{"match:2", 4, 4, true}, {"match:2", 4, 5, false},
	} {
		cost, ok := core.ParseCost(tc.cost)
		paid := []result{{ID: 1, Die: kind, Face: tc.a}, {ID: 2, Die: kind, Face: tc.b, Cover: "ember"}}
		if !ok || cost.Pays(shown(paid, p)) != tc.ok {
			t.Errorf("wrong payment for %+v", tc)
		}
		choose(paid[:1], 2, nil, func([]result) { t.Fatal("reused a die") })
	}
}
