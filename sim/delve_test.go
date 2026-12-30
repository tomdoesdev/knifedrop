package sim

import (
	"math/rand/v2"
	"slices"
	"testing"

	"knifedrop/internal/check"
)

// Validate the actual draw pool and all refills, including levels past
// the opening one and monsters that only appear at higher threat.
func TestStairDecks(t *testing.T) {
	cat := testCatalog()
	for _, plan := range cat.Delves() {
		for i, level := range plan.Levels {
			if err := cat.checkStairDeck(level.Deck); err != nil {
				t.Errorf("%s level %d: %v", plan.ID, i+1, err)
			}
		}
	}
}

// Special encounters and loot have separate entry points.
func TestRejectSpecialCardsInDecks(t *testing.T) {
	for _, id := range []DelveCardID{"bone_king", "trinket", "debug_left_standing"} {
		if err := testCatalog().checkStairDeck([]DelveCardID{"rats", "quiet_corner", id}); err == nil {
			t.Errorf("accepted %s in draw pool", id)
		}
	}
}

func startDelve(seed uint64, id string) *Run {
	return testCatalog().startOn(seed, DelveStart{ID: id})
}

func (cat *Catalog) startOn(seed uint64, start DelveStart) *Run {
	r, _ := cat.NewRun(seed, RunSetup{Setup: Setup{Adventurer: cat.Adventurers()[0].ID, Health: StartingHealth, Deck: testDeck()}, Delve: start})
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
	check.ErrorIf(t, outcomes[Won] == 0 || outcomes[Lost] != 0 || levels < 2, "guaranteed combat victories should reach the Keeper: %v, reaching level %d", outcomes, levels)
}

// delveAtRandom is how a run went, and the deepest level it got to.
func delveAtRandom(t *testing.T, seed uint64) (outcome Outcome, level int) {
	t.Helper()
	cat := testCatalog()
	plans := cat.Delves()
	r := startDelve(seed, plans[seed%uint64(len(plans))].ID)
	r.Health = 4 // low health must not block planning
	luck := rand.New(rand.NewPCG(seed, 9))
	for turn := 0; r.Outcome == Ongoing; turn++ {
		check.FatalIf(t, turn > 3000, "seed %d never ends: %+v", seed, r.Delve)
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

func moveAtRandom(t *testing.T, seed uint64, r *Run, luck *rand.Rand) {
	t.Helper()
	legal := slices.DeleteFunc(r.Delve.commands(), func(c Command) bool { return r.Check(c) != nil })
	check.FatalIf(t, len(legal) == 0, "seed %d is stuck in %s", seed, r.Delve.Phase)
	c := pickOne(luck, legal)
	if luck.IntN(12) == 0 && r.Check(Command{Kind: WalkOn}) == nil {
		c = Command{Kind: WalkOn}
	}
	before := r.Delve.everyCard()
	mustDo(t, r, c)
	if after := r.Delve.everyCard(); c.Kind == ReplaceSlot && !slices.Equal(before, after) {
		t.Fatalf("seed %d: %+v turned %v into %v", seed, c, before, after)
	}
}

// The assumed-victory forecast must match each opening without consuming
// a single roll, even for a mix of swaps and forced picks.
func TestAheadIsRight(t *testing.T) {
	for seed := range uint64(100) {
		r := startDelve(seed, "debug_dungeon")
		luck := rand.New(rand.NewPCG(seed, 5))
		for range r.Delve.Stair.Shape.Floors {
			choices := slices.DeleteFunc(r.Legal(), func(c Command) bool { return !c.Kind.PicksSlot() })
			mustDo(t, r, pickOne(luck, choices))
		}
		checkJourney(t, r)
	}
}

func checkJourney(t *testing.T, r *Run) {
	t.Helper()
	before := stateOf(r)
	a := r.Ahead()
	check.FatalIf(t, stateOf(r) != before, "preview changed the run")
	mustDo(t, r, Command{Kind: CommitLine})
	fights := 0
	for r.Delve.At+1 < len(r.Delve.Row) || !r.Between() {
		fights += checkStep(t, r, a, fights)
	}
	check.FatalIf(t, fights != len(a.Clashes) || r.Threat != a.Threat, "predicted %d fights, %d threat, got %d and %d", len(a.Clashes), a.Threat, fights, r.Threat)
}

func checkStep(t *testing.T, r *Run, a Ahead, fights int) int {
	if !r.Between() {
		if got := (Clash{Enemies: r.Fight.Enemies}).Names(); !a.Clashes[fights].Hidden && got != a.Clashes[fights].Names() {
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

// Beating the Keeper wins, however early it is.
func TestBeatingTheKeeper(t *testing.T) {
	for _, plan := range testCatalog().Delves() {
		beatTheKeeper(t, plan.ID)
	}
}

func beatTheKeeper(t *testing.T, id string) {
	t.Helper()
	r, _ := testCatalog().NewRun(1, RunSetup{Setup: Setup{Health: 50, Deck: testDeck(), Threat: 99}, Delve: DelveStart{ID: id, Exact: true, Shape: Board{1, 1}, Row: []*DelveCard{placed("chest")}, Hand: []*DelveCard{placed("hound")}}})
	mustDo(t, r, Command{Kind: SelectSlot, Place: 1})
	mustDo(t, r, Command{Kind: CommitLine})
	check.FatalIf(t, !r.Delve.Door || len(r.Fight.Enemies) != keeperSize+1, "%s: the Keeper should be here, with one more: %+v", id, r.Fight.Enemies)
	r.winFight()
	check.ErrorIf(t, r.Outcome != Won, "%s: beating the Keeper gives %s", id, r.Outcome)
}

func TestEveryDelveCardHasText(t *testing.T) {
	for id := range testCatalog().delveCards {
		checkCardText(t, id)
	}
}

func checkCardText(t *testing.T, id DelveCardID) {
	t.Helper()
	for level := 1; level <= TopLevel; level++ {
		if c := (&DelveCard{ID: id, Level: level}); c.Text(testCatalog()) == "" {
			t.Errorf("%s says nothing at level %d", id, level)
		}
	}
}

// A stronger alert changes tactics without expanding a solo into a crowd.
func TestStairTeams(t *testing.T) {
	for _, k := range testCatalog().DelveCards() {
		check.ErrorIf(t, k.Kind == Monsters && !k.debug && !k.Hidden && (len(k.Teams) < 2 || slices.Equal(k.Teams[0], k.Teams[len(k.Teams)-1])), "%s needs distinct alert teams", k.Name)
	}
}
