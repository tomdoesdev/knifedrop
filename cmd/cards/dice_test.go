package main

import (
	"errors"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"

	"knifedrop/internal/check"
)

// testDice has notes and its own spacing, which a save has to leave alone.
const testDice = `-- Notes stay where they are.
die { id = "test_die", name = "Test Die", numbers = { 1, 1, 2, 3, 4, 6 },  holds = 2 } -- a note
die { id = "test_counted_die", name = "Test Counted Die", numbers = (function() return { 1, 2, 3, 4, 5, 6 } end)() }

enchantment {
  id = "test_kind", name = "Test Kind", symbol = "block", -- a symbol
  text = "when you spend this die, gain 2 block", on_die_spent = { block(2) },
}
enchantment { id = "test_custom", name = "Test Custom", text = "gain 1 block", on_die_spent = function(game) game:gain_block(1) end }
`

func withTestDice(t *testing.T) *builder {
	t.Helper()
	b := tryOut(t)
	put(t, b.folder+"/test_dice.lua", testDice)
	check.NoError(t, os.CopyFS(b.home+"/scenarios/content", os.DirFS("../../scenarios/content")))
	return b
}

func dieEntry(t *testing.T, b *builder, id string) diceEntry {
	t.Helper()
	p, err := b.everything()
	check.NoError(t, err)
	at := slices.IndexFunc(p.Dice.Entries, func(e diceEntry) bool { return e.ID == id })
	if at < 0 {
		t.Fatalf("there's no %s", id)
	}
	return p.Dice.Entries[at]
}

func TestSavingADieWithNoChangesKeepsItsLua(t *testing.T) {
	b := withTestDice(t)
	p, err := b.everything()
	check.NoError(t, err)
	for _, e := range p.Dice.Entries {
		if e.Locked != "" {
			continue
		}
		lua, err := e.rewrite(e)
		check.NoError(t, err)
		check.ErrorIf(t, lua != e.Was, "%s changed from\n%s\nto\n%s", e.ID, e.Was, lua)
	}
}

func TestLockedDiceStayInTheirFile(t *testing.T) {
	b := withTestDice(t)
	for id, locked := range map[string]bool{"test_die": false, "test_kind": false, "test_counted_die": true, "test_custom": true} {
		e := dieEntry(t, b, id)
		check.ErrorIf(t, (e.Locked != "") != locked, "%s: locked is %q", id, e.Locked)
		if locked {
			_, err := b.saveDice(diceChange{Draft: e.diceDraft}, e.Was)
			check.ErrorIf(t, err == nil, "%s has custom Lua, but it was saved", id)
		}
	}
}

func TestMakeChangeAndRemoveADie(t *testing.T) {
	b := withTestDice(t)
	want := diceDraft{Kind: aDie, ID: "test_new", Name: "Test New", Numbers: []int{2, 2, 2, 5, 5, 5}, Always: []string{"test_sharp"}, Holds: 1}
	_, err := b.saveDice(diceChange{Draft: want}, "")
	check.NoError(t, err)
	e := dieEntry(t, b, "test_new")
	want.Sides, want.Signs, want.Groups = []string{}, []string{}, []reaction{}
	check.ErrorIf(t, e.Was != `die { id = "test_new", name = "Test New", numbers = { 2, 2, 2, 5, 5, 5 }, enchantments = { "test_sharp" }, holds = 1 }`, "it's written as %s", e.Was)
	check.ErrorIf(t, !reflect.DeepEqual(e.diceDraft, want), "got %+v, want %+v", e.diceDraft, want)
	check.ErrorIf(t, e.Net.Sides[0].Shows != 2 || len(e.Net.Marks) != 1 || e.Net.Room != 1, "it looks like %+v", e.Net)
	_, err = b.saveDice(diceChange{Draft: want}, "")
	check.ErrorIf(t, err == nil, "two dice have the same ID")

	old := dieEntry(t, b, "test_die")
	next := old.diceDraft
	next.Numbers = []int{1, 1, 2, 3, 4, 5}
	_, err = b.saveDice(diceChange{Draft: next}, old.Was)
	check.NoError(t, err)
	check.ErrorIf(t, dieEntry(t, b, "test_die").Was != strings.Replace(old.Was, "4, 6", "4, 5", 1), "more than the numbers changed")
	_, err = b.saveDice(diceChange{Draft: next}, old.Was)
	check.ErrorIf(t, !errors.Is(err, errMoved), "an old draft replaced a newer one: %v", err)

	_, err = b.saveDice(diceChange{Draft: e.diceDraft, Remove: true}, e.Was)
	check.NoError(t, err)
	p, err := b.everything()
	check.NoError(t, err)
	check.ErrorIf(t, slices.ContainsFunc(p.Dice.Entries, func(e diceEntry) bool { return e.ID == "test_new" }), "it's still there")
}

func TestMakeAndChangeAnEnchantment(t *testing.T) {
	b := withTestDice(t)
	want := diceDraft{
		Kind: anEnchantment, ID: "test_new", Name: "Test New", Text: "each hit does 2 more damage. When you roll this die, gain 1 block",
		Symbol: "damage", GoesOn: "either", Bad: true, Signs: []string{"+2 damage"},
		Groups: []reaction{{When: "before_attack", Answer: readAnswer("2")}, {When: "on_die_rolled", Does: []deed{{"block", []any{1.0}}}}},
	}
	_, err := b.saveDice(diceChange{Draft: want}, "")
	check.NoError(t, err)
	e := dieEntry(t, b, "test_new")
	want.Numbers, want.Always, want.Sides = []int{}, []string{}, []string{}
	want.Groups[0].Does = []deed{}
	check.ErrorIf(t, !reflect.DeepEqual(e.diceDraft, want), "got %+v, want %+v\n%s", e.diceDraft, want, e.Was)

	next := e.diceDraft // it only changes what a side shows now, so nothing else about it matters
	next.Groups, next.GoesOn, next.Shows = nil, "side", 6
	_, err = b.saveDice(diceChange{Draft: next}, e.Was)
	check.NoError(t, err)
	e = dieEntry(t, b, "test_new")
	check.ErrorIf(t, e.Text != "" || len(e.Signs) != 0 || e.Shows != 6 || e.Net.Sides[0].Shows != 6, "got %+v", e)

	next = e.diceDraft
	next.GoesOn, next.Sides = "die", []string{"test_sharp", "", "", "", "", "test_sharp"}
	_, err = b.saveDice(diceChange{Draft: next}, e.Was)
	check.NoError(t, err)
	e = dieEntry(t, b, "test_new")
	check.ErrorIf(t, e.Shows != 0 || !slices.Equal(e.Sides, next.Sides), "got %+v", e)
}

func TestADieSomethingNeedsStays(t *testing.T) {
	b := withTestDice(t)
	put(t, b.folder+"/test_uses.lua", `die { id = "test_user", name = "Test User", numbers = { 1, 2, 3, 4, 5, 6 }, enchantments = { "test_kind" } }`)
	e := dieEntry(t, b, "test_kind")
	check.ErrorIf(t, !slices.Equal(e.Uses, []string{"test_uses.lua"}), "it's in %v", e.Uses)
	_, err := b.saveDice(diceChange{Draft: e.diceDraft, Remove: true}, e.Was)
	check.ErrorIf(t, err == nil, "removed an enchantment that a die needs")
	check.ErrorIf(t, dieEntry(t, b, "test_kind").Was != e.Was, "the file changed anyway")
}

func TestProblemsWithADie(t *testing.T) {
	b := withTestDice(t)
	good := diceDraft{Kind: aDie, ID: "test_new", Name: "Test New", Numbers: []int{1, 2, 3, 4, 5, 6}}
	for want, change := range map[string]func(*diceDraft){
		"a name":     func(d *diceDraft) { d.Name = " " },
		"small":      func(d *diceDraft) { d.ID = `x" }` },
		"6 numbers":  func(d *diceDraft) { d.Numbers = d.Numbers[:5] },
		"hold up to": func(d *diceDraft) { d.Holds = -1 },
		"wording":    func(d *diceDraft) { d.Kind, d.Groups = anEnchantment, []reaction{{When: "on_die_spent"}} },
		"action":     func(d *diceDraft) { d.Kind, d.Text, d.Groups = anEnchantment, "x", []reaction{{When: "on_die_spent"}} },
		"trigger":    func(d *diceDraft) { d.Kind, d.Text, d.Groups = anEnchantment, "x", []reaction{{When: "before_cost"}} },
	} {
		d := good
		change(&d)
		_, err := b.tryDice(diceChange{Draft: d}, "")
		check.ErrorIf(t, err == nil || !strings.Contains(err.Error(), want), "want something about %q, got %v", want, err)
	}
	good.Numbers = []int{1, 2, 3, 4, 5, 7}
	a, err := b.tryDice(diceChange{Draft: good}, "")
	check.NoError(t, err)
	check.ErrorIf(t, a.Problem == "", "a die has a 7, and the game didn't mind")
	_, err = b.saveDice(diceChange{Draft: good}, "")
	check.ErrorIf(t, err == nil, "saved a die with a 7")
}

func TestTryADieOnACard(t *testing.T) {
	b := withTestDice(t)
	e := dieEntry(t, b, "test_kind")
	try := func(trial diceTrial) *diceOutcome {
		t.Helper()
		a, err := b.tryDice(diceChange{Draft: e.diceDraft, Trial: trial}, e.Was)
		check.NoError(t, err)
		check.ErrorIf(t, a.Problem != "", "%s", a.Problem)
		return a.Trial
	}
	check.ErrorIf(t, try(diceTrial{}) != nil, "it tried nothing")
	got := try(diceTrial{Card: "debug_high", Side: 5})
	check.ErrorIf(t, got.With.Shows != 5 || len(got.With.Lines) != len(got.Plain.Lines)+1, "spending it should also give you block, but got %+v", got)
	got = try(diceTrial{Card: "debug_high", Side: 1})
	check.ErrorIf(t, got.With.Problem == "" || got.Plain.Problem == "", "a 1 can't pay for a 3 or higher, but got %+v", got)
	got = try(diceTrial{Leave: true, Side: 5})
	check.ErrorIf(t, got.With.Problem != "" || !slices.Equal(got.With.Lines, got.Plain.Lines), "you didn't spend it, but got %+v", got)
	got = try(diceTrial{Card: "test_missing"})
	check.ErrorIf(t, got.Problem == "", "it tried a card that isn't there")

	e.Groups = []reaction{{When: "on_die_spent", Does: []deed{{"draw", []any{1.0}}}}}
	got = try(diceTrial{Card: "debug_high", Side: 5})
	check.ErrorIf(t, len(got.With.Lines) != len(got.Plain.Lines)+1, "there should be a card to draw, but got %+v", got)

	e.Groups = []reaction{{When: "on_die_unused", Does: []deed{{"block", []any{4.0}}}}}
	got = try(diceTrial{Leave: true, Side: 5})
	check.ErrorIf(t, slices.Equal(got.With.Lines, got.Plain.Lines), "leaving it should give you block, but got %+v", got)

	e.Groups = []reaction{{When: "on_kill", Does: []deed{{"heal", []any{2.0}}}}}
	got = try(diceTrial{Card: "debug_high", Side: 5, Weak: true})
	check.ErrorIf(t, len(got.With.Lines) != len(got.Plain.Lines)+1, "defeating an enemy should heal you, but got %+v", got)
}

// An enchantment with no symbol can use a coin with its own ID, so the page has to know which there are.
func TestThePageKnowsWhichCoinsThereAre(t *testing.T) {
	p, ok := serve(t).answer(question{Do: "cards"}).Result.(*page)
	check.FatalIf(t, !ok, "there's no page")
	coins := p.Dice.Coins
	check.ErrorIf(t, !slices.Contains(coins, "test_drawn"), "test_drawn has a coin, but it isn't in %v", coins)
}
