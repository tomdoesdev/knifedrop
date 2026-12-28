package sim

import (
	"slices"
	"testing"

	"knifedrop/internal/check"
)

// A single file takes choice out of encounter tests. It still uses the real
// selection commands, so a solo at the end of a partial route can become a pair.
func (cat *Catalog) singleFile(t *testing.T, ids ...DelveCardID) *Run {
	t.Helper()
	start := DelveStart{ID: "debug_dungeon", Exact: true, Shape: Board{1, len(ids)}, Path: []Stop{{ID: "debug_camp"}}}
	for i, id := range ids {
		start.Row = append(start.Row, placed(id))
		if i > 0 {
			start.Links = append(start.Links, []int{0})
		}
	}
	r, _ := cat.NewRun(1, RunSetup{Setup: Setup{Health: StartingHealth, Deck: testDeck()}, Delve: start})
	for i := range ids {
		mustDo(t, r, Command{Kind: SelectSlot, Place: i + 1})
	}
	return r
}

func TestStairPairing(t *testing.T) {
	for _, tc := range []struct {
		line          []DelveCardID
		spans, danger []int
	}{
		{[]DelveCardID{"skeletons", "rats", "skeletons", "ghouls", "ghouls"}, []int{2, 2, 1}, []int{3, 3, 1}},
		{[]DelveCardID{"ghouls", "ghouls", "rats"}, []int{2, 1}, []int{3, 1}},
		{[]DelveCardID{"rats", "chest", "ghouls", "ghouls"}, []int{1, 2}, []int{1, 3}},
	} {
		r := testCatalog().singleFile(t, tc.line...)
		a := r.Ahead()
		var spans, danger []int
		for _, c := range a.Clashes {
			spans = append(spans, c.Last-c.From+1)
			danger = append(danger, c.Danger)
		}
		check.FatalIf(t, !slices.Equal(spans, tc.spans) || !slices.Equal(danger, tc.danger) || a.Threat != 1, "%v: spans %v, danger %v, threat %d", tc.line, spans, danger, a.Threat)
		checkJourney(t, r)
	}
}

func TestStairDeals(t *testing.T) {
	for _, b := range []Board{{1, 1}, {2, 3}, {5, 5}, {7, 7}, {5, 7}, {6, 4}} {
		for seed := range uint64(12) {
			r := dealSize(t, b, seed)
			checkJourney(t, r)
		}
	}
}

func dealSize(t *testing.T, b Board, seed uint64) *Run {
	cat := testCatalog()
	r := startDelve(seed, cat.Delves()[seed%3].ID)
	r.Delve.Stair.Shape = b
	mustDo(t, r, Command{Kind: TakePath, Num: 1})
	if err := b.CheckDeal(cat, r.Delve.Row, r.Delve.Stair.Links); err != nil {
		t.Fatalf("%v / %d: %v", b, seed, err)
	}
	r = comeBack(t, mustSave(t, r))
	for range b.Floors {
		mustDo(t, r, firstSlot(t, r, SelectSlot))
	}
	return r
}

func firstSlot(t *testing.T, r *Run, kind CommandKind) Command {
	t.Helper()
	for _, c := range r.Legal() {
		if c.Kind == kind {
			return c
		}
	}
	t.Fatalf("no command %v", kind)
	return Command{}
}

// Spending a displaced copy must be reversible even if the other copy
// shares its name. Refused commands and scouting must leave the RNG alone.
func TestStairUndo(t *testing.T) {
	r := startDelve(7, "debug_dungeon")
	mustDo(t, r, Command{Kind: TakePath, Num: 1})
	d := r.Delve
	d.Row[0].ID = "rats"
	swap := Command{Kind: ReplaceSlot, Place: 1, Num: d.Hand[0].Num}
	before := stateOf(r)
	r.PreviewSlot(swap)
	check.FatalIf(t, stateOf(r) != before, "scouting mutated state")
	mustDo(t, r, swap)
	extra := firstSlot(t, r, ForceSlot)
	check.FatalIf(t, extra.Num != d.Row[0].Num, "lost displaced monster")
	mustDo(t, r, extra)
	r = comeBack(t, mustSave(t, r))
	check.FatalIf(t, r.Check(extra) == nil || r.Check(Command{Kind: CommitLine}) == nil, "accepted stale action or early commit")
	mustDo(t, r, Command{Kind: UndoPick})
	mustDo(t, r, Command{Kind: UndoPick})
	if p := r.Delve.Selection(); len(p.Line) != 0 || p.Hand[0].Num != swap.Num || r.Delve.Rolled != d.Rolled {
		t.Fatal("undo lost the deal")
	}
}

func TestStairPayment(t *testing.T) {
	r := testCatalog().singleFile(t, "chest", "rats", "quiet_corner", "rats")
	if a := r.Ahead(); len(a.Prizes) != 1 || a.Prizes[0].Danger != 1 {
		t.Fatal("leading prize missed first encounter")
	}
	mustDo(t, r, Command{Kind: CommitLine})
	mustDo(t, r, Command{Kind: WalkOn})
	r.winFight()
	check.FatalIf(t, r.Delve.Phase != Choosing, "no item after winning")
	r = comeBack(t, mustSave(t, r))
	check.FatalIf(t, len(r.Delve.Found) != 2, "expected one Chest and one trinket")
	for range 2 {
		mustDo(t, r, Command{Kind: PickCard})
	}
	mustDo(t, r, Command{Kind: WalkOn})
	mustDo(t, r, Command{Kind: WalkOn})
	r = comeBack(t, mustSave(t, r))
	check.FatalIf(t, r.Between() || r.Number != 2 || len(r.Delve.Found) != 0, "wrong fight or repeated payment")
}

func TestStairKeeper(t *testing.T) {
	r := testCatalog().singleFile(t, "rats", "chest")
	d := r.Delve
	r.Threat = FullThreat - 1
	check.FatalIf(t, !r.Ahead().Keeper, "no warning")
	mustDo(t, r, Command{Kind: CommitLine})
	check.FatalIf(t, !d.Door || len(d.Row) != 1 || r.Between(), "expected immediate Keeper")
	r = comeBack(t, mustSave(t, r))
	r.winFight()
	check.FatalIf(t, r.Outcome != Won, "did not finish")
}

// A deferred group stays the same physical card across the map. Spending
// it on the next journey must open a locked choice and leave a refill.
func TestStairCarry(t *testing.T) {
	r := testCatalog().singleFile(t, "quiet_corner")
	d := r.Delve
	d.Hand = []*DelveCard{d.newCard("ogre", 1), d.newCard("quiet_corner", 1)}
	held := d.Hand[0].Num
	mustDo(t, r, Command{Kind: CommitLine})
	check.FatalIf(t, r.Threat != 3 || d.Hand[0].Level != 1, "charge before growth")
	mustDo(t, r, Command{Kind: WalkOn})
	check.FatalIf(t, d.From != 1 || d.Hand[0].Level != 2, "did not arrive and grow once")
	spendCarried(t, r, held)
}

func spendCarried(t *testing.T, r *Run, held int) {
	t.Helper()
	d := r.Delve
	d.Stair.Shape = Board{Wide: 5, Floors: 2}
	mustDo(t, r, Command{Kind: TakePath, Num: 2})
	check.FatalIf(t, d.Hand[0].Num != held || d.Hand[0].Level != 2, "lost the deferred copy")
	mustDo(t, r, firstSlot(t, r, SelectSlot))
	mustDo(t, r, firstSlot(t, r, ForceSlot))
	if p := d.Selection(); p.Cost(testCatalog()) != 1 || p.Extras[1].Num != held {
		t.Fatal("spending still charged the hand")
	}
	finishJourney(t, r)
	mustDo(t, r, firstSlot(t, r, TakePath))
	check.FatalIf(t, len(d.Hand) != StairHand || d.Find(held) != nil, "spent slot did not refill")
}

func finishJourney(t *testing.T, r *Run) {
	t.Helper()
	mustDo(t, r, Command{Kind: CommitLine})
	for r.Delve.Phase != Routing {
		switch {
		case !r.Between():
			r.winFight()
		case r.Delve.Phase == Choosing:
			mustDo(t, r, Command{Kind: PickCard})
		default:
			mustDo(t, r, Command{Kind: WalkOn})
		}
	}
}

// Noise cannot cancel a reward already earned, or pay one the player
// never reached. The next encounter after the choice is the Keeper.
func TestStairThresholdDuringFight(t *testing.T) {
	r := testCatalog().singleFile(t, "rats", "unknown_memory", "skeletons")
	mustDo(t, r, Command{Kind: CommitLine})
	r.Threat = FullThreat
	r.winFight()
	if d := r.Delve; d.Phase != Choosing || d.Door || len(d.Found) != 1 {
		t.Fatal("expected just the earned trinket")
	}
	mustDo(t, r, Command{Kind: PickCard})
	r = comeBack(t, mustSave(t, r))
	check.FatalIf(t, !r.Delve.Door || len(r.Delve.Found) > 0 || r.Delve.From != 0, "interrupted too late")
	mustDo(t, r, Command{Kind: WalkOn})
	check.FatalIf(t, r.Between() || r.Number != 2, "missing Keeper fight")
}

func TestStairMatchCap(t *testing.T) {
	r := testCatalog().singleFile(t, "ghouls", "ghouls")
	if a := r.Ahead(); a.Route[0].Match != 2 || len(a.Clashes[0].Enemies) != 3 {
		t.Fatal("wrong promoted team")
	}
	r.Delve.Row[1].Level = TopLevel
	a := r.Ahead()
	check.FatalIf(t, a.Route[0].Match != TopLevel || a.Threat != 1 || a.Clashes[0].Danger != TopLevel+2, "promotion altered global threat or danger")
}

func TestStairBadSave(t *testing.T) {
	cat := testCatalog()
	r := cat.singleFile(t, "skeletons", "ghouls")
	s := mustSave(t, r)
	s.Delve.Stair.Links[0] = []int{1}
	if _, _, err := s.Continue(cat); err == nil {
		t.Fatal("accepted invalid link")
	}
	mustDo(t, r, Command{Kind: CommitLine})
	s = mustSave(t, r)
	s.Delve.Stair.Pending.Team[0].ID = "rat"
	if _, _, err := s.Continue(cat); err == nil {
		t.Fatal("accepted changed attacker")
	}
	check.FatalIf(t, r.Delve.Stair.Pending.Team[0].ID == "rat", "the snapshot aliases live state")
}
