package sim

import (
	"reflect"
	"slices"
	"testing"
)

// A small known prefix exercises real dungeon hooks and rewards without
// baking a particular random opening into the mechanics tests.
func stacksRun(t *testing.T, threat int, first ...DelveCardID) *Run {
	t.Helper()
	cat := testCatalog()
	start := DelveStart{ID: "debug_rewards"}
	for _, id := range first {
		start.Piles[0] = append(start.Piles[0], placed(id))
	}
	start.Piles[1] = []*DelveCard{placed("debug_pack"), placed("debug_chest")}
	start.Piles[2] = []*DelveCard{placed("debug_elite"), placed("debug_surprise")}
	if err := cat.CheckStackDeal(start); err != nil {
		t.Fatal(err)
	}
	s := Setup{Health: 25, MaxHealth: 50, Threat: threat, Adventurer: "debug_marta", Class: "debug_first", Memories: 100}
	r, _ := cat.NewRun(17, RunSetup{Setup: s, Delve: start})
	return r
}

func stackMove(r *Run, i int, kind CommandKind) Command {
	return Command{Kind: kind, Stack: i, Source: r.Delve.StackTop(i).Num}
}

func stackTool(r *Run, i int, id string) Command {
	c := stackMove(r, i, UseTool)
	c.Tool = id
	return c
}

// A rejected pointer event or repeated recording must leave RNG, cards
// and resources unchanged, even when the new top has the same name.
func rejectStack(t *testing.T, r *Run, c Command) {
	t.Helper()
	before := stateOf(r)
	if events, err := r.Apply(c); err == nil || len(events) > 0 || stateOf(r) != before {
		t.Fatalf("accepted or mutated state for stale command %+v", c)
	}
}

func finishStackLoot(t *testing.T, r *Run) {
	t.Helper()
	for r.Delve.Phase == Choosing {
		mustDo(t, r, Command{Kind: PickCard})
	}
}

func TestStackShopSurvivesRestAndCombat(t *testing.T) {
	r := stacksRun(t, 0, "debug_market", "debug_corner", "debug_surprise")
	shop := stackMove(r, 1, UseStack)
	guard := stackMove(r, 2, UseStack)
	mustDo(t, r, shop)
	before := r.Delve.Visit.clone()
	mustDo(t, r, Command{Kind: LeaveStop})
	peek, swap := stackTool(r, 1, "debug_lamp"), stackTool(r, 1, "debug_pole")
	mustDo(t, r, peek)
	rejectStack(t, r, peek)
	r = comeBack(t, mustSave(t, r))
	mustDo(t, r, swap)
	rejectStack(t, r, shop)
	rejectStack(t, r, swap)
	if r.Health != 25 || r.Threat != 0 || r.Memories != 100 || !reflect.DeepEqual(guard, stackMove(r, 2, UseStack)) {
		t.Fatal("tool use took an action or moved a neighbour")
	}
	mustDo(t, r, stackMove(r, 1, UseStack))
	if !r.Delve.Rested || r.Health <= 25 || r.Threat != 1 {
		t.Fatal("rest did not heal and prepare the next fight")
	}
	mustDo(t, r, shop)
	if !reflect.DeepEqual(r.Delve.Visit, before) {
		t.Fatal("merchant rerolled after swap")
	}
	mustDo(t, r, Command{Kind: TakeOffer})
	if r.Threat != 2 || r.Memories != 96 {
		t.Fatalf("first purchase left %d threat, %d memories", r.Threat, r.Memories)
	}
	checkStackPurchases(t, r, shop, guard)
}

// Inspect the same shop across a saved battle and a saved visit.
func checkStackPurchases(t *testing.T, r *Run, shop, guard Command) {
	t.Helper()
	sold := r.Delve.Visit.clone()
	mustDo(t, r, Command{Kind: LeaveStop})
	mustDo(t, r, guard)
	mustDo(t, r, Command{Kind: EndTurn})
	r = comeBack(t, mustSave(t, r))
	r.winFight()
	finishStackLoot(t, r)
	mustDo(t, r, shop)
	r = comeBack(t, mustSave(t, r))
	if r.Threat != 4 || !reflect.DeepEqual(r.Delve.Visit, sold) {
		t.Fatal("stock or threat changed after another fight")
	}
	rejectStack(t, r, Command{Kind: TakeOffer})
	mustDo(t, r, Command{Kind: TakeOffer, Offer: 1})
	if r.Threat != 4 {
		t.Fatal("another purchase charged the same merchant twice")
	}
	mustDo(t, r, Command{Kind: LeaveStop})
	mustDo(t, r, stackMove(r, 1, PassStack))
	if len(r.Delve.Stacks.Shops) != 0 || r.Threat != 4 {
		t.Fatal("Pass retained stock or made noise")
	}
}

func TestStackBlindHookAndStaleInput(t *testing.T) {
	r := stacksRun(t, 0, "debug_market", "debug_market")
	pass := stackMove(r, 1, PassStack)
	mustDo(t, r, pass)
	rejectStack(t, r, pass)
	rejectStack(t, r, stackMove(r, 2, PassStack))
	guard := r.Delve.StackTop(2).clone()
	hidden := r.Delve.Stacks.Piles[1][1]
	if r.Delve.Find(hidden.Num) != nil || len(r.StackClash(hidden).Enemies) != 0 {
		t.Fatal("hidden copy available")
	}
	rejectStack(t, r, Command{Kind: UseTool, Stack: 4, Tool: "debug_pole"})
	rejectStack(t, r, stackTool(r, 1, "missing"))
	mustDo(t, r, stackTool(r, 2, "debug_pole"))
	rejectStack(t, r, stackTool(r, 2, "debug_lamp"))
	rejectStack(t, r, stackTool(r, 1, "debug_pole"))
	if r.Delve.StackTop(2).ID != "debug_chest" || !r.Between() || r.Threat != 0 {
		t.Fatal("blind hook used a card")
	}
	mustDo(t, r, stackMove(r, 2, UseStack))
	if len(r.Delve.Found) != 1 || r.Threat != 1 {
		t.Fatal("first prize did not use base danger")
	}
	finishStackLoot(t, r)
	if !reflect.DeepEqual(guard, r.Delve.StackTop(2)) {
		t.Fatal("hook lost or changed the undefeated enemy")
	}
}

func TestStackVaultPriority(t *testing.T) {
	r := stacksRun(t, 94, "debug_vault")
	mustDo(t, r, stackMove(r, 1, UseStack))
	if r.Threat != 94 || r.StackThreat(Command{Kind: TakeOffer}) != 10 {
		t.Fatal("opening the visit charged threat")
	}
	events := mustDo(t, r, Command{Kind: TakeOffer})
	if r.Threat != 100 || r.Delve.Door || len(r.Delve.Found) != 2 || hasStackEvent(events, KeeperMet) {
		t.Fatal("vault lost its loot")
	}
	rejectStack(t, r, Command{Kind: LeaveStop})
	rejectStack(t, r, Command{Kind: TakeOffer})
	mustDo(t, r, Command{Kind: PickCard, Num: 1})
	r = comeBack(t, mustSave(t, r))
	events = mustDo(t, r, Command{Kind: PickCard, Num: 1})
	if !hasStackEvent(events, KeeperMet) || r.Delve.Phase != Approaching {
		t.Fatal("did not intercept after final choice")
	}
	checkStackKeeper(t, r)
}

// The transaction that fills the meter must deliver what was paid for
// without leaving the merchant open for a second purchase.
func TestStackPurchaseAtCap(t *testing.T) {
	r := stacksRun(t, 99, "debug_market")
	mustDo(t, r, stackMove(r, 1, UseStack))
	ware := r.Delve.Visit.Wares[0].Card
	before := len(r.Cards)
	events := mustDo(t, r, Command{Kind: TakeOffer})
	if len(r.Cards) != before+1 || r.Cards[before].ID != ware || r.Memories != 96 {
		t.Fatal("lost the final purchase")
	}
	if r.Delve.Visit != nil || !hasStackEvent(events, KeeperMet) || r.Threat != FullThreat {
		t.Fatal("merchant remained open at the cap")
	}
	rejectStack(t, r, Command{Kind: TakeOffer, Offer: 1})
	checkStackKeeper(t, r)
}

// Killing the last enemy on the same exchange as a lethal hit still
// loses the run. Neither loot nor a full meter may rescue the player.
func TestStackLethalAtCap(t *testing.T) {
	r := stacksRun(t, 97, "debug_hounds")
	mustDo(t, r, stackMove(r, 1, UseStack))
	mustDo(t, r, Command{Kind: Cheating, Cheat: &Cheat{Do: CheatThreat, To: 100}})
	r.Health = 0
	events := r.winFight()
	if r.Outcome != Lost || r.Delve.Stacks.Wins != 0 || hasStackEvent(events, KeeperMet) || hasStackEvent(events, CollarFound) {
		t.Fatal("settled a victory after death")
	}
}

func hasStackEvent(events []Event, kind EventKind) bool {
	return slices.ContainsFunc(events, func(e Event) bool { return e.Kind == kind })
}

// The same boss path handles early interception and a quiet last Camp.
func checkStackKeeper(t *testing.T, r *Run) {
	t.Helper()
	r = comeBack(t, mustSave(t, r))
	rejectStack(t, r, Command{Kind: LeaveStop})
	rejectStack(t, r, Command{Kind: Cheating, Cheat: &Cheat{Do: CheatMeet, ID: "debug_market"}})
	rejectStack(t, r, Command{Kind: UseTool, Tool: "debug_pole", Stack: 1, Source: 1})
	if got := r.StackClash(nil); !got.Keeper || len(got.Enemies) != keeperSize {
		t.Fatal("boss collected waiting rooms")
	}
	mustDo(t, r, Command{Kind: FaceKeeper})
	r = comeBack(t, mustSave(t, r))
	events := r.winFight()
	if r.Outcome != Won || hasStackEvent(events, KeeperMet) || len(r.Legal()) != 0 {
		t.Fatal("boss did not end run exactly once")
	}
}

func TestStackNoticesRespectReveals(t *testing.T) {
	r := stacksRun(t, 0, "debug_market", "debug_fight")
	mustDo(t, r, stackTool(r, 1, "debug_lamp"))
	pinned := r.Delve.Stacks.Piles[0][1]
	before := freeze(r.StackClash(pinned))
	shop := stackMove(r, 1, UseStack)
	mustDo(t, r, shop)
	stock := r.Delve.Visit.clone()
	events := mustDo(t, r, Command{Kind: Cheating, Cheat: &Cheat{Do: CheatThreat, To: 81}})
	if countWhere(events, func(e Event) bool { return e.Kind == ThreatRose }) != 4 || len(r.Delve.Notices) != 12 {
		t.Fatal("notice missed a tier or doubled a draw")
	}
	mustDo(t, r, Command{Kind: LeaveStop})
	mustDo(t, r, shop)
	if !reflect.DeepEqual(before, freeze(r.StackClash(pinned))) || !reflect.DeepEqual(stock, r.Delve.Visit) {
		t.Fatal("alert changed a pinned offer")
	}
	mustDo(t, r, Command{Kind: LeaveStop})
	mustDo(t, r, stackTool(r, 1, "debug_pole"))
	if r.Delve.StackTop(1).Num != pinned.Num {
		t.Fatal("lost peek")
	}
}

func TestStackCombatAtCap(t *testing.T) {
	for _, id := range []DelveCardID{"debug_elite", "debug_hounds"} {
		battleAtCap(t, id)
	}
}

func battleAtCap(t *testing.T, id DelveCardID) {
	t.Helper()
	r := stacksRun(t, 95, id)
	mustDo(t, r, stackMove(r, 1, UseStack))
	mustDo(t, r, Command{Kind: Cheating, Cheat: &Cheat{Do: CheatThreat, To: 100}})
	if r.Delve.Door || r.Between() {
		t.Fatal("interrupted a live fight")
	}
	r = comeBack(t, mustSave(t, r))
	events := r.winFight()
	if r.Delve.Door || r.Delve.Phase != Choosing {
		t.Fatal("lost rewards at cap")
	}
	checkStackSpoils(t, r, id, events)
	finishStackLoot(t, r)
	checkStackKeeper(t, r)
}

func checkStackSpoils(t *testing.T, r *Run, id DelveCardID, events []Event) {
	t.Helper()
	if id == "debug_hounds" && !hasStackEvent(events, CollarFound) {
		t.Fatal("lost collar")
	}
	if id == "debug_elite" && (r.ImbueSlots != 1 || len(r.Delve.Found) < 2) {
		t.Fatal("lost elite choices")
	}
}

func TestStackInterceptLastWin(t *testing.T) {
	r := stacksRun(t, 0, "debug_market", "debug_corner")
	for range r.Delve.Stacks.Goal - 1 {
		winNextStack(t, r, 2)
	}
	mustDo(t, r, Command{Kind: Cheating, Cheat: &Cheat{Do: CheatThreat, To: 98}})
	winNextStack(t, r, 2)
	if r.Delve.Phase != Approaching || r.Delve.Visit != nil {
		t.Fatal("camp beat interception")
	}
	checkStackKeeper(t, r)
}

// A player can hold two cards and clear the other pile. Neither
// exploration item can spend a charge on its last, uncovered enemy.
func TestStackLastCardAndCamp(t *testing.T) {
	r := stacksRun(t, 0, "debug_fight")
	for range r.Delve.Stacks.Goal - 1 {
		winNextStack(t, r, 1)
	}
	r = comeBack(t, mustSave(t, r))
	rejectStack(t, r, stackTool(r, 1, "debug_lamp"))
	rejectStack(t, r, stackTool(r, 1, "debug_pole"))
	winNextStack(t, r, 1)
	if r.Delve.Visit == nil || r.Delve.Visit.Stop != "debug_camp" || hasPiles(r.Delve.Stacks.Piles) {
		t.Fatal("the final card did not retire the table and open Camp")
	}
}

// A revealed Unknown that offers a shop has the same lifetime and cost
// as a merchant drawn directly. Its source still records how it appeared.
func TestStackHiddenMerchant(t *testing.T) {
	r := stacksRun(t, 0, slices.Repeat([]DelveCardID{"debug_surprise"}, 24)...)
	for range 24 {
		if r.Delve.StackTop(1).ID == "debug_fence" {
			break
		}
		mustDo(t, r, stackMove(r, 1, PassStack))
	}
	card := r.Delve.StackTop(1)
	if card.Was != "debug_surprise" || !StopID(card.ID).kind(r.Catalog).Merchant {
		t.Fatal("a discovered merchant must keep its wares")
	}
	shop := stackMove(r, 1, UseStack)
	mustDo(t, r, shop)
	mustDo(t, r, Command{Kind: TakeOffer})
	sold := r.Delve.Visit.clone()
	mustDo(t, r, Command{Kind: LeaveStop})
	r = comeBack(t, mustSave(t, r))
	mustDo(t, r, shop)
	if !reflect.DeepEqual(sold, r.Delve.Visit) || r.Threat != 3 || r.StackThreat(Command{Kind: TakeOffer, Offer: 1}) != 0 {
		t.Fatal("returning to a hidden merchant changed stock or threat")
	}
}

func TestStackTwoLevelsAndLastFight(t *testing.T) {
	r := stacksRun(t, 0, "debug_market", "debug_corner")
	mustDo(t, r, stackTool(r, 1, "debug_lamp"))
	for range r.Delve.Stacks.Goal {
		winNextStack(t, r, 2)
	}
	if r.Delve.Visit == nil || r.Threat != 6 {
		t.Fatalf("first camp, threat=%d", r.Threat)
	}
	r = comeBack(t, mustSave(t, r))
	mustDo(t, r, Command{Kind: LeaveStop})
	if r.Delve.Level != 2 || r.Threat != 6 || r.Delve.Stacks.Tools[0].Charges != 1 {
		t.Fatal("level reset the meter or kept a spent tool")
	}
	for range r.Delve.Stacks.Goal {
		winNextStack(t, r, 3)
	}
	if r.Delve.Visit == nil {
		t.Fatal("missing last camp")
	}
	mustDo(t, r, Command{Kind: TakeOffer})
	checkStackKeeper(t, r)
}

// A single pile can finish a level while both neighbours remain available.
func winNextStack(t *testing.T, r *Run, i int) {
	t.Helper()
	for r.Delve.StackTop(i).kind(r.Catalog).Kind != Monsters {
		mustDo(t, r, stackMove(r, i, PassStack))
	}
	mustDo(t, r, stackMove(r, i, UseStack))
	r.winFight()
	finishStackLoot(t, r)
}

func TestStackInvalidSaves(t *testing.T) {
	r := stacksRun(t, 0, "debug_market")
	mustDo(t, r, stackMove(r, 1, UseStack))
	for _, spoil := range []func(*StackState){
		func(s *StackState) { s.Tools[0].Charges++ },
		func(s *StackState) { s.Piles[1][1].Num = s.Piles[0][0].Num },
		func(s *StackState) { s.Known[s.Piles[1][2].Num] = StackReveal{Danger: 1} },
		func(s *StackState) { s.Shops[s.Piles[0][0].Num].Wares[0].Offer = 999 },
		func(s *StackState) { s.Shops[s.Piles[0][0].Num].Wares[0].Taken = 100 },
		func(s *StackState) { s.Camped = true },
		func(s *StackState) {
			for i, pile := range s.Piles {
				s.Piles[i] = pile[:1]
			}
		},
		func(s *StackState) { s.Active = 2 },
	} {
		saved := mustSave(t, r)
		spoil(saved.Delve.Stacks)
		if _, _, err := saved.Continue(r.Catalog); err == nil {
			t.Fatal("accepted damaged stacks")
		}
	}
}
