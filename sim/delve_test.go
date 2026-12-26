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
	r, _ := NewRun(seed, RunSetup{Setup: Setup{Adventurer: Adventurers()[0].ID, Health: StartingHealth, Deck: StartingDeck()}, Delve: DelveStart{ID: id}})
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
	if outcomes[Won] == 0 || outcomes[Lost] == 0 || levels < 2 {
		t.Errorf("not every ending came up: %v, reaching level %d", outcomes, levels)
	}
}

// delveAtRandom is how a run went, and the deepest level it got to.
func delveAtRandom(t *testing.T, seed uint64) (outcome Outcome, level int) {
	t.Helper()
	r := startDelve(seed, Delves()[seed%uint64(len(Delves()))].ID)
	r.Health = 4 // or the board alone would hardly ever kill you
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
		Setup: Setup{Health: StartingHealth, Deck: StartingDeck()},
		Delve: DelveStart{ID: "crown", Exact: true, Row: row},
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

// What you're told is ahead is what happens, apart from the fights themselves.
// Looking doesn't change anything either.
func TestAheadIsRight(t *testing.T) {
	checked := 0
	for seed := range uint64(400) {
		if checkAhead(t, seed) {
			checked++
		}
	}
	if checked < 200 {
		t.Errorf("only %d boards were checked", checked)
	}
}

// checkAhead returns false if you didn't get to the end of the board, or you're judged on
// how you fought, which nobody can know ahead of time.
func checkAhead(t *testing.T, seed uint64) bool {
	t.Helper()
	r := startDelve(seed, Delves()[seed%uint64(len(Delves()))].ID)
	mustDo(t, r, Command{Kind: TakePath, Num: 1})
	setOutAtRandom(t, r, rand.New(rand.NewPCG(seed, 5)))
	rolled := r.Delve.Rolled
	a := r.Ahead()
	if r.Delve.Rolled != rolled || r.Delve.Phase != Placing {
		t.Fatal("looking ahead changed something")
	}
	before := r.standing()
	fights := walkTheRow(t, seed, r, a)
	if r.Outcome != Ongoing || len(a.Judged) > 0 {
		return false
	}
	r.delve(func(v *delver) { v.collect(); v.payOwed() })
	got := r.standing()
	for i := range got {
		got[i] -= before[i]
	}
	if want := [5]int{a.Health, a.Threat, a.Strain, a.Items, a.Experience}; got != want || fights != len(a.Clashes) {
		t.Fatalf("seed %d: health, threat, Strain, items, and experience were %v with %d fights, not %v with %d", seed, got, fights, want, len(a.Clashes))
	}
	return true
}

// standing is the health, threat, Strain, items, and experience you have.
func (r *Run) standing() [5]int {
	found := countWhere(r.Delve.Found, func(f Found) bool { return f.Cards[0].Kind().Item() })
	return [5]int{r.Health, r.Threat, countOf(Strain, r.Added), found, r.Memories*ExperienceFor + r.Experience}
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

func setOutAtRandom(t *testing.T, r *Run, luck *rand.Rand) {
	t.Helper()
	for range 40 {
		legal := slices.DeleteFunc(r.Delve.commands(), func(c Command) bool { return c.Kind != PlaceCard || r.Check(c) != nil })
		if len(legal) == 0 {
			break
		}
		mustDo(t, r, pickOne(luck, legal))
	}
	putBackForced(t, r)
}

// putBackForced finds a place for anything the dungeon put there, so that you can walk.
func putBackForced(t *testing.T, r *Run) {
	t.Helper()
	d := r.Delve
	for d.leavesOut() {
		c, _ := find(d.Hand, func(c *DelveCard) bool { return c.Forced })
		at, found := find(board.onFloor(c.Floor-1), func(i int) bool { return d.Row[i] == nil || !d.Row[i].Fixed && !d.Row[i].Forced })
		if !found {
			t.Fatalf("there's no room for the %s", c.ID)
		}
		mustDo(t, r, Command{Kind: PlaceCard, Num: c.Num, Place: at + 1})
	}
}

// walkTheRow goes as far as you can in the first round, and counts the fights.
// Each has to be the one you were told about.
func walkTheRow(t *testing.T, seed uint64, r *Run, a Ahead) (fights int) {
	t.Helper()
	for r.Outcome == Ongoing && r.Delve.Round == 1 && r.Delve.next() < len(r.Delve.Row) {
		walkShort(t, r)
		if r.Between() || r.Outcome != Ongoing {
			continue
		}
		if got, want := (Clash{Enemies: r.Fight.Enemies}).Names(), a.Clashes[fights].Names(); got != want {
			t.Fatalf("seed %d: fought %s, not %s", seed, got, want)
		}
		fights++
		r.winFight()
	}
	return fights
}

// walkShort walks on, but stops at the last card instead of leaving the board, so you can see
// what crossing it did.
func walkShort(t *testing.T, r *Run) {
	t.Helper()
	d := r.Delve
	if slices.ContainsFunc(d.Row[d.At+1:], func(c *DelveCard) bool { return c != nil && c.Kind().fights() }) {
		mustDo(t, r, Command{Kind: WalkOn})
		return
	}
	if d.Phase == Placing {
		d.setOff()
	}
	r.delve((*delver).nextPlace)
}

// Beating the Keeper wins, however early it is.
func TestBeatingTheKeeper(t *testing.T) {
	for _, plan := range Delves() {
		beatTheKeeper(t, plan.ID)
	}
}

func beatTheKeeper(t *testing.T, id string) {
	t.Helper()
	r, _ := NewRun(1, RunSetup{Setup: Setup{Health: 50, Deck: StartingDeck(), Threat: 99}, Delve: DelveStart{ID: id, Exact: true, Hand: []*DelveCard{{ID: "chest", Level: 1}, {ID: "hound", Level: 1}}}})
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
		if k.Kind == Monsters {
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

// You see how big a group is before you do anything with it, and it isn't always the same.
func TestGroupsComeInSizes(t *testing.T) {
	sizes := map[int]bool{}
	for seed := range uint64(30) {
		r := startDelve(seed, Delves()[0].ID)
		mustDo(t, r, Command{Kind: TakePath, Num: 1})
		monsters := slices.DeleteFunc(r.Delve.Shown(), func(c *DelveCard) bool { return c.Kind().Kind != Monsters })
		for _, c := range monsters {
			sizes[c.Size] = true
		}
	}
	if len(sizes) != mostDealt || sizes[0] {
		t.Errorf("got groups of %v, want 1 to %d", sizes, mostDealt)
	}
}
