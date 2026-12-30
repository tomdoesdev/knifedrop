package main

import (
	"slices"
	"strings"
	"testing"

	"knifedrop/sim"
)

// Exercise the complete path through temporary Lua, forecast, save and
// reopening. It must retain both the modifier and its companion interceptor.
func TestModifierTrial(t *testing.T) {
	b := workshopCopy(t)
	r := experiment(shelfOf(t, b, "debug"))
	r.Draft.Rule = sim.Rule{}
	r.Draft.PlayAs = "debug_block"
	r.Draft.Groups = []reaction{
		{When: "before_attack", Answer: &modifierValue{"fixed", 5}},
		{When: "before_hurt", Does: []deed{{"stop", []any{}}}},
	}
	v := trialOf(t, b, r).Trial
	if o := v.Options[optionIndex(t, v, "Test tap")]; o.Damage != 8 {
		t.Fatal(o)
	}
	if _, err := b.workshop(question{Do: "save effect", Workshop: r}); err != nil {
		t.Fatal(err)
	}
	s := shelfOf(t, b, "debug")
	i := slices.IndexFunc(s.Entries, func(e effectEntry) bool { return e.ID == r.Draft.ID })
	if i < 0 || s.Entries[i].PlayAs != r.Draft.PlayAs || len(s.Entries[i].Groups) != 2 {
		t.Fatal("lost a trigger or card action")
	}
	checkRoundTrip(t, s)
}

// These two forms deliberately support a small arithmetic vocabulary. A
// handwritten expression that cannot round-trip must stay in the Lua file.
func TestModifierForms(t *testing.T) {
	for _, form := range modifiers {
		d := modifierValue{form.Key, 1}
		s, err := d.lua()
		if back := readAnswer(s); err != nil || back == nil || *back != d {
			t.Errorf("%s: %v %v", s, back, err)
		}
	}
}

func TestUnsafeModifier(t *testing.T) {
	for _, s := range []string{"n * compute()", "n * size / 0", "size / 2 -- comment"} {
		if readAnswer(s) != nil {
			t.Errorf("editable expression: %s", s)
		}
	}
	if _, err := (modifierValue{"evil()", 1}).lua(); err == nil {
		t.Fatal("unsafe modifier accepted")
	}
	if _, err := (effectDraft{PlayAs: "evil()"}).rewrite(effectEntry{}); err == nil {
		t.Fatal("unsafe play_as accepted")
	}
}

// A second on_play action and custom signs are authored independently.
func TestModifierFragment(t *testing.T) {
	b := again(`fragment { id = "debug_two", class = "debug_example", name = "Second", text = "Repeat",
    before_repeat = 1, signs = { "twice" }, on_play = { hurt(2) } }`)
	d := b.fragment().fragmentDraft
	d.When, d.Answer = "before_attack", &modifierValue{"dice_used", 3}
	s, err := b.changeFragment(d)
	if err != nil || !strings.Contains(s, "before_attack = dice_used / 3") || !strings.Contains(s, "hurt(2)") || !strings.Contains(s, "twice") {
		t.Error(s, err)
	}
}
