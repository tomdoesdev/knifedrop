package sim

import (
	"slices"
	"testing"
)

func TestTouches(t *testing.T) {
	line, board := Board{Wide: Places, Floors: 1}, Board{Wide: 3, Floors: 3}
	for _, c := range []struct {
		b    Board
		i    int
		want []int
	}{
		{line, 0, []int{1}},
		{line, 3, []int{2, 4}},
		{line, 6, []int{5}},
		{board, 0, []int{1, 3}},
		{board, 2, []int{1, 5}}, // the stairs lead to 3, but it doesn't touch it
		{board, 4, []int{3, 5, 1, 7}},
		{board, 8, []int{7, 5}},
	} {
		if got := c.b.touches(c.i); !slices.Equal(got, c.want) {
			t.Errorf("place %d of %+v touches %v, want %v", c.i, c.b, got, c.want)
		}
	}
}

// Only terrain and prizes matter to a card on another floor. An empty place could still
// have one.
func TestReach(t *testing.T) {
	d := &Delve{ID: "descent"}
	d.clearBoard()
	d.Row[1], d.Row[7] = &DelveCard{ID: "rats", Level: 1}, &DelveCard{ID: "thin_air", Level: 1}
	for id, want := range map[DelveCardID][]int{"ogre": {4, 6, 8}, "thin_air": {4, 6, 2, 8}} {
		if got := d.Reach(&DelveCard{ID: id, Level: 1}, 5); !slices.Equal(got, want) {
			t.Errorf("%s reaches %v, want %v", id, got, want)
		}
	}
}

// Every round, there are two monsters you have to find a place for, and a guard is one
// of them.
func TestTheDungeonAddsMonsters(t *testing.T) {
	guarded := 0
	for seed := range uint64(60) {
		r := startDelve(seed, "descent")
		mustDo(t, r, Command{Kind: TakePath, Num: 1})
		d := r.Delve
		added := slices.DeleteFunc(slices.Clone(d.Row), func(c *DelveCard) bool { return c == nil })
		if len(added) != 2 || len(d.Hand) != mostDrawn {
			t.Fatalf("seed %d: %d on the board, and %d in your hand", seed, len(added), len(d.Hand))
		}
		guarded += countWhere(added, func(c *DelveCard) bool { return c.Fixed })
	}
	if guarded == 0 || guarded == 60 {
		t.Errorf("%d of 60 rounds had a guard, so one of the two wasn't checked", guarded)
	}
}

// They were never yours, so you don't end up holding them if the Keeper interrupts you.
func TestTheKeeperTakesBackWhatTheDungeonAdded(t *testing.T) {
	start := DelveStart{ID: "descent", Exact: true, Row: []*DelveCard{{ID: "prize", Level: 1}, nil, {ID: "rats", Level: 1, Forced: true}, {ID: "ogre", Level: 1}}}
	r, _ := NewRun(1, RunSetup{Setup: Setup{Health: 50, Deck: StartingDeck()}, Delve: start})
	mustDo(t, r, Command{Kind: WalkOn})
	r.Threat = FullThreat
	r.delve(func(v *delver) { v.settle() })
	if h := r.Delve.Hand; !r.Delve.Door || len(h) != 1 || h[0].ID != "ogre" {
		t.Errorf("want only your Ogre back: %+v", h)
	}
}
