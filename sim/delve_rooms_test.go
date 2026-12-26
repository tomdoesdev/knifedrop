package sim

import (
	"slices"
	"testing"
)

// Exact placement fixtures keep their original floor vocabulary.
func TestWhatAFloorHas(t *testing.T) {
	rats, ogre := placed("rats"), placed("ogre")
	pack := &DelveCard{ID: "rats", Level: 1, Size: 1, Pile: []*DelveCard{placed("rats")}}
	king, air, chest := placed("bone_king"), placed("thin_air"), placed("chest")
	for _, tc := range []struct {
		floor []*DelveCard
		want  []AskID
	}{
		{[]*DelveCard{nil, nil, nil}, []AskID{"gap"}},
		{[]*DelveCard{rats, nil, ogre}, []AskID{"gap", "first"}},
		{[]*DelveCard{rats, ogre, nil}, []AskID{"gap", "company", "first"}},
		{[]*DelveCard{rats, ogre, king}, []AskID{"full", "company", "first"}},
		{[]*DelveCard{nil, pack, nil}, []AskID{"gap", "company"}},
		{[]*DelveCard{pack, nil, rats}, []AskID{"gap", "first"}},
		{[]*DelveCard{air, chest, king}, []AskID{"full", "one", "terrain", "prize", "mixed"}},
		{[]*DelveCard{king, air, ogre}, []AskID{"full", "terrain", "first"}},
	} {
		if got := metOn(tc.floor); !slices.Equal(got, tc.want) {
			t.Errorf("%v has %v, want %v", names(tc.floor), got, tc.want)
		}
	}
}

func metOn(floor []*DelveCard) []AskID {
	var met []AskID
	for _, k := range Asks() {
		if k.metBy(floor, 0) {
			met = append(met, k.ID)
		}
	}
	return met
}

func names(cards []*DelveCard) []string {
	var all []string
	for _, c := range cards {
		if c == nil {
			all = append(all, "nothing")
			continue
		}
		all = append(all, c.Name())
	}
	return all
}

// Every room does something for each floor, or there'd be no reason to do what it asks.
func TestEveryRoomAsks(t *testing.T) {
	for _, k := range Stops() {
		if !k.asks() {
			t.Errorf("nothing's asked on the way to a %s", k.Name)
		}
	}
	for _, plan := range Delves() {
		if plan.Keeper.Kind().room.onUnmet == nil {
			t.Errorf("nothing makes %s worse", plan.Name)
		}
	}
}
