package main

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"knifedrop/sim"
)

// Every supported original action must survive a no-op save, including
// nested ability tables and old positional defaults.
func TestQuickActionEditor(t *testing.T) {
	b := workshopCopy(t)
	for _, space := range []string{"game", "debug"} {
		shelf := shelfOf(t, b, space)
		checkQuickRoundTrip(t, shelf)
	}
	checkQuickEdit(t, b, "adventurer:debug_tester", "Use ability")
	checkQuickEdit(t, b, "item:debug_jacket", "Activate jacket")
}

func checkQuickEdit(t *testing.T, b *builder, id, action string) {
	t.Helper()
	s := shelfOf(t, b, "debug")
	n := slices.IndexFunc(s.Quick, func(e effectEntry) bool { return e.ID == id })
	if n < 0 {
		t.Fatal(id)
	}
	original := s.Quick[n]
	r := experiment(s)
	r.Original, r.Draft = original.Lua, original.effectDraft
	q := r.Draft.Quick
	q.Description, q.Charges = "", 3
	q.Keywords = []sim.Keyword{sim.Movement}
	q.Role = "both"
	q.Does = []deed{{"damage", []any{2.0, 2.0, "fire"}}, {"delay", []any{map[string]any{"turns": 2.0}}}}
	trial := trialOf(t, b, r)
	if o := trial.Trial.Options[optionIndex(t, trial.Trial, action)]; o.Damage != 4 {
		t.Fatal(o)
	}
	if _, err := b.workshop(question{Do: "save effect", Workshop: r}); err != nil {
		t.Fatal(err)
	}
	check := shelfOf(t, b, "debug").Quick[n].Quick
	if check.Role != q.Role || check.Charges != 3 || len(check.Does) != 2 || !slices.Equal(check.Keywords, q.Keywords) {
		t.Fatal(check)
	}
}

// Author a reusable status with two native triggers. Both the reaction order
// and the computed amount must survive saving to the debug workspace.
func TestMultipleReactions(t *testing.T) {
	b := workshopCopy(t)
	r := experiment(shelfOf(t, b, "debug"))
	r.Draft.Rule = sim.Rule{}
	r.Draft.Groups = []reaction{
		{"on_attack", nil, []deed{{"gain", []any{"protection", 3.0}}, {"block", []any{1.0, map[string]any{"value": "stacks:you:protection", "divide": 2.0, "round_up": true}}}}},
		{"on_play", nil, []deed{{"recover", []any{1.0}}}},
	}
	v := trialOf(t, b, r).Trial
	if o := v.Options[optionIndex(t, v, "Test tap")]; o.Block != 2 || o.Protection != 3 {
		t.Fatal(o)
	}
	if _, err := b.workshop(question{Do: "save effect", Workshop: r}); err != nil {
		t.Fatal(err)
	}
	s := shelfOf(t, b, "debug")
	i := slices.IndexFunc(s.Entries, func(e effectEntry) bool { return e.ID == r.Draft.ID })
	if i < 0 || len(s.Entries[i].Groups) != 2 {
		t.Fatal("lost a trigger")
	}
	checkRoundTrip(t, s)
}

func TestFragmentWithCollision(t *testing.T) {
	all, err := findBlocks(aCopy(t).files(), "fragment")
	if err != nil {
		t.Fatal(err)
	}
	b := all["drive_back"]
	d := b.fragment().fragmentDraft
	if len(d.Extra) != 1 || d.Extra[0].When != "on_collide" {
		t.Fatal(d)
	}
	d.Extra[0].Does[0].Args[0] = 6.0
	text, err := b.changeFragment(d)
	if err != nil || !strings.Contains(text, "damage(6)") || !strings.Contains(text, "push()") {
		t.Fatal(text, err)
	}
}

func TestUnsafeActionOptions(t *testing.T) {
	for _, s := range []string{`{damage(2,{target=compute()})}`, `{heal(1,{value=key})}`, `{block(1,{value="health",value="spent"})}`,
		`{block(1,{check={value=metric,op=">",number=0}})}`,
		`{block(1,{check={value="health",op=">",number=1,number=2}})}`,
		`{block(1,{op="=",check={value="health",op=">",number=0}})}`,
	} {
		if _, err := deedsIn(s); err == nil {
			t.Error("editable expression", s)
		}
	}
	if _, err := (deed{"block", []any{2.0, map[string]any{"evil()": true}}}).lua(); err == nil {
		t.Error("accepted non-identifier")
	}
}

func checkQuickRoundTrip(t *testing.T, shelf *effectShelf) {
	t.Helper()
	for _, e := range shelf.Quick {
		if e.Locked != "" || len(e.Quick.Does) == 0 {
			continue
		}
		got, err := e.Quick.write(e)
		if err != nil || got != e.Lua {
			t.Errorf("%s: %v: %s", e.ID, err, got)
		}
	}
}

// A trial that starts with the status already present would skip on_applied.
func TestFreshStatusTrial(t *testing.T) {
	b := workshopCopy(t)
	r := experiment(shelfOf(t, b, "debug"))
	r.Draft.Rule = sim.Rule{}
	r.Draft.Groups = []reaction{{"on_applied", nil, []deed{{"block", []any{3.0}}}}, {"after_removed", nil, []deed{{"heal", []any{1.0}}}}}
	if got := trialOf(t, b, r).Trial.Block; got != 3 {
		t.Fatalf("on application: %d", got)
	}
	if _, err := b.workshop(question{Do: "save effect", Workshop: r}); err != nil {
		t.Fatal(err)
	}
	s := shelfOf(t, b, "debug")
	i := slices.IndexFunc(s.Entries, func(e effectEntry) bool { return e.ID == r.Draft.ID })
	if i < 0 || len(s.Entries[i].Groups) != 2 || s.Entries[i].Groups[1].When != "after_removed" {
		t.Fatal("lost the removal hook")
	}
}

// Short Lua calls must put each value into the right control, even when
// a range precedes the amount or an options table follows it.
func TestActionArguments(t *testing.T) {
	for original, want := range map[string]string{
		`damage_ranks(1, 3, 6, "fire")`:  `damage_ranks(1, 3, 6, 1, "fire")`,
		`hurt(2, "fire")`:                `hurt(2, "fire")`,
		`swap(2, "allow_immobilized")`:   `swap(2, "allow_immobilized")`,
		`apply("a", { target = "hit" })`: `apply("a", { target = "hit" })`,
		`apply_ranks(1, 2, "a", n, 3)`:   `apply_ranks(1, 2, "a", 1, 3, { value = "strength" })`,
	} {
		list, err := deedsIn("{" + original + "}")
		if err != nil {
			t.Fatal(original, err)
		}
		if got, err := list[0].lua(); err != nil || got != want {
			t.Errorf("%s became %s, want %s (%v)", original, got, want, err)
		}
	}
}

// New operations require a deliberate decision about which tool can
// author them. These belong to enemy plans or the held card's lifecycle.
func TestActionCoverage(t *testing.T) {
	reserved := map[string]string{
		"guard": "enemy plan", "summon": "enemy plan", "retreat": "enemy plan",
		"apply_others": "other monsters", "keep": "on_fight_end of a card",
		"match_die": "class ability", "flip_die": "class ability", "raise_die": "class ability", "keep_die": "class ability",
	}
	for _, name := range sim.ActionNames() {
		_, editable := waysByName[name]
		if editable == (reserved[name] != "") {
			t.Errorf("give %s a form or a single reason to keep it in Lua", name)
		}
	}
}

// Each native reaction should reopen and remain writable in the form,
// including amounts that depend on the strength of the effect.
func TestNativeReactionControls(t *testing.T) {
	for _, call := range []string{"leech(n)", "counter(2)", "damage_beside(n)", "damage_behind(n)", "damage_next(3)", "spill(n)", "shuffle_in(\"fumble\")", "cure(\"debug_spark\")"} {
		list, err := deedsIn("{" + call + "}")
		if err != nil {
			t.Errorf("could not open %s: %v", call, err)
			continue
		}
		if _, err := listOf(list); err != nil {
			t.Errorf("could not write %s: %v", call, err)
		}
	}
}

// The sample already reports damage and other outcomes from events.
// Include the arithmetic once, tied to the hit that prompted it.
func TestSampleCalculations(t *testing.T) {
	steps := []sim.RuleStep{
		{Action: sim.Action{Hit: 2}, Stage: "amount", Detail: "2 x 3"},
		{Action: sim.Action{Hit: 2}, Stage: "damage", Detail: "6 damage"},
	}
	got := appendCalculations([]string{"Rank 3 · 6 damage"}, steps)
	if !slices.Equal(got, []string{"Rank 3 · 6 damage", "Hit #2 · 2 x 3"}) {
		t.Fatal(got)
	}
}

// Reopen through the full card builder. An old group must not quietly
// narrow to the selected enemy when its amount or condition changes.
func TestSweepSourceRoundTrip(t *testing.T) {
	b := tryOut(t)
	const source = `card{id="test_group",name="Test group",suits=2,cost=1,description="Mark.",
  on_use={sweep(1),apply("test_glow",2,{check="block",op=">",threshold=1})},
  range={1,2},in_range={apply("test_glow",1)}}
`
	put(t, filepath.Join(b.folder, "cards/group.lua"), source)
	c := cardsOf(t, b)["test_group"]
	if c.Locked != "" {
		t.Fatal(c.Locked)
	}
	checkUnchangedSweep(t, c)
	c.Draft.Does[1].Args[1] = 3.0
	c.Draft.InRange[0].Args[1] = 2.0
	if _, err := b.save(c.Draft, c.Lua); err != nil {
		t.Fatal(err)
	}
	after := cardsOf(t, b)["test_group"]
	if strings.Count(after.Lua, `target = "aimed"`) != 2 || !strings.Contains(after.Lua, `check = { value = "block", op = ">", number = 1 }`) {
		t.Fatal(after.Lua)
	}
	checkUnchangedSweep(t, after)
}

func checkUnchangedSweep(t *testing.T, after card) {
	t.Helper()
	if s, err := again(after.Lua).change(after.Draft); err != nil || s != after.Lua {
		t.Fatal(s, err)
	}
}

func TestNewSweepSource(t *testing.T) {
	b := tryOut(t)
	d := draft{Name: "New sweep", details: details{Description: "Mark.", Does: []deed{
		{"sweep", []any{2.0}},
		{"apply", []any{"test_glow"}},
		{"apply", []any{"test_glow", map[string]any{"target": "hit"}}},
	}}}
	if _, err := b.saveNew(d, source{Suits: 2}); err != nil {
		t.Fatal(err)
	}
	after := cardsOf(t, b)["new_sweep"]
	if after.Locked != "" || !strings.Contains(after.Lua, `target = "selected"`) || !strings.Contains(after.Lua, `target = "hit"`) {
		t.Fatal(after)
	}
}
