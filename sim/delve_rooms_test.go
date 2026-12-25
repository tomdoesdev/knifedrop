package sim

import (
	"math/rand/v2"
	"slices"
	"testing"
)

// Whatever a room asks for, there's a way to set it out that meets most of it, and a way to
// meet each part. This looks with its own luck, and sets the board out with real commands.
func TestRoomsAreFair(t *testing.T) {
	asked := map[AskID]bool{}
	for seed := range uint64(120) {
		r := startDelve(seed, Delves()[seed%uint64(len(Delves()))].ID)
		if seed%2 == 1 {
			r.delve((*delver).descend)
		}
		mustDo(t, r, Command{Kind: TakePath, Num: 1})
		checkFair(t, seed, r)
		for _, a := range r.Delve.Asks {
			asked[a.ID] = true
		}
	}
	if len(asked) != len(Asks()) {
		t.Errorf("only %d of the %d things to ask for came up", len(asked), len(Asks()))
	}
}

func checkFair(t *testing.T, seed uint64, r *Run) {
	t.Helper()
	d := r.Delve
	if len(d.Asks) != board.Floors {
		t.Fatalf("seed %d: %d floors ask for something", seed, len(d.Asks))
	}
	best, ever := bestBoard(d, rand.New(rand.NewPCG(seed, 77)))
	if len(ever) != board.Floors {
		t.Fatalf("seed %d: only floors %v could have what they ask for: %+v", seed, ever, d.Asks)
	}
	setOut(t, r, best)
	met := countWhere(d.Asked(), func(a Asked) bool { return a.Met })
	if met < fairAsks {
		t.Fatalf("seed %d: only %d met by %+v", seed, met, d.Asks)
	}
}

// bestBoard is the one that meets the most, and every floor that any of them met.
func bestBoard(d *Delve, luck *rand.Rand) (best []*DelveCard, ever []int) {
	most := -1
	for range 3000 {
		row := d.anyBoard(luck)
		met := floorsMet(row, d.Asks)
		ever = union(ever, met)
		if len(met) > most {
			best, most = row, len(met)
		}
	}
	return best, ever
}

// setOut makes the board look like this, one card at a time.
func setOut(t *testing.T, r *Run, row []*DelveCard) {
	t.Helper()
	_, loose := r.Delve.pickedUp()
	for _, c := range loose {
		mustDo(t, r, Command{Kind: TakeBack, Num: c.Num})
	}
	for i, c := range row {
		if c != nil && !c.Fixed {
			mustDo(t, r, Command{Kind: PlaceCard, Num: c.Num, Place: i + 1})
		}
	}
}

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

// However you move things around, the dungeon's monsters never change floors.
func TestMonstersKeepToTheirFloor(t *testing.T) {
	for seed := range uint64(60) {
		r := startDelve(seed, Delves()[0].ID)
		mustDo(t, r, Command{Kind: TakePath, Num: 1})
		luck := rand.New(rand.NewPCG(seed, 3))
		for range 60 {
			legal := slices.DeleteFunc(r.Delve.commands(), func(c Command) bool { return c.Kind >= WalkOn || r.Check(c) != nil })
			mustDo(t, r, pickOne(luck, legal))
			checkHomes(t, seed, r.Delve)
		}
	}
}

func checkHomes(t *testing.T, seed uint64, d *Delve) {
	t.Helper()
	for i, c := range d.Row {
		if c != nil && !c.belongs(i) {
			t.Fatalf("seed %d: %s is at %d, but belongs on floor %d", seed, c.ID, i+1, c.home())
		}
	}
}
