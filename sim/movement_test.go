package sim

import (
	"slices"
	"testing"

	"knifedrop/internal/check"
)

// Exercise the Lua path, including later deeds following their original
// target and fixed ranks finding the occupants present at resolution.
func TestRankMovement(t *testing.T) {
	lib := withContent(t, `
		card { id="debug_far", name="Far", cost=1, description="Push back {push}.", on_use={ push(4) } }
		card { id="debug_near", name="Near", cost=1, description="Pull forward {pull}.", on_use={ pull(3) } }
		card { id="debug_pair", name="Pair", cost=1, on_use={ swap(3,1) } }
		card { id="debug_positions", name="Positions", cost=1, on_use={ push(1), swap(3), damage(4) } }
	`)
	f := lib.fightWith(lib.NewEnemy("debug_ogre", 0), lib.NewEnemy("debug_ogre", 2))
	a, b := f.whoIsAt(0), f.whoIsAt(2)
	pair := lib.cards["debug_pair"]
	check.FatalIf(t, pair.Targeted || !lib.cards["debug_positions"].Targeted, "only swaps involving the target should need aim")
	pair.Play(f, 4)
	checkPair(t, f, a, b, 2, 0)
	check.FatalIf(t, !slices.Contains(f.moved, a) || !slices.Contains(f.moved, b), "swap should record movement for both enemies")
	checkDistances(t, f, a, b)
	card := made("debug_positions")[0]
	if lost := f.forecastLosses(card, 0); lost[0] != 4 || f.whoIsAt(0) != a {
		t.Fatalf("forecast lost the target or changed the fight: %v", lost)
	}
	card.Kind(lib).Play(f, 0)
	checkPair(t, f, a, b, 2, 1)
	check.FatalIf(t, f.Enemies[f.enemyNumbered(a)].Health != f.Enemies[f.enemyNumbered(b)].Health-4, "a target swap must follow the enemy moved by the first deed")
}

func checkPair(t *testing.T, f *Fight, a, b Subject, first, second Rank) {
	t.Helper()
	check.FatalIf(t, f.whoIsAt(first) != a || f.whoIsAt(second) != b, "want enemies in %s and %s, got %+v", first, second, f.Enemies)
}

// Check both line boundaries, including an empty destination for a swap.
func checkDistances(t *testing.T, f *Fight, a, b Subject) {
	lib := f.Catalog
	t.Helper()
	far, near := lib.cards["debug_far"], lib.cards["debug_near"]
	if far.Description.String() != "Push back 4 ranks." || near.Description.String() != "Pull forward 3 ranks." {
		t.Fatalf("movement text: %s, %s", far.Description, near.Description)
	}
	far.Play(f, 2)
	lib.cards["debug_pair"].Play(f, 5)
	checkPair(t, f, a, b, 5, 0)
	near.Play(f, 5)
	checkPair(t, f, a, b, 2, 0)
	near.Play(f, 2)
	checkPair(t, f, a, b, 0, 2)
}

// Neither endpoint can be moved indirectly. The override belongs to one
// action, never to the enemy, the whole card or another movement immunity.
func TestImmobileEndpoints(t *testing.T) {
	lib := withContent(t, `
		card { id="debug_force", name="Force", cost=1, on_use={ swap(1,3,"allow_immobilized"), swap(1,3) } }
		card { id="debug_pair", name="Pair", cost=1, on_use={ swap(1,3) } }
		card { id="debug_exchange", name="Exchange", cost=1, on_use={ swap(1) } }
		card { id="debug_forced_target", name="Forced", cost=1, on_use={ swap(1,"allow_immobilized") } }
		card { id="debug_forced_pull", name="Pull", cost=1, on_use={ pull(2,"allow_immobilized") } }
		card { id="debug_forced_push", name="Push", cost=1, on_use={ push(2,"allow_immobilized") } }
		card { id="debug_forced_pass", name="Pass", cost=1, on_use={ step_past("allow_immobilized") } }
	`)
	for _, status := range []AuraID{"immobilized", "stability"} {
		for _, at := range []Rank{0, 2} {
			checkImmobile(t, lib, status, at)
		}
	}
	f := lib.fightWith(lib.NewEnemy("debug_ogre", 0), lib.NewEnemy("debug_ogre", 2))
	f.SetAura(You, AuraStack{Aura: "immobilized", Stacks: 1})
	check.FatalIf(t, f.checkTarget(lib.cards["debug_forced_pass"], 2) != ErrPinned, "the enemy exception must not let the player move")
}

func checkImmobile(t *testing.T, lib *Catalog, status AuraID, at Rank) {
	t.Helper()
	f := lib.fightWith(lib.NewEnemy("debug_ogre", 0), lib.NewEnemy("debug_ogre", 2))
	f.SetAura(f.whoIsAt(at), AuraStack{Aura: status, Stacks: 1})
	front := f.whoIsAt(0)
	f.push(0)
	f.drag(2)
	lib.cards["debug_pair"].Play(f, 0)
	lib.cards["debug_exchange"].Play(f, 2)
	CardID("debug_swap").Kind(lib).Play(f, 2)
	check.FatalIf(t, len(f.moved) != 0 || f.checkStep(0, 2) == nil, "%s in %s did not block movement", status, at)
	for id, target := range map[CardID]Rank{"debug_force": 0, "debug_forced_pull": 2, "debug_forced_push": 0, "debug_forced_target": 2, "debug_forced_pass": 2} {
		trial := f.Copy(0)
		lib.cards[id].Play(trial, target)
		if moved := trial.whoIsAt(2) == front; moved != (status == "immobilized") {
			t.Errorf("%s with %s at %s: moved=%t", id, status, at, moved)
		}
	}
}

// A defensive swap changes ranks before it gives the status. The selected
// enemy must keep its identity, and targeting it must not count as a hit.
func TestDefensiveSwapWithAura(t *testing.T) {
	lib := withContent(t, `
		card{id="debug_swap_lock",name="Swap and lock",cost=1,
		  on_use={step_past(),gain("protection",2,1),apply("immobilized",1)}}
	`)
	f := lib.fightWith(lib.NewEnemy("debug_target", 0), lib.NewEnemy("debug_target", 2))
	f.Hand = made("debug_swap_lock")
	front, target := f.whoIsAt(0), f.whoIsAt(2)
	if k := f.Hand[0].Kind(lib); k.attack() || k.Shape() != Defend {
		t.Fatal("giving an aura turned the defensive swap into an attack")
	}
	if err := f.Check(Command{Kind: PlayCard, Num: f.Hand[0].Num, Target: 0}); err != ErrAtFront {
		t.Fatal("the swap must still target a later rank", err)
	}
	mustApply(t, f, Command{Kind: PlayCard, Num: f.Hand[0].Num, Target: 2})
	checkPair(t, f, target, front, 0, 2)
	if f.Stacks(target, "immobilized") != 1 || f.Stacks(front, "immobilized") != 0 || f.Stacks(You, "immobilized") != 0 || f.Stacks(You, "protection") != 2 {
		t.Fatal("the original target should be Immobilized and only the player should gain Protection")
	}
}

// A movement attack must follow the same enemy in either action order,
// including when a status follows the hit and the swap.
func TestSwapAttack(t *testing.T) {
	lib := withContent(t, `
		card{id="debug_pass_hit",name="Pass first",cost=1,
		  on_use={step_past(),damage(4),apply("immobilized",1)}}
		card{id="debug_hit_pass",name="Hit first",cost=1,
		  on_use={damage(4),step_past(),apply("immobilized",1)}}
	`)
	for _, id := range []CardID{"debug_pass_hit", "debug_hit_pass"} {
		f := lib.fightWith(lib.NewEnemy("debug_target", 0), lib.NewEnemy("debug_target", 2))
		f.Hand = made(id)
		front, target := f.whoIsAt(0), f.whoIsAt(2)
		check.FatalIf(t, !id.Kind(lib).attack() || id.Kind(lib).Shape() != Attack || f.forecastLosses(f.Hand[0], 2)[2] != 4, "%s: expected an attack on the selected enemy", id)
		mustApply(t, f, Command{Kind: PlayCard, Num: f.Hand[0].Num, Target: 2})
		checkPair(t, f, target, front, 0, 2)
		if f.attacks != 1 || f.Enemies[f.enemyAt(0)].Health != 96 || f.Enemies[f.enemyAt(2)].Health != 100 || f.Stacks(target, "immobilized") != 1 {
			t.Fatalf("%s: swap, attack or aura lost the selected enemy", id)
		}
	}
}

// An action can require the user's movement with or without a target.
// Reject the whole command before consuming a charge or a card.
func TestMovementRequirement(t *testing.T) {
	lib := withContent(t, `
		card{id="debug_step_guard",name="Step",cost=1,keywords={"movement"},on_use={block(3)}}
		card{id="debug_plain_swap",name="Exchange",cost=1,on_use={swap(1)}}
		item{id="debug_step_gear",name="Boots",auras={},charges=2,keywords={"movement"},on_use={damage(3)}}
		adventurer{id="debug_stepper",name="Stepper",class="debug_workshop",recovery=1,slots=1,passive="None",
		  ability={name="Dodge",keywords={"movement"},on_use={block(3)}}}
	`)
	f, _ := lib.NewFight(1, Setup{Adventurer: "debug_stepper", Health: 50, MaxHealth: 50, Deck: testDeck(), Equipped: []CardID{"debug_step_gear"}}, []Enemy{lib.NewEnemy("debug_target", 0), lib.NewEnemy("debug_target", 2)})
	f.Hand = made("debug_step_guard", "debug_plain_swap", "debug_step_gear")
	immobile := f.Copy(0)
	immobile.SetAura(You, AuraStack{Aura: "immobilized", Stacks: 1})
	checkBlockedCommands(t, f, immobile)
	check.FatalIf(t, immobile.forecastLosses(immobile.Equipped[0], 2)[2] != 0, "preview predicted damage from a blocked activation")
	if err := immobile.Check(Command{Kind: PlayCard, Num: f.Hand[2].Num}); err != nil {
		t.Fatal("equipping should still work", err)
	}
	target := immobile.whoIsAt(2)
	mustApply(t, immobile, Command{Kind: PlayCard, Num: f.Hand[1].Num, Target: 2})
	check.FatalIf(t, immobile.whoIsAt(0) != target, "ordinary swaps do not require the player to move")
}

func checkBlockedCommands(t *testing.T, f, immobile *Fight) {
	t.Helper()
	for _, c := range []Command{{Kind: PlayCard, Num: f.Hand[0].Num}, {Kind: UseAbility}, {Kind: Activate, Num: f.Equipped[0].Num, Target: 2}} {
		if err := f.Check(c); err != nil {
			t.Fatalf("unexpected refusal for %v: %v", c, err)
		}
		if _, err := immobile.Apply(c); err != ErrPinned {
			t.Fatalf("movement %v: %v", c, err)
		}
	}
	if immobile.UsedItem || immobile.UsedAbility || immobile.AbilityLeft() != 1 || immobile.Equipped[0].UsesLeft(immobile.Catalog) != 2 || len(immobile.Hand) != 3 || immobile.Exertion != 0 {
		t.Fatal("failed movement spent resources")
	}
}
