package sim

import (
	"testing"

	"knifedrop/internal/check"
)

// A swap has no combat role of its own, whether or not the user must
// move. Explicit roles can also change how a real hit is classified.
func TestSwapRoles(t *testing.T) {
	lib := withContent(t, `
		card{id="debug_exchange",name="Exchange",cost=1,on_use={swap(1)}}
		card{id="debug_pass_only",name="Pass",cost=1,on_use={step_past()}}
		card{id="debug_exchange_both",name="Both",cost=1,role="both",on_use={swap(1)}}
		card{id="debug_exchange_attack",name="Attack",cost=1,role="offensive",on_use={swap(1)}}
		card{id="debug_guard_hit",name="Guard",cost=1,role="defensive",on_use={damage(2)}}
		card{id="debug_plain_hit",name="Plain",cost=1,role="neutral",on_use={damage(2)}}
	`)
	for id, want := range map[CardID]CombatRole{
		"debug_exchange": Neutral, "debug_pass_only": Neutral, "debug_exchange_both": Both,
		"debug_exchange_attack": Offensive, "debug_guard_hit": Defensive, "debug_plain_hit": Neutral,
	} {
		k := id.Kind(lib)
		if k.actionRole() != want || k.attack() != want.includes(Offensive) {
			t.Errorf("%s: got %s attack=%t", id, k.actionRole(), k.attack())
		}
		checkFilter(t, lib, id, Attack, want.includes(Offensive))
		checkFilter(t, lib, id, Defend, want.includes(Defensive))
	}
}

// Discounts and deck counts must agree even though the card has one frame.
func checkFilter(t *testing.T, cat *Catalog, id CardID, shape Shape, want bool) {
	t.Helper()
	k := id.Kind(cat)
	check.ErrorIf(t, (handChange{discount: discount{Filter: shape}}).matches(k) != want || k.CountsAs(shape) != want, "%s: wrong %s filter", id, shape)
}

// Both satisfies both checks on one event. Items and abilities carry their own
// roles and must not cause another card-play or attack event.
func TestRoleReactions(t *testing.T) {
	lib := withContent(t, `
		card{id="debug_dual",name="Dual",role="both",cost=0,on_use={damage(1)}}
		item{id="debug_kit",name="Kit",role="both",charges=2,auras={},on_use={damage(1)}}
		adventurer{id="debug_dash",name="Dash",class="debug_workshop",recovery=1,slots=1,passive="None",
			ability={name="Duck",role="defensive",on_use={damage(1)}}}
		effect{id="debug_dual_check",name="Dual check",text="Test",rule={
			when="on_play",action="block",value="one",times=2,divide=1,cap=2,
			conditions={{value="is_attack",op="=",number=1},{value="is_defensive",op="=",number=1}}}}
		effect{id="debug_guard_check",name="Defence check",text="Test",rule={
			when="on_ability",action="block",value="is_defensive",times=4,divide=1,cap=4}}
		effect{id="debug_kit_check",name="Kit check",text="Test",rule={
			when="on_item",action="block",value="is_defensive",times=8,divide=1,cap=8,
			conditions={{value="is_attack",op="=",number=1}}}}
		aura{id="debug_role_watcher",name="Watch",text="Gain block",on_attack={block(1)},effects={debug_dual_check=1,debug_guard_check=1,debug_kit_check=1}}
	`)
	f, _ := lib.NewFight(1, Setup{Adventurer: "debug_dash", Health: 50, MaxHealth: 50, Deck: testDeck(), Equipped: []CardID{"debug_kit"}}, []Enemy{lib.NewEnemy("debug_target", 0)})
	f.SetAura(You, AuraStack{Aura: "debug_role_watcher", Stacks: 1})
	f.Hand = made("debug_dual")
	for _, tc := range []struct {
		action Command
		want   int
	}{
		{Command{Kind: PlayCard, Num: f.Hand[0].Num}, 3},
		{Command{Kind: UseAbility}, 4},
		{Command{Kind: Activate, Num: f.Equipped[0].Num}, 8},
	} {
		g := f.Copy(0)
		mustApply(t, g, tc.action)
		check.ErrorIf(t, g.Block != tc.want, "%v: got %d block, want %d", tc.action, g.Block, tc.want)
	}
}

// Status roles are tags on the aura, independent of its holder or stack count.
func TestAuraRoles(t *testing.T) {
	lib := withContent(t, `
		aura{id="debug_ward",name="Ward",text="Gain block",role="defensive",on_turn={block(1)}}
		aura{id="debug_mirror",name="Mirror",text="Gain block",role="both",on_turn={block(1)}}
		card{id="debug_test_ward",name="Test",cost=1,on_use={damage(1,{check="defensive:target",op="=",threshold=1,instead=4})}}
	`)
	f := lib.fightWith(lib.NewEnemy("debug_target", 0), lib.NewEnemy("debug_target", 1))
	f.SetAura(You, AuraStack{Aura: "debug_ward", Stacks: 1})
	f.SetAura(f.whoIsAt(1), AuraStack{Aura: "debug_mirror", Stacks: 1})
	for key, want := range map[string]int{"defensive:you": 1, "offensive:you": 0, "defensive:all": 0, "offensive:any": 1, "offensive:target": 1} {
		if got := f.ruleValue(key, moment{them: f.whoIsAt(1)}); got != want {
			t.Errorf("%s: got %d, want %d", key, got, want)
		}
	}
	check.FatalIf(t, f.forecastLosses(made("debug_test_ward")[0], 1)[1] != 4, "missing aura role in the damage calculation")
}

// Explicit script roles must survive an art-only edit in either direction.
// Older scripts still use the damage sign for their frame.
func TestScriptArtworkAndRole(t *testing.T) {
	for _, role := range []CombatRole{Neutral, Offensive, Defensive, Both, ""} {
		for _, icon := range []string{"damage", "block"} {
			cat, err := loadDebug(`card{id="x",name="X",cost=1,targeted=true,role="` + string(role) + `",signs={"` + icon + `"},text="?",on_use=function() end}`)
			check.NoError(t, err)
			k := cat.cards["x"]
			want := role.includes(Offensive) || role == "" && icon == "damage"
			check.ErrorIf(t, k.hits != want || (k.Shape() == Attack) != want || k.attack() != (role == "" || role.includes(Offensive)), "%s %s: %s", role, icon, k.Shape())
		}
	}
}
