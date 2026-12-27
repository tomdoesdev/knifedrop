package sim

import (
	"slices"
	"testing"
)

func TestTouches(t *testing.T) {
	for i, want := range map[int][]int{
		0: {1, 3},
		2: {1, 5}, // the stairs lead to 3, but it doesn't touch it
		4: {3, 5, 1, 7},
		8: {7, 5},
	} {
		if got := board.touches(i); !slices.Equal(got, want) {
			t.Errorf("place %d touches %v, want %v", i, got, want)
		}
	}
}

// Only terrain and prizes matter to a card on another floor. An empty place could still
// have one.
func TestReach(t *testing.T) {
	d := &Delve{ID: Delves()[0].ID}
	d.clearBoard()
	d.Row[1], d.Row[7] = &DelveCard{ID: "rats", Level: 1}, &DelveCard{ID: "thin_air", Level: 1}
	for id, want := range map[DelveCardID][]int{"ogre": {4, 6, 8}, "thin_air": {4, 6, 2, 8}} {
		if got := d.Reach(&DelveCard{ID: id, Level: 1}, 5); !slices.Equal(got, want) {
			t.Errorf("%s reaches %v, want %v", id, got, want)
		}
	}
}

// Guards are outside the deal and cannot be replaced or paired.
func TestGuardsAreSeparate(t *testing.T) {
	for seed := range uint64(60) {
		r := startDelve(seed, Delves()[0].ID)
		mustDo(t, r, Command{Kind: TakePath, Num: 1})
		d := r.Delve
		if d.guarded() != (d.Stair.Guard != nil) || len(d.Row) != DefaultBoard.Places() || len(d.Hand) != StairHand {
			t.Fatalf("seed %d: inconsistent deal", seed)
		}
	}
}

// Nobody meets an Ogre before they've been noticed, apart from one that's guarding
// something.
func TestWhoTurnsUp(t *testing.T) {
	for _, seen := range []int{0, 1} {
		ogres := 0
		for seed := range uint64(40) {
			ogres += countWhere(firstBoard(t, seed, seen), func(c *DelveCard) bool { return c.ID == "ogre" && !c.Fixed })
		}
		if (ogres > 0) != (seen > 0) {
			t.Errorf("at threat level %d, there were %d Ogres in 40 boards", seen, ogres)
		}
	}
}

// firstBoard is every card you can see in the first round, at a level of threat.
func firstBoard(t *testing.T, seed uint64, seen int) []*DelveCard {
	t.Helper()
	r := startDelve(seed, Delves()[0].ID)
	r.Delve.Seen = seen
	mustDo(t, r, Command{Kind: TakePath, Num: 1})
	return r.Delve.Shown()
}

// Every hook works, however deep you are, and however much you've been noticed.
func TestEveryDungeonHook(t *testing.T) {
	for _, plan := range Delves() {
		for level := range plan.Levels {
			d := &Delve{ID: plan.ID, Level: level + 1}
			d.clearBoard()
			v := newDelver(&Person{Class: Adventurers()[0].Class}, d, 1)
			plan.onRound(v)
			plan.onNotice(v)
			plan.onWin(v, Victory{Danger: 3})
			if v.Memories == 0 || len(d.Found) == 0 || len(d.Deck) == 0 || d.next() == len(d.Row) {
				t.Errorf("%s, level %d: a hook did nothing: %+v", plan.ID, level+1, d)
			}
		}
	}
}

// They were never yours, so you don't end up holding them if the Keeper interrupts you.
func TestTheKeeperTakesBackWhatTheDungeonAdded(t *testing.T) {
	r := inARow(&DelveCard{ID: "chest", Level: 1}, nil, &DelveCard{ID: "rats", Level: 1, Forced: true}, &DelveCard{ID: "ogre", Level: 1})
	mustDo(t, r, Command{Kind: WalkOn})
	r.Threat = FullThreat
	r.delve(func(v *delver) { v.settle() })
	if h := r.Delve.Hand; !r.Delve.Door || len(h) != 1 || h[0].ID != "ogre" {
		t.Errorf("want only your Ogre back: %+v", h)
	}
}
