package sim

import (
	"os"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"knifedrop/internal/check"
)

func TestPublicActDoesNotShareFormula(t *testing.T) {
	cat := withContent(t, `card{id="debug_alter_fixture",name="Alter",cost=1,on_use={damage(1,{value="one"})}}`)
	f := cat.workshopFight()
	f.Hand = made("debug_alter_fixture")
	draft := f.Kind(f.Hand[0])
	draft.Acts[0].Deed.Amount.Formula.Add = 10
	playNamedCard(t, f, "debug_alter_fixture", 0)
	check.ErrorIf(t, f.Enemies[0].Health != 99, "returned Kind copy edit changed fight damage to %d", 100-f.Enemies[0].Health)
}

func TestPurgeReturnsFragmentAcrossContinue(t *testing.T) {
	cat := testCatalog()
	skeletons := &DelveCard{ID: "debug_pack", Level: 1, Band: []EnemyID{"debug_skeleton", "debug_skeleton"}}
	r, _ := cat.NewRun(2, RunSetup{Setup: Setup{Adventurer: "debug_marta", Class: "pugilist", Deck: []CardID{"debug_purge", "punch"}, Fragments: []FragmentID{"spirit_ward"}, ImbueSlots: 1, Health: 50}, Delve: DelveStart{ID: "debug_dungeon", Exact: true, Shape: Board{1, 3}, Row: []*DelveCard{skeletons, placed("debug_passage"), skeletons}, Links: [][]int{{0}, {0}}}})
	mustDo(t, r, Command{Kind: Imbue, Num: r.Cards[0].Num, Fragment: r.Fragments[0]})
	for _, cmd := range []Command{{Kind: SelectSlot, Place: 1}, {Kind: SelectSlot, Place: 2}, {Kind: SelectSlot, Place: 3}, {Kind: CommitLine}, {Kind: PlayCard, Num: r.Cards[0].Num}, {Kind: Cheating, Cheat: &Cheat{Do: CheatWin}}} {
		mustDo(t, r, cmd)
	}
	r = comeBack(t, mustSave(t, r))
	check.FatalIf(t, !slices.Equal(r.Fragments, []FragmentID{"spirit_ward"}) || !r.Has("shaman"), "lost spirit fragment or class")
}

func TestOpeningHooksSettleJourney(t *testing.T) {
	for _, when := range []string{"on_turn", "on_fight_start"} {
		for _, deed := range []string{"damage_all(99)", "hurt(99)"} {
			checkOpeningPhase(t, when, deed)
		}
	}
}

func checkOpeningPhase(t *testing.T, when, deed string) {
	t.Helper()
	cat := withContent(t, `effect{id="debug_pulse",name="Pulse",text="Pulse",`+when+`={`+deed+`}}
            class{id="debug_pulser",name="Pulse",text="Pulse",deck={"punch"},always={effects={debug_pulse=1}}}`)
	r := cat.twoFights(38, Setup{Class: "debug_pulser", Health: 50, MaxHealth: 50})
	if deed == "hurt(99)" {
		check.FatalIf(t, r.Outcome != Lost || r.Fight.Outcome != Lost || r.Health != 0 || len(r.Legal()) != 0, "inconsistent opening defeat at %s", when)
		return
	}
	check.FatalIf(t, r.Outcome != Ongoing || r.Fight.Outcome != Won || r.Delve.Stair.Pending != nil || len(r.Legal()) == 0, "inconsistent opening win at %s", when)
	back, _, err := throughJSON(t, mustSave(t, r)).Continue(cat)
	check.FatalIf(t, err != nil || len(back.Legal()) == 0, "resume %s: %v", when, err)
}

func TestDebugDefinitionsDoNotChangeOrdinaryPools(t *testing.T) {
	cat := withContent(t, `card{id="debug_shadow",name="Shadow",class="pugilist",cost=0,on_use={damage(1)},suits=function() return 1000 end}
    fragment{id="debug_chip",class="pugilist",name="Chip",keywords={"innate"}}`)
	k := ClassID("pugilist")
	check.FatalIf(t, slices.Contains(k.Cards(cat), "debug_shadow") || slices.Contains(k.Fragments(cat), "debug_chip"), "debug reward in ordinary pool")
	// Unknown memories build their own weighted pool. Even the next roll
	// must match when a debug overlay adds an otherwise irresistible offer.
	offers := func(c *Catalog) ([]CardID, uint64) {
		r, _ := c.NewRun(2, RunSetup{Setup: Setup{Adventurer: "marta", Class: k, Health: 50}, Delve: DelveStart{ID: "crown"}})
		v := newDelver(r.Person, r.Delve, 2)
		v.findMemories(3, 1)
		return v.Delve.Found[0].Cards, v.luck().Uint64()
	}
	want, next := offers(testCatalog())
	got, roll := offers(cat)
	check.FatalIf(t, !slices.Equal(got, want) || next != roll, "overlay changed memory reward or luck: %v vs %v", got, want)
}

func TestIncompatibleDefinitionLinks(t *testing.T) {
	for text, want := range map[string]string{
		`delve_card{id="debug_echo_2",name="Echo",kind="event",stands_for="debug_stand",on_reach={catch_breath()}}`: "stands_for",
		`aura{id="debug_bleed",name="Other",effects={bleeding=3}}`:                                                  "spends its own stacks",
	} {
		_, err := Compile(os.DirFS("../assets/content"), os.DirFS("../scenarios/content"), fstest.MapFS{"extra.lua": {Data: []byte(text)}})
		check.FatalIf(t, err == nil || !strings.Contains(err.Error(), want), "expected %s, got %v", want, err)
	}
}

func TestCardMomentMenu(t *testing.T) {
	for _, trigger := range PlaceholderTimings() {
		switch trigger.When {
		case onItem, onAbility, onFightStart:
			t.Fatalf("unreachable card event %s", trigger.When)
		}
	}
	withContent(t, `placeholder{id="debug_old_word",name="Legacy",value="health",when="on_item",fallback="item?"}`)
}
