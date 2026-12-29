package sim

import (
	"errors"
	"slices"
	"testing"

	"knifedrop/internal/check"
)

// Use the real card loader throughout so authoring, forecasts and combat
// all agree about the type and the identity of each recipient.
func TestSeparateActionTargets(t *testing.T) {
	lib := withContent(t, `
 card{id="debug_centre",name="Centre",cost=1,on_use={sweep(1,2,"fire"),apply("bleeding",1,{target="selected"}),apply("poison",1,{target="hit"})}}
 card{id="debug_original",name="Original",cost=1,on_use={damage(1,"fire"),swap(3),apply("bleeding",1,{target="original"}),apply("poison",1,{target="hit"})}}
 card{id="debug_legacy",name="Old sweep",cost=1,on_use={sweep(1),apply("bleeding",1)}}
 `)
	for _, tc := range []struct {
		id            CardID
		bleed, poison []int
		hits          int
		kind          DamageType
	}{
		{"debug_centre", []int{0, 1, 0}, []int{1, 1, 1}, 6, Fire},
		{"debug_original", []int{0, 0, 1}, []int{0, 1, 0}, 1, Fire},
		{"debug_legacy", []int{1, 1, 1}, []int{0, 0, 0}, 3, Physical},
	} {
		f := lib.fightWith(lib.NewEnemy("debug_target", 0), lib.NewEnemy("debug_target", 1), lib.NewEnemy("debug_target", 2))
		ids := f.inLine()
		lib.cards[tc.id].Play(f, 1)
		checkMarks(t, f, ids, "bleeding", tc.bleed)
		checkMarks(t, f, ids, "poison", tc.poison)
		hits := countWhere(f.events, func(e Event) bool { return e.Kind == EnemyHurt && e.Type == tc.kind })
		check.ErrorIf(t, hits != tc.hits, "%s: %d hits of %s", tc.id, hits, tc.kind)
	}
}

func checkMarks(t *testing.T, f *Fight, ids []Subject, status AuraID, want []int) {
	t.Helper()
	var got []int
	for _, id := range ids {
		got = append(got, f.Stacks(id, status))
	}
	check.ErrorIf(t, !slices.Equal(got, want), "%s: %v, want %v", status, got, want)
}

func TestRelativeActionValues(t *testing.T) {
	lib := withContent(t, `
 card{id="debug_half",name="Half",cost=1,on_use={
 apply("bleeding",1,{target="selected",value="stacks:target:bleeding",divide=2,round_up=true}),
 damage(1,{target="next",value="stacks:all:bleeding"}),delay({target="ranks",first=1,last=2,turns=3,move="attack"})}}
 `)
	f := lib.fightWith(lib.NewEnemy("debug_target", 0), lib.NewEnemy("debug_target", 2))
	a := f.whoIsAt(0)
	f.giveAura(a, "bleeding", 5, Term{Turns: 1})
	before := f.Lands(f.Enemies[0])
	preview := f.forecastLosses(made("debug_half")[0], 0)
	check.FatalIf(t, preview[2] != 8 || f.Stacks(a, "bleeding") != 5 || f.Lands(f.Enemies[0]) != before, "preview %v", preview)
	lib.cards["debug_half"].Play(f, 0)
	check.FatalIf(t, f.Stacks(a, "bleeding") != 8 || f.Lands(f.Enemies[0]) != before+3 || f.Enemies[1].Delays() != 0, "rounding or delay")
	f.delayMove(0, 1, "preparation")
	check.FatalIf(t, f.Enemies[0].Delays() != 3, "a preparation filter delayed an attack")
}

func TestSelectiveDraw(t *testing.T) {
	lib := withContent(t, `
 card{id="debug_offer",name="Offer",cost=1,on_use={draw_bonus(2,{discount=1,filter="attack",this_turn=true}),add_to_hand("debug_pause",2,{discount=1})}}
 `)
	f := lib.fightWith(lib.NewEnemy("debug_target", 0))
	f.Hand = nil
	f.Draw = made("debug_pause", "debug_tap")
	lib.cards["debug_offer"].Play(f, 0)
	if len(f.Hand) != 4 || f.Hand[0].Cheaper != 1 || f.Hand[1].Cheaper != 0 || !f.Hand[1].Bonus(lib) {
		t.Fatal(f.Hand)
	}
	f.expireDiscounts()
	if f.Hand[0].Cheaper != 0 || f.Hand[2].Cheaper != 1 || !f.Hand[3].Given {
		t.Fatal(f.Hand)
	}
}

func TestAimedAbilityCharges(t *testing.T) {
	lib := withContent(t, `
 adventurer{id="debug_tug",name="Tug",class="debug_workshop",recovery=1,slots=1,passive="None",ability={name="Aim",charges=2,on_use={damage(3,"poison")}}}
 `)
	f, _ := lib.NewFight(1, Setup{Adventurer: "debug_tug", Health: 50, MaxHealth: 50, Deck: testDeck(), Equipped: []CardID{"debug_jacket"}}, []Enemy{lib.NewEnemy("debug_target", 1), lib.NewEnemy("debug_target", 2)})
	if n := countWhere(f.Legal(), func(c Command) bool { return c.Kind == UseAbility }); n != 2 {
		t.Fatalf("%d targets", n)
	}
	if _, err := f.Apply(Command{Kind: UseAbility}); !errors.Is(err, ErrNoTarget) || f.AbilityLeft() != 2 {
		t.Fatal("invalid target spent a charge")
	}
	mustApply(t, f, Command{Kind: UseAbility, Target: 2})
	if f.AbilityLeft() != 1 || f.Enemies[1].Health != 97 || !errors.Is(f.Check(Command{Kind: UseAbility, Target: 2}), ErrAbilityTurn) || f.UsedItem {
		t.Fatal("wrong target or charge")
	}
	f.pass(t)
	mustApply(t, f, Command{Kind: UseAbility, Target: f.Enemies[0].At})
	check.FatalIf(t, f.AbilityLeft() != 0 || !errors.Is(f.Check(Command{Kind: UseAbility}), ErrAbilityUsed), "ability was not exhausted")
}

// A status can observe its first application, the enemy's actual hit and
// its own removal. A guarded step must see changes from the preceding one.
func TestWorkshopLifecycle(t *testing.T) {
	lib := withContent(t, `
effect{id="debug_echo",name="Echo",text="Gain protection",only="them",
 on_applied={gain("protection",2),block(3,{check="stacks:you:protection",op=">=",threshold=2}),block(50,{check="block",op="=",threshold=0})},
 on_hurting={gain("bleeding",1,{value="size"})},after_removed={block(2)}}
aura{id="debug_echo_status",name="Echo",effects={debug_echo=1}}`)
	f := lib.workshopFight()
	enemy := f.whoIsAt(0)
	f.giveAura(enemy, "debug_echo_status", 1, Term{})
	check.FatalIf(t, f.Block != 3, "guarded block: %d", f.Block)
	f.happens(enemy, onHurting, f.about(enemy, 4))
	if n := f.Stacks(You, "bleeding"); n != 4 {
		t.Fatalf("after penetration: %d", n)
	}
	f.spend(enemy, "debug_echo_status", 1, false)
	check.FatalIf(t, f.Block != 5, "after removal: %d", f.Block)
}

// A repeat runs the entire attack again. The player pays and records one
// play, regardless of how many hits the repeated attack contains.
func TestWorkshopRepeat(t *testing.T) {
	lib := withContent(t, `
effect{id="debug_again",name="Again",text="Repeat at full health",
 rule={when="before_repeat",action="repeat_attack",value="one",times=1,divide=1,cap=1,conditions={{value="health",op="=",number=50}}}}
aura{id="debug_again_status",name="Again",effects={debug_again=1}}`)
	f := lib.workshopFight("debug_again_status")
	f.Hand = made("debug_volley", "debug_tap")
	mustApply(t, f, Command{Kind: PlayCard, Num: f.Hand[0].Num})
	if f.Enemies[0].Health != 94 || f.Exertion != 2 || f.Facts().Plays != 1 {
		t.Fatalf("after repeat: %+v", f.Facts())
	}
	f.Health--
	check.FatalIf(t, f.RepeatSource(f.Hand[0]) != "", "failed comparison allowed a repeat")
}

func TestDeferredBonusDraw(t *testing.T) {
	cat := testCatalog()
	f := cat.workshopFight()
	f.Hand = nil
	f.Draw = made(slices.Repeat([]CardID{"debug_tap"}, drawSize+2)...)
	f.away = true
	f.drawSoon(1)
	f.setUp(2)
	f.away = false
	f.Round++
	f.drawUp()
	if len(f.Hand) != drawSize+2 {
		t.Fatal(len(f.Hand))
	}
	for i, c := range f.Hand {
		last := i == len(f.Hand)-1
		check.FatalIf(t, c.Bonus(cat) != last || (c.Cheaper == 2) != last, "wrong draw at %d: %+v", i, c)
	}
}

// Two stacks on one enemy meet "any", never "every". An empty line
// should not grant an all-enemies reward after the last kill.
func TestAuraPresenceScopes(t *testing.T) {
	cat := testCatalog()
	f := cat.fightWith(cat.NewEnemy("debug_target", 0), cat.NewEnemy("debug_target", 2))
	f.SetAura(f.whoIsAt(0), AuraStack{Aura: "burning", Stacks: 2})
	target := moment{them: f.whoIsAt(2)}
	for key, want := range map[string]int{"has:you:burning": 0, "has:target:burning": 0, "has:any:burning": 1, "has:all:burning": 0, "stacks:all:burning": 2} {
		if got := f.ruleValue(key, target); got != want {
			t.Errorf("%s = %d, want %d", key, got, want)
		}
	}
	f.SetAura(target.them, AuraStack{Aura: "burning", Stacks: 1})
	f.SetAura(You, AuraStack{Aura: "burning", Stacks: 1})
	for _, who := range []string{"you", "target", "all"} {
		if f.ruleValue("has:"+who+":burning", target) != 1 {
			t.Error(who)
		}
	}
	f.Enemies = nil
	check.ErrorIf(t, f.ruleValue("has:all:burning", target) != 0, "empty line matched every enemy")
}

// The alternative amount is one hit. It never changes the amount on
// another step in the list, even during a forecast.
func TestReplaceDamageWhenBurning(t *testing.T) {
	lib := withContent(t, `
	card{id="debug_ember",name="Ember",cost=1,on_use={
	  damage(3,{check="has:target:burning",op="=",threshold=1,instead=8}),block(2)}}
	effect{id="debug_when_burning",name="When burning",text="Gain block",rule={
	  when="on_attack",action="block",value="one",times=4,divide=1,cap=4,
	  conditions={{value="has:all:burning",op="=",number=1}}}}
	aura{id="debug_burning_reward",name="Burning reward",effects={debug_when_burning=1}}
	`)
	f := lib.fightWith(lib.NewEnemy("debug_target", 0), lib.NewEnemy("debug_target", 1))
	f.SetAura(f.whoIsAt(1), AuraStack{Aura: "burning", Stacks: 1})
	card := made("debug_ember")[0]
	check.FatalIf(t, f.forecastLosses(card, 0)[0] != 3 || f.forecastLosses(card, 1)[1] != 8 || f.Block != 0, "wrong forecast")
	lib.cards[card.ID].Play(f, 1)
	if f.Enemies[1].Health != 92 || f.Block != 2 || countWhere(f.events, func(e Event) bool { return e.Kind == EnemyHurt }) != 1 {
		t.Fatal("incorrect hit count or replacement")
	}
	f.SetAura(You, AuraStack{Aura: "debug_burning_reward", Stacks: 1})
	f.happens(You, onAttack, f.about(f.whoIsAt(1), 0))
	check.FatalIf(t, f.Block != 2, "one burning enemy triggered the group condition")
	f.SetAura(f.whoIsAt(0), AuraStack{Aura: "burning", Stacks: 1})
	f.happens(You, onAttack, f.about(f.whoIsAt(1), 0))
	check.FatalIf(t, f.Block != 6, "missing all-enemies reward")
}

// Swap before the sweep. The original group spans ranks 1 to 3 and the
// actual blows land in ranks 3 and 4. Rank 3 is defeated by the first hit.
func TestAimedGroupFollowsSubjects(t *testing.T) {
	cat := withContent(t, `
	effect{id="debug_mark",name="Mark",text="Heal {n}",on_turn={mend(n)},aura={max_stacks=99}}
	card{id="debug_aim",name="Aim",cost=1,on_use={
	   swap(4),sweep(2,2),apply("debug_mark",1,{target="aimed"}),
	   apply("debug_mark",2,{target="selected"}),apply("debug_mark",4,{target="original"}),
	   apply("debug_mark",8,{target="hit"})}}`)
	f := cat.fightWith(cat.NewEnemy("debug_target", 0), cat.NewEnemy("debug_target", 1), cat.NewEnemy("debug_target", 2), cat.NewEnemy("debug_target", 3))
	ids := f.inLine()
	f.Enemies[2].Health = 1
	cat.cards["debug_aim"].Play(f, 1)
	checkMarks(t, f, ids, "debug_mark", []int{1, 11, 0, 4})
	check.ErrorIf(t, countWhere(f.events, func(e Event) bool { return e.Kind == EnemyHurt }) != 3, "wrong number of hits")
}
