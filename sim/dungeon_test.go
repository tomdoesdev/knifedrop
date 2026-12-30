package sim

import (
	"math/rand/v2"
	"slices"
	"testing"

	"knifedrop/internal/check"
)

func startDelve(seed uint64, id string) *Run {
	r, _ := testCatalog().NewRun(seed, RunSetup{Setup: Setup{Adventurer: whoFights[0], Health: StartingHealth, Deck: testDeck()}, Delve: DelveStart{ID: id}})
	return r
}

// everyCard is the number of every card there is, wherever it's got to.
func (d *Delve) everyCard() []int {
	var all []int
	for _, c := range slices.Concat(d.Stacks.Piles[:]...) {
		all = append(all, c.Num)
		if c.Level < 1 || c.Level > TopLevel {
			panic("a broken card")
		}
	}
	slices.Sort(all)
	return all
}

// Playing at random never breaks anything: a tool never loses or copies a card, you're
// never stuck, and runs end.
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
	r.Health = 4 // low health mustn't stop you choosing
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
	before := r.Delve.everyCard()
	mustDo(t, r, c)
	if after := r.Delve.everyCard(); c.Kind == UseTool && !slices.Equal(before, after) {
		t.Fatalf("seed %d: %+v turned %v into %v", seed, c, before, after)
	}
}

// Whatever a card says about its fight and its threat before you use it has to be what happens.
func TestPreviewsAreRight(t *testing.T) {
	seen := map[CommandKind]bool{}
	for seed := range uint64(60) {
		r := startDelve(seed, "debug_dungeon")
		r.Memories = 60
		luck := rand.New(rand.NewPCG(seed, 5))
		for r.Outcome == Ongoing {
			c := pickOne(luck, r.Legal())
			seen[c.Kind] = true
			checkStackPreview(t, seed, r, c)
		}
	}
	check.ErrorIf(t, !seen[UseStack] || !seen[TakeOffer] || !seen[FaceKeeper], "only tried %v", seen)
}

func checkStackPreview(t *testing.T, seed uint64, r *Run, c Command) {
	t.Helper()
	before := stateOf(r)
	threat, who := min(FullThreat, r.Threat+r.StackThreat(c)), r.StackClash(r.Delve.Find(c.Source)).Names()
	check.FatalIf(t, stateOf(r) != before, "seed %d: looking ahead changed the run", seed)
	mustDo(t, r, c)
	if !r.Between() {
		check.ErrorIf(t, c.Kind == UseStack && Clash{Enemies: r.Fight.Enemies}.Names() != who, "seed %d: fighting %s, not %s", seed, Clash{Enemies: r.Fight.Enemies}.Names(), who)
		r.winFight()
	}
	if c.Kind == UseStack || c.Kind == TakeOffer {
		check.ErrorIf(t, r.Delve.Visit == nil && r.Threat != threat || c.Kind == TakeOffer && r.Threat != threat, "seed %d: %+v left you on %d threat, not %d", seed, c, r.Threat, threat)
	}
}

// Beating the Keeper wins, however early it is.
func TestBeatingTheKeeper(t *testing.T) {
	for _, plan := range testCatalog().Delves() {
		beatTheKeeper(t, plan.ID)
	}
}

func beatTheKeeper(t *testing.T, id string) {
	t.Helper()
	r, _ := testCatalog().NewRun(1, RunSetup{Setup: Setup{Health: 50, Deck: testDeck(), Threat: 99}, Delve: DelveStart{ID: id, Piles: [3][]*DelveCard{{placed("debug_pack")}}}})
	winNextStack(t, r, 1)
	mustDo(t, r, Command{Kind: FaceKeeper})
	check.FatalIf(t, !r.Delve.Door || len(r.Fight.Enemies) != keeperSize, "%s: the Keeper should be here: %+v", id, r.Fight.Enemies)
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
func TestAlertTeams(t *testing.T) {
	for _, k := range testCatalog().DelveCards() {
		check.ErrorIf(t, k.Kind == Monsters && !k.debug && !k.Hidden && (len(k.Teams) < 2 || slices.Equal(k.Teams[0], k.Teams[len(k.Teams)-1])), "%s needs distinct alert teams", k.Name)
	}
}
