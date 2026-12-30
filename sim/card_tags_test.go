package sim

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"
)

// Sharing an ID must not make the effect's tags properties of the aura.
// Two effects on the same stacks also exercise strength vs stack totals.
const taggedContent = `
effect { id="debug_ward", name="Ward", text="First", marker=true, tags={"frost","frost","armed"} }
effect { id="debug_second", name="Second", text="Second", marker=true, tags={"frost"}, only="you" }
aura { id="debug_ward", name="Ward", tags={"shell","shell"}, hidden=true, lasts=1,
    max_stacks=3, effects={debug_ward=2, debug_second=1} }
aura { id="debug_chill", name="Chill", tags={"shell"}, max_stacks=5, effects={debug_ward=4} }
aura { id="debug_signal", name="Signal", hidden=true, tags={"primed"}, lasts=1 }
effect { id="debug_tagged_hit", name="Hit", text="Bonus damage", rule={
    when="before_attack", action="damage", value="effect_tag_strength:you:frost", times=1, divide=1, cap=100,
    conditions={{value="has_aura_tag:you:primed",op="=",number=1},{value="has_effect_tag:you:armed",op="=",number=1}} } }
card { id="debug_tagged_strike", name="Strike", cost="free", on_use={damage(1)}, while_used={effects={debug_tagged_hit=1,debug_ward=9}} }
card { id="debug_tagged_action", name="Read", cost="free",
    on_use={damage(1,{value="aura_tag_stacks:target:shell",check="has_effect_tag:target:armed",op="=",threshold=1})} }
`

func TestTagDefinitions(t *testing.T) {
	cat := withContent(t, taggedContent)
	id := AuraID("debug_ward")
	a := id.Kind(cat)
	if !slices.Equal(a.Tags(), []string{"shell"}) || a.HasTag("frost") || !slices.Equal(EffectID(id).Tags(cat), []string{"frost", "armed"}) {
		t.Fatal("tags crossed definition kinds or duplicated")
	}
	a.Tags()[0] = "changed"
	if !a.HasTag("shell") {
		t.Fatal("caller mutated the catalog")
	}
}

func TestTagMembershipAndLifetime(t *testing.T) {
	cat := withContent(t, taggedContent)
	id := AuraID("debug_ward")
	f := cat.workshopFight("debug_signal", "debug_chill")
	f.SetAura(You, AuraStack{Aura: id, Stacks: 2, From: "first"})
	f.SetAura(You, AuraStack{Aura: id, Stacks: 2, From: "second"})
	if f.AuraTagStacks(You, "shell") != 4 || f.EffectTagStrength(You, "frost") != 13 || f.HasAuraTag(You, "armed") || f.HasEffectTag(You, "shell") {
		t.Fatal("wrong tag counts or cap")
	}
	// A private while_used passive grants another strength 9. It must
	// never contribute, even during a real forecast or attack.
	f.Hand = made("debug_tagged_strike", "debug_tagged_strike")
	checkNextPlay(t, f, 14, 0)
	f.spend(You, id, 1, false)
	f.spend(You, id, 1, false)
	checkNextPlay(t, f, 11, 0)
	f.pass(t)
	if f.HasAuraTag(You, "primed") || f.AuraTagStacks(You, "shell") != 1 || f.EffectTagStrength(You, "frost") != 4 {
		t.Fatal("expired tag was retained")
	}
	f.Hand = made("debug_tagged_strike")
	checkNextPlay(t, f, 1, 0)
	f.spend(You, "debug_chill", 1, false)
	if f.HasEffectTag(You, "armed") {
		t.Fatal("spent grant was retained")
	}
}

func TestTaggedSubjectsAndVisibility(t *testing.T) {
	cat := withContent(t, taggedContent)
	f := cat.fightWith(cat.NewEnemy("debug_target", 0), cat.NewEnemy("debug_target", 2))
	who := f.Enemies[0].num
	f.SetAura(who, AuraStack{Aura: "debug_ward", Stacks: 2})
	for key, want := range map[string]int{
		"has_aura_tag:any:shell": 1, "has_aura_tag:all:shell": 0, "has_effect_tag:target:frost": 1,
		"effect_tag_strength:all:frost": 4, "aura_tag_stacks:1:shell": 2, "aura_tag_stacks:2:shell": 0,
		"has_effect_tag:all:frost": 0, "has_effect_tag:you:frost": 0, "has_effect_tag:target:unknown": 0,
	} {
		if got := f.ruleValue(key, moment{them: who}); got != want {
			t.Errorf("%s=%d want %d", key, got, want)
		}
	}
	checkTagCaption(t, f)
	checkTaggedLine(t, f)
}

func checkTagCaption(t *testing.T, f *Fight) {
	t.Helper()
	p := Placeholder{Formula: Formula{Value: "effect_tag_strength:all:frost"}}
	if p.read(f, moment{}) != 0 {
		t.Fatal("implicit caption exposed a hidden grant")
	}
	p.Reveal = true
	if p.read(f, moment{}) != 4 {
		t.Fatal("explicit caption lost the derived value")
	}
}

func checkTaggedLine(t *testing.T, f *Fight) {
	t.Helper()
	f.SetAura(f.Enemies[1].num, AuraStack{Aura: "debug_chill", Stacks: 1})
	if f.ruleValue("has_effect_tag:all:frost", moment{}) != 1 || f.ruleValue("effect_tag_strength:all:frost", moment{}) != 8 {
		t.Fatal("enemy grouping")
	}
	public, err := json.Marshal(f.Auras(f.Enemies[1].num))
	if err != nil || strings.Contains(string(public), "shell") || strings.Contains(string(public), "frost") {
		t.Fatalf("tag metadata exposed: %s", public)
	}
	f.Hand = made("debug_tagged_action")
	checkNextPlay(t, f, 2, 0)
}

func TestTagScriptQueries(t *testing.T) {
	cat := withContent(t, taggedContent+`
    card { id="debug_tag_script",name="Tagged script",targeted=true,cost="free",text="Test",on_use=function(game,target)
      if game:aura_tagged("debug_ward","shell") and not game:aura_tagged("debug_ward","frost")
        and game:effect_tagged("debug_ward","frost") and game:has_aura_tag(game.you,"primed")
        and game:has_effect_tag(target,"armed") then
        game:damage(target,game:aura_tag_stacks(game.you,"primed")+game:effect_tag_strength(target,"frost"))
      end
    end }
    `)
	f := cat.workshopFight("debug_signal")
	f.SetAura(f.Enemies[0].num, AuraStack{Aura: "debug_ward", Stacks: 2})
	f.Hand = made("debug_tag_script")
	checkNextPlay(t, f, 5, 0)
}

func TestInvalidDefinitionTags(t *testing.T) {
	for _, tags := range []string{`{"Upper"}`, `{""}`, `{"a:b"}`, `{bad=true}`, `{key="not_a_list"}`, `{"` + strings.Repeat("a", 41) + `"}`} {
		if _, err := loadDebug(`aura {id="x",name="X",hidden=true,tags=` + tags + `}`); err == nil {
			t.Errorf("accepted %s", tags)
		}
	}
	for _, key := range []string{"has_effect_tag:you:", "has_aura_tag:all:x:y", "aura_tag_stacks:any:x", "effect_tag_strength:you:*", "has_effect_tag:target:x"} {
		if (Trigger{}).supports(key) {
			t.Errorf("accepted %s", key)
		}
	}
}
