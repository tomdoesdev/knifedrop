package sim

import (
	"testing"

	"knifedrop/internal/check"
)

// Real hand commands exercise the same attack and target scopes as a replay.
func playNamedCard(t *testing.T, f *Fight, id CardID, at Rank) []Event {
	t.Helper()
	for _, c := range f.Hand {
		if c.ID == id {
			return mustApply(t, f, Command{Kind: PlayCard, Num: c.Num, Target: at})
		}
	}
	t.Fatalf("missing card %s", id)
	return nil
}

func TestFragmentArcsOnEveryPrimaryContact(t *testing.T) {
	cat := testCatalog()
	for _, id := range []CardID{"punch", "roundhouse"} {
		f := cat.fightWith(cat.NewEnemy("debug_target", 0), cat.NewEnemy("debug_target", 1))
		f.Hand = made(id)
		frag := FragmentID("chain_lightning")
		check.FatalIf(t, !frag.kind(cat).fitsOn(cat, f.Hand[0]), "fragment does not fit %s", id)
		f.Hand[0].Fragment = frag
		playNamedCard(t, f, id, 0)
		expected := []int{94, 97}
		if id == "roundhouse" {
			expected = []int{90, 90}
		}
		for i, e := range f.Enemies {
			check.ErrorIf(t, e.Health != expected[i], "%s foe %d has %d, want %d", id, i, e.Health, expected[i])
		}
	}
}

func TestOneBonusAcrossDamageDeeds(t *testing.T) {
	cat := withContent(t, `card{id="debug_two_actions_fixture",name="First",cost=1,on_use={damage(6),damage(6)}}
 card{id="debug_two_hits_fixture",name="Second",cost=1,on_use={damage(6,2)}}`)
	for _, id := range []CardID{"debug_two_hits_fixture", "debug_two_actions_fixture"} {
		f := cat.workshopFight()
		f.Hand = made(id)
		f.SetAura(You, AuraStack{Aura: "grudge", Stacks: 4})
		playNamedCard(t, f, id, 0)
		check.ErrorIf(t, f.Enemies[0].Health != 84, "%s: got %d, want 16", id, 100-f.Enemies[0].Health)
	}
}

func TestBorrowedActionKeepsRanks(t *testing.T) {
	cat := withContent(t, `effect { id = "debug_borrow_fixture", name = "Borrow", text = "Play as Headbutt", play_as={dazing_headbutt="junk"} }
 aura { id = "debug_borrow_fixture", name = "Borrow", effects = { debug_borrow_fixture = true } }`)
	f := cat.fightWith(cat.NewEnemy("debug_target", 4))
	f.SetAura(You, AuraStack{Aura: "debug_borrow_fixture", Stacks: 1})
	f.Hand = made("dazing_headbutt", "fumble")
	for _, c := range f.Hand {
		cmd := Command{Kind: PlayCard, Num: c.Num, Target: 4}
		check.ErrorIf(t, f.Check(cmd) != ErrTooFar, "%s: rank restriction bypassed", c)
	}
}

func TestTimedActionKeepsRanks(t *testing.T) {
	cat := withContent(t, `card{id="debug_time_fixture",name="Flash",cost=1,only_ranks={1,2},description="Only {only_ranks}",on_use={apply("blinded",1,1)}}`)
	e := cat.NewEnemy("debug_archer", 4)
	if err := e.SetStep(1); err != nil {
		t.Fatal(err)
	}
	f := cat.fightWith(e)
	f.Hand = made("debug_time_fixture")
	c := Command{Kind: PlayCard, Num: f.Hand[0].Num, Target: 4}
	if err := f.Check(c); err == nil {
		t.Errorf("allowed Flash at rank 5, %v", mustApply(t, f, c))
	} else {
		check.FatalIf(t, err != ErrTooFar, "wrong fixture %s", err)
	}
}

func TestPlayHookUsesChosenEnemy(t *testing.T) {
	cat := withContent(t, `aura{id="debug_target_fixture",name="Mark",text="Mark",on_play=function(game,me,played) if played.target then game:apply(played.target,"burning",2) end end}`)
	f := cat.fightWith(cat.NewEnemy("debug_target", 0), cat.NewEnemy("debug_target", 2))
	f.SetAura(You, AuraStack{Aura: "debug_target_fixture", Stacks: 1})
	f.Hand = made("punch")
	playNamedCard(t, f, "punch", 2)
	check.ErrorIf(t, f.Stacks(2, "burning") != 2 || f.Stacks(1, "burning") != 0, "burning applied to rank 1 (%d) instead of chosen rank 3 (%d)", f.Stacks(1, "burning"), f.Stacks(2, "burning"))
}

func TestLuaAndDeedsFollowMovedEnemy(t *testing.T) {
	cat := withContent(t, `effect{id="debug_push_fixture",name="Push",text="Push it",on_attack={push()}}
 effect{id="debug_native_fixture",name="Native",text="Burn",after={"debug_push_fixture"},on_attack={apply("burning",1)}}
 effect{id="debug_lua_fixture",name="Lua",text="Bleed",after={"debug_push_fixture"},on_attack=function(game,me,hit) if hit.target then game:apply(hit.target,"bleeding",1) end end}
 aura{id="debug_both_fixture",name="Both",effects={debug_push_fixture=1,debug_native_fixture=1,debug_lua_fixture=1}}`)
	f := cat.fightWith(cat.NewEnemy("debug_target", 0), cat.NewEnemy("debug_target", 2))
	f.SetAura(You, AuraStack{Aura: "debug_both_fixture", Stacks: 1})
	f.Hand = made("punch")
	playNamedCard(t, f, "punch", 0)
	for _, id := range []AuraID{"burning", "bleeding"} {
		check.ErrorIf(t, f.Stacks(1, id) != 1 || f.Stacks(2, id) != 0, "target has %d %s, bystander %d", f.Stacks(1, id), id, f.Stacks(2, id))
	}
}

func TestNoTargetForUnaimedCaption(t *testing.T) {
	cat := withContent(t, `placeholder{id="debug_target_health_fixture",name="HP",value="target_health",when="on_attack",fallback="?"}
 card{id="debug_wave_fixture",name="Wave",cost=1,description="{debug_target_health_fixture}",on_use={damage_all(3)}}`)
	f := cat.workshopFight()
	f.Hand = made("debug_wave_fixture")
	p := mustPredict(t, f, Command{Kind: PlayCard, Num: f.Hand[0].Num})
	check.FatalIf(t, f.Kind(f.Hand[0]).Targeted, "expected unaimed")
	if got := p.Words.String(); got != "?" {
		t.Errorf("invented target for unaimed play %q", got)
	}
}

func TestNoImplicitRankForAreaAttack(t *testing.T) {
	cat := withContent(t, `card{id="debug_unaimed_fixture",name="Wave",cost=1,on_use={damage(3,{target="all"})}}
 effect{id="debug_attach_fixture",name="Mark",text="Apply Burning",rule={when="on_attack",action="apply",aura="burning",value="one",times=2,divide=1,cap=2}}
 aura{id="debug_mark_fixture",name="Marks",effects={debug_attach_fixture=1}}`)
	for _, at := range []Rank{0, 1, 4} {
		f := cat.fightWith(cat.NewEnemy("debug_target", 0), cat.NewEnemy("debug_target", 1))
		f.Hand = made("debug_unaimed_fixture")
		f.SetAura(You, AuraStack{Aura: "debug_mark_fixture", Stacks: 1})
		check.FatalIf(t, f.Kind(f.Hand[0]).Targeted, "Unexpected aim")
		playNamedCard(t, f, "debug_unaimed_fixture", at)
		check.ErrorIf(t, f.Stacks(1, "burning")+f.Stacks(2, "burning") != 0, "no aim, command rank %d, front %d, second %d", at, f.Stacks(1, "burning"), f.Stacks(2, "burning"))
	}
}

func TestReplacementDoesNotUndoDefeat(t *testing.T) {
	cat := withContent(t, `enemy{id="debug_hatch_fixture",name="Hatch",health=1,plan={{damage=1}},on_death={summon("debug_target")}}`)
	f := cat.fightWith(cat.NewEnemy("debug_hatch_fixture", 0))
	f.Hand = made("punch")
	f.Exertion = 8
	playNamedCard(t, f, "punch", 0)
	check.ErrorIf(t, f.Locked > 0, "locked despite defeat")
}

func TestClearCanEndCombat(t *testing.T) {
	cat := withContent(t, `aura{id="debug_fatal_clear_fixture",name="Penalty",text="Lose 20 health",on_clear={hurt(20)}}`)
	f := cat.workshopFight("debug_fatal_clear_fixture")
	f.Hand = made("daze", "punch", "punch")
	f.Health = 4
	mustApply(t, f, Command{Kind: ClearCard, Num: f.Hand[0].Num, Discard: []int{f.Hand[1].Num}})
	check.ErrorIf(t, f.Outcome != Lost || len(f.Legal()) != 0, "outcome %s at %d health", f.Outcome, f.Health)
}

func TestRepeatedPlaySpendsOnlyOneGrudge(t *testing.T) {
	f := testCatalog().workshopFight()
	f.Hand = made("punch")
	f.SetAura(You, AuraStack{Aura: "grudge", Stacks: 4})
	f.Exertion = BarSize - 1
	events := playNamedCard(t, f, "punch", 0)
	var hits []int
	for _, e := range events {
		if e.Kind == EnemyHurt {
			hits = append(hits, e.Amount)
		}
	}
	check.FatalIf(t, len(hits) != 2 || hits[0] != 10 || hits[1] != 6, "Grudge hits %v", hits)
}

func TestHiddenDrawInvalidatesForcedTurn(t *testing.T) {
	cat := withContent(t, `card{id="debug_draw_end_fixture",name="Draw and stop",cost=1,on_use={draw(1),end_turn()}}`)
	for _, defense := range []bool{true, false} {
		f := cat.workshopFight()
		cards := made("debug_draw_end_fixture", "debug_unplayable", "punch")
		f.Hand, f.Draw = cards[:1:1], []Card{cards[2], cards[1]}
		if !defense {
			f.Draw[0], f.Draw[1] = f.Draw[1], f.Draw[0]
		}
		f.Health = 6
		cmd := Command{Kind: PlayCard, Num: cards[0].Num}
		for _, view := range []*Fight{f, f.Visible()} {
			then := mustPredict(t, view, cmd).Then
			check.FatalIf(t, !then.Uncertain || then.Turn != nil || then.Next != nil || then.Dies, "definite hidden result %+v", then)
		}
		mustApply(t, f, cmd)
		check.FatalIf(t, (f.Outcome != Lost) != defense, "wrong fixture, defense %v, health %d", defense, f.Health)
	}
}

func TestUntargetedLuaReceivesNoEnemy(t *testing.T) {
	cat := withContent(t, `card{id="debug_no_aim",name="Area",cost=0,text="No target",on_use=function(game,target)
        if target then game:damage(target,9) end
    end}`)
	f := cat.workshopFight()
	f.Hand = made("debug_no_aim")
	playNamedCard(t, f, "debug_no_aim", 0)
	check.FatalIf(t, f.Enemies[0].Health != 100, "invented a front target")
}
