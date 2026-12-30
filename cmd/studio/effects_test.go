package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"knifedrop/internal/check"
	"knifedrop/sim"
)

// All save tests work on disposable game and debug trees, including tests
// that intentionally fail midway through a multi-file write.
func workshopCopy(t *testing.T) *builder {
	t.Helper()
	b := aCopy(t)
	if err := os.CopyFS(filepath.Join(b.home, "scenarios/content"), os.DirFS("../../scenarios/content")); err != nil {
		t.Fatal(err)
	}
	return b
}

func shelfOf(t *testing.T, b *builder, space string) *effectShelf {
	t.Helper()
	got, err := b.workshop(question{Do: "effects", Workshop: workshopRequest{Workspace: space}})
	if err != nil {
		t.Fatal(err)
	}
	return got.(*effectShelf)
}

// Exploration items can be authored as Lua without becoming combat powers
// or targets for attaching combat effects.
func TestExplorationItemInWorkshop(t *testing.T) {
	b := sourceProject(t)
	const file = "items/wick.lua"
	const source = `item { id = "wick", name = "Wick", exploration = "peek", charges = 1, text = "Peek" }`
	put(t, filepath.Join(b.folder, file), source)
	s := shelfOf(t, b, "game")
	if slices.ContainsFunc(s.Quick, func(e effectEntry) bool { return e.ID == "item:wick" }) ||
		slices.ContainsFunc(s.Owners, func(o effectOwner) bool { return o.Kind == "item" && o.ID == "wick" }) {
		t.Fatal("exploration item listed in combat editor")
	}
	if doc := openLua(t, b, contentFolder+"/"+file); doc.Text != source {
		t.Fatal("source not available for editing")
	}
}

func experiment(s *effectShelf) workshopRequest {
	return workshopRequest{Workspace: "debug", Revision: s.Revision,
		Draft: effectDraft{ID: "debug_extra", Name: "Test reaction", Text: "gain block", Rule: sim.Rule{When: "on_play", Do: "block", Formula: sim.Formula{Value: "one", Times: 2, Divide: 1, Cap: 10}}},
		Trial: trialSetup{Health: 50, Enemy: "debug_target", TargetHealth: 100, Hand: []sim.CardID{"debug_tap", "debug_tap", "debug_tap", "debug_volley", "debug_pause"}},
	}
}

func trialOf(t *testing.T, b *builder, r workshopRequest) *workshopResult {
	t.Helper()
	result, err := b.workshop(question{Do: "try effect", Workshop: r})
	if err != nil {
		t.Fatal(err)
	}
	return result.(*workshopResult)
}

// Both designers start with the same workspace and reuse the same effect
// and sandbox aura IDs. Each preview and replay must use its own Lua.
func TestConcurrentEffectTrials(t *testing.T) {
	b := workshopCopy(t)
	shelf := shelfOf(t, b, "debug")
	for name, block := range map[string]int{"small": 2, "large": 7} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			r := experiment(shelf)
			r.Draft.Rule.Times = block
			preview := trialOf(t, b, r).Trial
			tap := preview.Options[optionIndex(t, preview, "Test tap")]
			if tap.Block != block {
				t.Fatalf("preview gave %d block, want %d", tap.Block, block)
			}
			r.Trial.Steps = []string{tap.Key}
			checkTrialBlock(t, trialOf(t, b, r).Trial, block)
		})
	}
}

func TestEffectOwners(t *testing.T) {
	b := workshopCopy(t)
	for _, c := range []struct {
		kind, id, when, action string
		block                  int
	}{
		{"card", "debug_tap", "on_play", "Test tap", 2},
		{"class", "debug_workshop", "on_play", "Test volley", 2},
		{"item", "debug_jacket", "on_item", "Activate jacket", 4},
		{"item", "debug_jacket", "on_attack", "Test volley", 2},
		{"adventurer", "debug_tester", "on_ability", "Use ability", 3},
	} {
		t.Run(c.kind+c.when, func(t *testing.T) {
			r := experiment(shelfOf(t, b, "debug"))
			r.Attach = attachment{c.kind, c.id, 1}
			r.Draft.Rule.When = sim.When(c.when)
			preview := trialOf(t, b, r).Trial
			index := optionIndex(t, preview, c.action)
			if got := preview.Options[index].Block; got != c.block {
				t.Fatalf("block preview %d, want %d", got, c.block)
			}
			r.Trial.Steps = []string{preview.Options[index].Key}
			checkTrialBlock(t, trialOf(t, b, r).Trial, c.block)
		})
	}
}

func checkTrialBlock(t *testing.T, v *trialView, want int) {
	t.Helper()
	if v.Block != want || len(v.Trace) == 0 {
		t.Errorf("preview disagrees with command: %+v", v)
	}
}

func optionIndex(t *testing.T, v *trialView, name string) int {
	t.Helper()
	i := slices.IndexFunc(v.Options, func(o trialOption) bool { return o.Label == name })
	if i < 0 {
		t.Fatalf("missing %q in %+v", name, v.Options)
	}
	return i
}

func TestWorkshopSnapshots(t *testing.T) {
	b := workshopCopy(t)
	r := experiment(shelfOf(t, b, "debug"))
	for key, want := range map[string]int{"dice_used": 3, "plays": 4} {
		r.Trial.Steps = nil
		r.Draft.Rule = sim.Rule{When: "on_wait", Do: "gain", Aura: "protection", Turns: 1, Formula: sim.Formula{Value: key, Times: 1, Divide: 1, Cap: 10}, Delay: "next", Conditions: []sim.RuleCondition{{Value: "round", Op: "=", Number: 1}}}
		for _, name := range []string{"Test tap", "Test tap", "Test tap", "Test pause", "End turn"} {
			v := trialOf(t, b, r).Trial
			r.Trial.Steps = append(r.Trial.Steps, v.Options[optionIndex(t, v, name)].Key)
		}
		got := trialOf(t, b, r).Trial
		checkDelivery(t, got, want, key)
	}
}

func checkDelivery(t *testing.T, got *trialView, want int, key string) {
	t.Helper()
	if got.Protection != want || got.Round != 2 {
		t.Fatalf("%s got %+v", key, got)
	}
	if got.Options[optionIndex(t, got, "End turn")].Protection != 0 {
		t.Error("paid the snapshot twice")
	}
}

func TestWorkshopSaveAndReload(t *testing.T) {
	b := workshopCopy(t)
	r := experiment(shelfOf(t, b, "debug"))
	r.Attach = attachment{"card", "debug_tap", 1}
	r.Draft.Rule.Conditions = []sim.RuleCondition{{Value: "same", Op: ">=", Number: 1}}
	trial := trialOf(t, b, r)
	if len(trial.Changes) != 2 || shelfOf(t, b, "debug").Revision != r.Revision {
		t.Fatal("preview must leave both files alone")
	}
	q := question{Do: "save effect", Workshop: r}
	if _, err := b.workshop(q); err != nil {
		t.Fatal(err)
	}
	if _, err := b.workshop(q); err == nil {
		t.Fatal("stale save succeeded")
	}
	checkReopened(t, shelfOf(t, b, "debug"), r.Draft)
	game, err := sim.Compile(b.files())
	if err != nil {
		t.Fatal(err)
	}
	if sim.EffectID(r.Draft.ID).Known(game) {
		t.Fatal("debug effect leaked into game")
	}
}

func checkReopened(t *testing.T, s *effectShelf, d effectDraft) {
	t.Helper()
	i := slices.IndexFunc(s.Entries, func(e effectEntry) bool { return e.ID == d.ID })
	if i < 0 {
		t.Fatal("new effect missing")
	}
	e := s.Entries[i]
	if e.Locked != "" || !sameRule(e.Rule, d.Rule) || len(e.Uses) != 1 {
		t.Fatal(e)
	}
}

func TestWorkshopCannotOverwrite(t *testing.T) {
	b := workshopCopy(t)
	r := experiment(shelfOf(t, b, "debug"))
	r.Attach = attachment{"card", "debug_tap", 1}
	put(t, filepath.Join(b.home, "scenarios/content/workshop.lua.new"), "external work")
	if _, err := b.workshop(question{Do: "save effect", Workshop: r}); err == nil {
		t.Fatal("expected write conflict")
	}
	if shelfOf(t, b, "debug").Revision != r.Revision {
		t.Fatal("partial save")
	}
	r.Workspace = "game"
	r.Revision = shelfOf(t, b, "game").Revision
	if _, err := b.workshop(question{Do: "save effect", Workshop: r}); err == nil || !strings.Contains(err.Error(), "prefix") {
		t.Fatal(err)
	}
}

func TestEffectRoundTrip(t *testing.T) {
	b := workshopCopy(t)
	for _, space := range []string{"debug", "game"} {
		checkRoundTrip(t, shelfOf(t, b, space))
	}
}
func checkRoundTrip(t *testing.T, s *effectShelf) {
	t.Helper()
	for _, entry := range s.Entries {
		if entry.Locked != "" {
			continue
		}
		got, err := entry.rewrite(entry)
		if err != nil || got != entry.Lua {
			t.Errorf("%s changed: %v", entry.ID, err)
		}
	}
}

func TestTrialReplaysOnlyTheSelectedCopy(t *testing.T) {
	b := workshopCopy(t)
	r := experiment(shelfOf(t, b, "debug"))
	initial := trialOf(t, b, r).Trial
	tap := initial.Options[optionIndex(t, initial, "Test tap")]
	r.Trial.Steps = []string{tap.Key, tap.Key}
	if _, err := b.workshop(question{Do: "try effect", Workshop: r}); err == nil || !strings.Contains(err.Error(), "step 2") {
		t.Fatal("replayed a different card", err)
	}
}

func TestTrialHealthAndAbility(t *testing.T) {
	b := workshopCopy(t)
	r := experiment(shelfOf(t, b, "debug"))
	r.Attach = attachment{"adventurer", "debug_tester", 1}
	r.Draft.Rule = sim.Rule{When: "on_ability", Do: "block", Formula: sim.Formula{Value: "front_loss", Times: 1, Divide: 1, Cap: 99}}
	initial := trialOf(t, b, r).Trial
	r.Trial.Steps = []string{initial.Options[optionIndex(t, initial, "Test tap")].Key}
	next := trialOf(t, b, r).Trial
	use := next.Options[optionIndex(t, next, "Use ability")]
	if use.Block != 4 {
		t.Fatalf("expected 1 base + 3 actual health lost, got %d", use.Block)
	}
	r.Trial.Steps = append(r.Trial.Steps, use.Key)
	checkTrialBlock(t, trialOf(t, b, r).Trial, 4)
}

func TestTrialOpeningAndThreshold(t *testing.T) {
	b := workshopCopy(t)
	r := experiment(shelfOf(t, b, "debug"))
	r.Trial.Health = 3
	r.Draft.Rule = sim.Rule{When: "on_fight_start", Do: "block", Formula: sim.Formula{Value: "health", Times: 1, Divide: 1, Cap: 10}}
	checkTrialBlock(t, trialOf(t, b, r).Trial, 3)
	r.Trial.Health = 50
	r.Draft.Rule = sim.Rule{When: "on_health_loss", Do: "block", Formula: sim.Formula{Value: "lost", Times: 1, Divide: 1, Cap: 10}, Delay: "next", Conditions: []sim.RuleCondition{{Value: "health_before", Op: ">", Number: 45}, {Value: "health_after", Op: "<=", Number: 45}}}
	initial := trialOf(t, b, r).Trial
	r.Trial.Steps = []string{initial.Options[optionIndex(t, initial, "End turn")].Key}
	next := trialOf(t, b, r).Trial
	checkTrialBlock(t, next, 8)
	if next.Options[optionIndex(t, next, "End turn")].Block != 0 {
		t.Fatal("threshold paid twice")
	}
}

// A designer can create a buff, then grant it from an unrelated ability.
// Both definitions are reloaded from the debug overlay before replay.
func TestReusableStatus(t *testing.T) {
	b := workshopCopy(t)
	r := experiment(shelfOf(t, b, "debug"))
	r.Attach = attachment{"new_status", "", 2}
	r.Status = statusDraft{Max: 3, Turns: 2, More: "starts_again", Role: "both"}
	r.Draft.Rule.Value = "strength"
	r.Draft.Rule.Times = 1
	v := trialOf(t, b, r).Trial
	if v.Options[optionIndex(t, v, "Test tap")].Block != 2 {
		t.Fatal("missing starting status")
	}
	if _, err := b.workshop(question{Do: "save effect", Workshop: r}); err != nil {
		t.Fatal(err)
	}
	shelf := shelfOf(t, b, "debug")
	if !slices.ContainsFunc(shelf.Statuses, func(e effectEntry) bool {
		return e.Status.ID == r.Draft.ID && e.Status.Role == "both"
	}) {
		t.Fatal("new aura lost its combat role")
	}
	grant := experiment(shelf)
	grant.Draft.ID = "debug_grant"
	grant.Draft.Rule = sim.Rule{When: "on_ability", Formula: sim.Formula{Value: "one", Times: 5, Divide: 1, Cap: 5}, Do: "gain", Aura: "debug_extra"}
	v = trialOf(t, b, grant).Trial
	grant.Trial.Steps = []string{v.Options[optionIndex(t, v, "Use ability")].Key}
	v = trialOf(t, b, grant).Trial
	if v.Options[optionIndex(t, v, "Test tap")].Block != 7 {
		t.Fatalf("expected 1 base + 3 stacks × 2 strength, got %+v", v)
	}
}

// The price in the list is what the dice pay, and a card you can't pay for isn't there.
func TestTrialPriceAndPayment(t *testing.T) {
	b := workshopCopy(t)
	r := experiment(shelfOf(t, b, "debug"))
	r.Attach = attachment{"card", "debug_tap", 1}
	price := func(action string, times int) *trialView {
		r.Trial.Steps = nil
		r.Draft.Rule = sim.Rule{When: "before_cost", Do: action, Formula: sim.Formula{Value: "one", Times: times, Divide: 1, Cap: 10}}
		return trialOf(t, b, r).Trial
	}
	for action, want := range map[string]string{"surcharge": "3 or higher", "discount": "1 or higher"} {
		v := price(action, 1)
		tap := v.Options[optionIndex(t, v, "Test tap")]
		r.Trial.Steps = []string{tap.Key}
		after := trialOf(t, b, r).Trial
		check.ErrorIf(t, tap.Cost != want || after.Dice != v.Dice-1, "%s: it costs %q, and leaves %d of %d dice", action, tap.Cost, after.Dice, v.Dice)
	}
	dear := price("surcharge", 4) // the dice all show 4
	check.ErrorIf(t, slices.ContainsFunc(dear.Options, func(o trialOption) bool { return o.Label == "Test tap" }), "no die could pay for it")
}

func TestRuleSourceIsData(t *testing.T) {
	for text, want := range map[string]bool{
		`{add=-2,conditions={{number=1}},any=true}`: true,
		`{add=calculate(),cap=1}`:                   false,
		`{check={value="one",value="block"}}`:       false,
		`{times=multiplier}`:                        false,
	} {
		node, err := expression(text)
		if err != nil || dataOnly(node) != want {
			t.Errorf("%s: %v", text, err)
		}
	}
}

// A single call using the registered strength argument has the same form
// with either Lua quote style. Preserve every other timing or expression.
func TestStructuralHooks(t *testing.T) {
	for _, body := range []string{`{ gain('debug_mark',n,2); }`, `{block( n );}`, `{gain("debug_mark",n)}`} {
		r, ok := simpleRule("on_play", body)
		back, read := simpleRule("on_play", simpleLua(r))
		if !ok || !read || !sameRule(r, back) {
			t.Errorf("lost %s: %+v", body, r)
		}
	}
}

func TestHooksOutsideRuleEditor(t *testing.T) {
	for _, body := range []string{`{gain("debug_mark",n,"hit")}`, `{block(n),heal(n)}`, `{block(n * 2)}`, `{block(n,{check="health",op=">",threshold=1})}`, `{block(n) -- keep
	}`, `{block(calculate())}`} {
		if _, ok := simpleRule("on_play", body); ok {
			t.Errorf("rewritable as simple rule: %s", body)
		}
	}
	if _, ok := simpleRule("on_called_back", `{block(n)}`); ok {
		t.Fatal("lifecycle hook became a player rule")
	}
}
