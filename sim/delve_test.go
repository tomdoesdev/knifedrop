package sim

import (
	"math/rand/v2"
	"slices"
	"testing"
)

// Every deck has to have enough of all three parts of a fight, or there's nothing to build.
func TestEveryDeckHasAllThreeParts(t *testing.T) {
	for _, plan := range Delves() {
		for i, level := range plan.Levels {
			if got := kindsIn(level.Deck); got[Monsters] < 5 || got[Terrain] < 4 || got[Prize] < 4 {
				t.Errorf("%s, level %d: only %v", plan.ID, i+1, got)
			}
		}
	}
}

func kindsIn(deck []DelveCardID) map[DelveKind]int {
	got := map[DelveKind]int{}
	for _, id := range deck {
		got[id.Kind().Kind]++
	}
	return got
}

func startDelve(seed uint64, id string) *Run {
	r, _ := NewRun(seed, RunSetup{Setup: Setup{Adventurer: Adventurers()[0].ID, Health: StartingHealth, Deck: testDeck()}, Delve: DelveStart{ID: id}})
	return r
}

// everyCard is the number of every card there is, wherever it's got to.
func (d *Delve) everyCard() []int {
	var all []int
	for _, c := range slices.Concat(d.Shown(), d.Deck) {
		all = append(all, c.Num)
		if c.Level < 1 || c.Level > TopLevel {
			panic("a broken card")
		}
	}
	slices.Sort(all)
	return all
}

// Playing at random never breaks anything: cards are never lost or copied while
// you set out the board, you're never stuck, and runs end.
func TestDelvesAtRandom(t *testing.T) {
	outcomes, levels := map[Outcome]int{}, 0
	for seed := range uint64(150) {
		outcome, level := delveAtRandom(t, seed)
		outcomes[outcome]++
		levels = max(levels, level)
	}
	if outcomes[Won] == 0 || outcomes[Lost] != 0 || levels < 2 {
		t.Errorf("guaranteed combat victories should reach the Keeper: %v, reaching level %d", outcomes, levels)
	}
}

// delveAtRandom is how a run went, and the deepest level it got to.
func delveAtRandom(t *testing.T, seed uint64) (outcome Outcome, level int) {
	t.Helper()
	r := startDelve(seed, Delves()[seed%uint64(len(Delves()))].ID)
	r.Health = 4 // low health must not block planning
	luck := rand.New(rand.NewPCG(seed, 9))
	for turn := 0; r.Outcome == Ongoing; turn++ {
		if turn > 3000 {
			t.Fatalf("seed %d never ends: %+v", seed, r.Delve)
		}
		if r.Between() {
			moveAtRandom(t, seed, r, luck)
			level = max(level, r.Delve.Level)
			continue
		}
		checkCrowd(t, seed, r.Fight)
		r.winFight()
	}
	return r.Outcome, level
}

func checkCrowd(t *testing.T, seed uint64, f *Fight) {
	t.Helper()
	if n := len(f.Enemies); n == 0 || n > mostRanked {
		t.Fatalf("seed %d: a fight with %d enemies", seed, n)
	}
}

// The first two bands alone can fill the fight. A follower gets in first, but the
// Keeper and both escorts must still arrive.
func TestCrowdedKeeper(t *testing.T) {
	row := []*DelveCard{nil, nil, nil, nil, nil, nil,
		{ID: "rats", Size: 3}, {ID: "skeletons", Size: 2}, {ID: "bone_king", Level: 3, Fixed: true},
	}
	r, _ := NewRun(1, RunSetup{
		Setup: Setup{Health: StartingHealth, Deck: testDeck()},
		Delve: DelveStart{ID: "debug_dungeon", Exact: true, Row: row},
	})
	r.Delve.Following = []EnemyID{"skeleton"}
	mustDo(t, r, Command{Kind: WalkOn})

	want := []EnemyID{"skeleton", "rat", "rat", "giant_rat", "rat", "plague_rat", "bone_king", "skeleton_warrior", "archer"}
	if len(r.Fight.Enemies) != len(want) {
		t.Fatalf("got %d enemies, want %d", len(r.Fight.Enemies), len(want))
	}
	for i, e := range r.Fight.Enemies {
		if e.ID != want[i] {
			t.Errorf("enemy %d is %s, want %s", i, e.ID, want[i])
		}

	}
	if r.Fight.Enemies[6].At.Waiting() {
		t.Error("the Keeper must start in an active rank")
	}
}

func moveAtRandom(t *testing.T, seed uint64, r *Run, luck *rand.Rand) {
	t.Helper()
	legal := slices.DeleteFunc(r.Delve.commands(), func(c Command) bool { return r.Check(c) != nil })
	if len(legal) == 0 {
		t.Fatalf("seed %d is stuck in %s", seed, r.Delve.Phase)
	}
	c := pickOne(luck, legal)
	if luck.IntN(12) == 0 && r.Check(Command{Kind: WalkOn}) == nil {
		c = Command{Kind: WalkOn}
	}
	before := r.Delve.everyCard()
	mustDo(t, r, c)
	if after := r.Delve.everyCard(); c.Kind < WalkOn && !slices.Equal(before, after) {
		t.Fatalf("seed %d: %+v turned %v into %v", seed, c, before, after)
	}
}

// The assumed-victory forecast must match each opening without consuming
// a single roll, even for a mix of swaps and forced picks.
func TestAheadIsRight(t *testing.T) {
	for seed := range uint64(100) {
		r := startDelve(seed, Delves()[0].ID)
		mustDo(t, r, Command{Kind: TakePath, Num: 1})
		luck := rand.New(rand.NewPCG(seed, 5))
		for range r.Delve.Stair.Shape.Floors {
			choices := slices.DeleteFunc(r.Legal(), func(c Command) bool { return c.Kind < SelectSlot || c.Kind > ForceSlot })
			mustDo(t, r, pickOne(luck, choices))
		}
		checkJourney(t, r)
	}
}

func checkJourney(t *testing.T, r *Run) {
	t.Helper()
	before := stateOf(r)
	a := r.Ahead()
	if stateOf(r) != before {
		t.Fatal("preview changed the run")
	}
	mustDo(t, r, Command{Kind: CommitLine})
	fights := 0
	for r.Delve.At+1 < len(r.Delve.Row) || !r.Between() {
		fights += checkStep(t, r, a, fights)
	}
	if fights != len(a.Clashes) || r.Threat != a.Threat {
		t.Fatalf("predicted %d fights, %d threat, got %d and %d", len(a.Clashes), a.Threat, fights, r.Threat)
	}
}

func checkStep(t *testing.T, r *Run, a Ahead, fights int) int {
	if !r.Between() {
		if got := (Clash{Enemies: r.Fight.Enemies}).Names(); got != a.Clashes[fights].Names() {
			t.Fatalf("fight %d: got %s, wanted %s", fights, got, a.Clashes[fights].Names())
		}
		r.winFight()
		return 1
	} else if r.Delve.Phase == Choosing {
		mustDo(t, r, Command{Kind: PickCard})
	} else {
		mustDo(t, r, Command{Kind: WalkOn})
	}
	return 0
}

// What a trap puts in your deck is only there for the fight.
func TestGroundCardsDoNotStay(t *testing.T) {
	r := inARow(placed("rats"), placed("spike_trap"))
	before := r.Deck()
	mustDo(t, r, Command{Kind: WalkOn})
	from := func(e DeckEntry) bool { return e.From == AuraID("on_spikes").Kind().Name }
	if n := countWhere(r.Deck(), from); n != 2 {
		t.Errorf("want Spikes and a Spike Pit in your deck: %+v", r.Deck())
	}
	r.winFight()
	if after := r.Deck(); !slices.Equal(after, before) {
		t.Errorf("after the fight, your deck is %+v, not %+v", after, before)
	}
}

// Beating the Keeper wins, however early it is.
func TestBeatingTheKeeper(t *testing.T) {
	for _, plan := range Delves() {
		beatTheKeeper(t, plan.ID)
	}
}

func beatTheKeeper(t *testing.T, id string) {
	t.Helper()
	r, _ := NewRun(1, RunSetup{Setup: Setup{Health: 50, Deck: testDeck(), Threat: 99}, Delve: DelveStart{ID: id, Exact: true, Hand: []*DelveCard{{ID: "chest", Level: 1}, {ID: "hound", Level: 1}}}})
	for r.Between() || !r.Delve.Row[r.Delve.At].Kind().matches("keeper") {
		if !r.Between() { // someone the dungeon added
			r.winFight()
			continue
		}
		mustDo(t, r, Command{Kind: WalkOn})
	}
	if !r.Delve.Door || len(r.Fight.Enemies) != smallest+1 {
		t.Fatalf("%s: the Keeper should be here, with one more: %+v", id, r.Fight.Enemies)
	}
	r.winFight()
	if r.Outcome != Won {
		t.Errorf("%s: beating the Keeper gives %s", id, r.Outcome)
	}
}

func TestEveryDelveCardHasText(t *testing.T) {
	for id := range loaded.delveCards {
		for level := 1; level <= TopLevel; level++ {
			if c := (&DelveCard{ID: id, Level: level}); c.Text() == "" {
				t.Errorf("%s says nothing", id)
			}
		}
	}
}

// hold is what a card costs to keep once it's been through a round at some threat.
func hold(c *DelveCard, seen int) int {
	v := newDelver(&Person{}, &Delve{Alert: seen}, 1)
	v.rouse(c)
	v.rouse(c) // it only counts once
	return HoldCost(c)
}

// Threat makes monsters worse, but never costs you more for holding them. You only pay
// for the levels they gained while you did.
func TestRousing(t *testing.T) {
	for _, c := range []struct{ level, size, seen, wantLevel, wantSize, wantCost int }{
		{1, 1, 0, 1, 1, 2},
		{1, 1, 1, 1, 1, 2},
		{1, 2, 2, 2, 2, 2},
		{2, 1, 2, 2, 1, 4},
		{2, 1, 3, 2, 2, 4},
		{1, 3, 4, 3, TopSize, 2},
	} {
		card := &DelveCard{ID: "skeletons", Level: c.level, Size: c.size}
		cost := hold(card, c.seen)
		if card.Level != c.wantLevel || card.Size != c.wantSize || cost != c.wantCost {
			t.Errorf("%+v: got level %d, size %d, and %d threat", c, card.Level, card.Size, cost)
		}
	}
}

// However it's drawn, a card of monsters is always a proper fight, with more than one kind of
// enemy in it. Each kind of card has several bands to meet.
func TestEveryBandIsMixed(t *testing.T) {
	for _, k := range DelveCards() {
		if k.Kind == Monsters && !k.debug && k.Classes == nil { // an elite is always the same
			checkBands(t, k)
		}
	}
}

func checkBands(t *testing.T, k DelveCardKind) {
	t.Helper()
	if len(k.Bands) < 3 {
		t.Errorf("%s only has %d bands", k.ID, len(k.Bands))
	}
	for _, band := range k.Bands {
		few := (&DelveCard{ID: k.ID, Level: 1, Size: 1, Band: band}).Who()
		if len(few) != smallest || len(union(nil, few)) < 2 {
			t.Errorf("%s: %v isn't much of a fight", k.ID, few)
		}
	}
}

// A stronger alert changes tactics without expanding a solo into a crowd.
func TestStairTeams(t *testing.T) {
	for _, k := range DelveCards() {
		if k.Kind == Monsters && !k.debug && (len(k.Teams) < 2 || slices.Equal(k.Teams[0], k.Teams[len(k.Teams)-1])) {
			t.Errorf("%s needs distinct alert teams", k.Name)
		}
	}
}
