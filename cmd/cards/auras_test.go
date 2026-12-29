package main

import (
	"errors"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"knifedrop/internal/check"
	"knifedrop/sim"
)

// Reopen from a fresh parse. Neither the client nor its preview is
// authoritative for the next edit, especially after a workspace change.
func openAura(t *testing.T, shelf *effectShelf, id string) workshopRequest {
	t.Helper()
	for _, entry := range shelf.Statuses {
		if entry.ID == "aura:"+id {
			req := experiment(shelf)
			req.Original, req.Draft = entry.Lua, entry.effectDraft
			return req
		}
	}
	t.Fatalf("missing aura %s", id)
	return workshopRequest{}
}

func saveWorkshop(t *testing.T, b *builder, req workshopRequest) {
	t.Helper()
	if _, err := b.workshop(question{Do: "save effect", Workshop: req}); err != nil {
		t.Fatal(err)
	}
}

func TestMarkerRoundTrip(t *testing.T) {
	b := workshopCopy(t)
	const id = "trial_switch"
	r := experiment(shelfOf(t, b, "game"))
	r.Workspace = "game"
	r.Draft = effectDraft{ID: "aura:" + id, Name: "Switch", Status: &statusDraft{ID: id, Hidden: true, Max: 1, Turns: 2, More: "starts_again"}}
	preview := trialOf(t, b, r)
	check.FatalIf(t, !strings.Contains(strings.Join(preview.Trial.Hidden, " "), "Switch × 1 · for 2 turns"), "missing marker preview")
	check.FatalIf(t, shelfOf(t, b, "game").Revision != r.Revision, "preview wrote a file")
	saveWorkshop(t, b, r)
	s := shelfOf(t, b, "game")
	if !slices.ContainsFunc(s.Auras, func(a aura) bool { return a.ID == id && a.Hidden }) {
		t.Fatal("missing from the regular aura picker")
	}
	edit := openAura(t, s, id)
	edit.Workspace = "game"
	check.FatalIf(t, !edit.Draft.Status.Marker, "marker acquired behavior")
	check.FatalIf(t, len(trialOf(t, b, edit).Changes) != 0, "marker changed on reopen")
	edit.Draft.Name = "Charge"
	edit.Draft.Status.More, edit.Draft.Status.Max, edit.Draft.Status.Turns = "lasts_longer", 3, 0
	saveWorkshop(t, b, edit)
	after := openAura(t, shelfOf(t, b, "game"), id)
	if after.Draft.Name != "Charge" || !reflect.DeepEqual(after.Draft.Status, edit.Draft.Status) || strings.Contains(after.Original, "lasts =") {
		t.Fatalf("lost marker settings: %s", after.Original)
	}
	if _, err := b.workshop(question{Do: "save effect", Workshop: edit}); !errors.Is(err, errMoved) {
		t.Fatal("stale marker edit accepted")
	}
	checkMarkerTrial(t, b, id)
}

// Debug rules can use game markers, including in both a condition and
// an amount. Test the recipient on a real opponent, then replay the move.
func checkMarkerTrial(t *testing.T, b *builder, id string) {
	t.Helper()
	s := shelfOf(t, b, "debug")
	r := experiment(s)
	r.Draft.Text = ""
	r.Draft.Rule = sim.Rule{When: "on_attack", Do: "apply", Aura: sim.AuraID(id), Formula: sim.Formula{Value: "one", Times: 2, Divide: 1, Cap: 2}}
	preview := trialOf(t, b, r).Trial
	tap := preview.Options[optionIndex(t, preview, "Test tap")]
	r.Trial.Steps = []string{tap.Key}
	replayed := trialOf(t, b, r).Trial
	for _, lines := range [][]string{tap.Details, replayed.Hidden} {
		if !strings.Contains(strings.Join(lines, " "), "Rank 1 · Charge × 2") {
			t.Fatal(lines)
		}
	}
	r = experiment(s)
	r.Draft.Rule = sim.Rule{When: "on_attack", Do: "block", Formula: sim.Formula{Value: "stacks:target:" + id, Times: 1, Divide: 1, Cap: 5},
		Conditions: []sim.RuleCondition{{Value: "has:target:" + id, Op: "=", Number: 1}, {Value: "stacks:target:" + id, Op: ">=", Number: 2}}}
	r.Trial.Status, r.Trial.EnemyStatus, r.Trial.Stacks = sim.AuraID(id), true, 3
	v := trialOf(t, b, r).Trial
	if v.Options[optionIndex(t, v, "Test tap")].Block != 3 {
		t.Fatal("target condition or amount missing")
	}
}

func TestAuraEditsPreserveLua(t *testing.T) {
	b := workshopCopy(t)
	const source = `local time = 4
aura{id="debug_handmade", name="Test", lasts=time, ends="hit",
  -- Keep the hook.
  text="Recover", on_turn={recover(1)} }
`
	put(t, filepath.Join(b.home, "scenarios/content/handmade.lua"), source)
	r := openAura(t, shelfOf(t, b, "debug"), "debug_handmade")
	r.Draft.Status.Hidden = true
	r.Draft.Status.Role = "both"
	saveWorkshop(t, b, r)
	r = openAura(t, shelfOf(t, b, "debug"), "debug_handmade")
	if !r.Draft.Status.Hidden || r.Draft.Status.Ends != "hit" || !strings.Contains(r.Original, source[strings.Index(source, "lasts=time"):len(source)-1]) {
		t.Fatal(r.Original)
	}
	r.Draft.Status.Turns = 2
	if _, err := b.workshop(question{Do: "save effect", Workshop: r}); err == nil || !strings.Contains(err.Error(), "computed") {
		t.Fatal("computed duration overwritten")
	}
}

// A standalone aura seeded with a reaction must trigger it in the
// preview and again when reopened from the saved definition.
func TestHiddenAuraWithInitialEffect(t *testing.T) {
	b := workshopCopy(t)
	r := experiment(shelfOf(t, b, "debug"))
	r.Draft.Rule = sim.Rule{}
	r.Draft.Groups = []reaction{{"on_applied", nil, []deed{{"block", []any{3.0}}}}}
	saveWorkshop(t, b, r)
	const id = "debug_shield_signal"
	s := &statusDraft{ID: id, Effect: r.Draft.ID, Strength: 1, Hidden: true, Max: 1, Turns: 1}
	r = experiment(shelfOf(t, b, "debug"))
	r.Draft = effectDraft{ID: "aura:" + id, Name: "Shield signal", Status: s}
	checkTrialBlock(t, trialOf(t, b, r).Trial, 3)
	saveWorkshop(t, b, r)
	edit := openAura(t, shelfOf(t, b, "debug"), id)
	checkTrialBlock(t, trialOf(t, b, edit).Trial, 3)
}

func TestHiddenStatusAttachment(t *testing.T) {
	b := workshopCopy(t)
	r := experiment(shelfOf(t, b, "debug"))
	r.Attach = attachment{"new_status", "", 1}
	r.Status = statusDraft{Max: 1, Turns: 1, Hidden: true}
	saveWorkshop(t, b, r)
	edit := openAura(t, shelfOf(t, b, "debug"), r.Draft.ID)
	if edit.Draft.Status.Marker || !edit.Draft.Status.Hidden {
		t.Fatal(edit.Original)
	}
	v := trialOf(t, b, edit).Trial
	if v.Options[optionIndex(t, v, "Test tap")].Block != 2 {
		t.Fatal("attached reaction missing")
	}
	edit.Draft.Status.Hidden = false
	saveWorkshop(t, b, edit)
	if openAura(t, shelfOf(t, b, "debug"), r.Draft.ID).Draft.Status.Hidden {
		t.Fatal("visibility change lost")
	}
}

// The shared Barbs declaration is in the same file as its owner. Check
// both the exact splice and the result of a real command after reopening.
func TestBarbedEffects(t *testing.T) {
	b := workshopCopy(t)
	barbed := func() workshopRequest {
		r := openAura(t, shelfOf(t, b, "game"), "barbed")
		r.Workspace = "game"
		return r
	}
	r := barbed()
	original := r.Original
	before := []strength{{"barbs", 1}}
	s := r.Draft.Status
	check.FatalIf(t, s.EffectsLocked || s.Inline || !slices.Equal(s.Effects, before), "expected Barbs ×1, got %+v", s)
	check.FatalIf(t, len(trialOf(t, b, r).Changes) > 0, "no-op edit produced a change")
	want := []strength{{"barbs", 2}, {"fierce", 3}}
	r.Draft.Status.Effects = want
	preview := trialOf(t, b, r)
	check.FatalIf(t, len(preview.Changes) != 1, "unexpected changes: %v", preview.Changes)
	check.FatalIf(t, preview.Lua != strings.Replace(original, "barbs = 1", "barbs = 2, fierce = 3", 1), "unexpected edit: %s", preview.Lua)
	saveWorkshop(t, b, r)
	next := barbed()
	check.FatalIf(t, !slices.Equal(next.Draft.Status.Effects, want), "wrong mapping: %v", next.Draft.Status.Effects)
	after := trialOf(t, b, next)
	if len(after.Changes) != 0 || !strings.Contains(after.AuraText, "Bleeding 2") {
		t.Fatal(after.Lua, after.AuraText)
	}
	for _, fight := range []*trialView{preview.Trial, after.Trial} {
		tap := fight.Options[optionIndex(t, fight, "Test tap")]
		if tap.Damage != 6 || !strings.Contains(strings.Join(tap.Details, " "), "Bleeding") {
			t.Fatal(tap)
		}
	}
	next.Draft.Status.Effects = before
	saveWorkshop(t, b, next)
	check.FatalIf(t, barbed().Original != original, "removing the added effect didn't restore the original")
}

func TestAuraEffectsValidation(t *testing.T) {
	b := workshopCopy(t)
	r := openAura(t, shelfOf(t, b, "game"), "barbed")
	r.Workspace = "game"
	for _, links := range [][]strength{
		{}, {{"fierce", 0}}, {{"barbs", -1}}, {{"barbs", 100}}, {{"fierce", 1}, {"fierce", 2}},
		{{"bleeding", 1}}, {{"bleeding", 3}}, {{"unknown_effect", 1}}, {{"barbs, fierce", 1}}, {{"debug_relentless", 1}},
	} {
		r.Draft.Status.Effects = links
		if _, err := b.workshop(question{Do: "save effect", Workshop: r}); err == nil || errors.Is(err, errMoved) {
			t.Fatalf("invalid links %v: %v", links, err)
		}
	}
	// A missing list on an older draft keeps the links. An empty list
	// explicitly removes them, provided the resulting marker is hidden.
	r.Draft.Status.Effects = nil
	if len(trialOf(t, b, r).Changes) != 0 {
		t.Fatal("old draft changed the mapping")
	}
	r.Draft.Status.Effects = []strength{}
	r.Draft.Status.Hidden = true
	saveWorkshop(t, b, r)
	marker := openAura(t, shelfOf(t, b, "game"), "barbed")
	if !marker.Draft.Status.Marker {
		t.Fatal(marker.Original)
	}
	marker.Workspace = "game"
	marker.Draft.Status.Hidden = false
	marker.Draft.Status.Effects = []strength{{"barbs", 1}}
	saveWorkshop(t, b, marker)
}

func TestAuraEffectSourceProtection(t *testing.T) {
	b := workshopCopy(t)
	const source = `local amount=3
aura { id="debug_calculated", name="Calculated", effects={fierce=amount} }
aura { id="debug_hand", name="Handmade", effects={
  aegis=true, -- keep this note
  fierce -- keep between
     = 1, mending=2
}, text="Gain block", on_turn={ block(2) } }
`
	put(t, filepath.Join(b.home, "scenarios/content/hand.lua"), source)
	shelf := shelfOf(t, b, "debug")
	r := openAura(t, shelf, "debug_calculated")
	if s := r.Draft.Status; !s.EffectsLocked || !slices.Equal(s.Effects, []strength{{"fierce", 3}}) {
		t.Fatal(s)
	}
	r.Draft.Status.Turns = 4
	if text := trialOf(t, b, r).Lua; !strings.Contains(text, "effects={fierce=amount}") {
		t.Fatal(text)
	}
	r.Draft.Status.Effects[0].N = 1
	r.Draft.Status.EffectsLocked = false
	if _, err := b.workshop(question{Do: "save effect", Workshop: r}); err == nil {
		t.Fatal("computed effect overwritten")
	}
	r = openAura(t, shelf, "debug_hand")
	check.FatalIf(t, !r.Draft.Status.Inline || r.Draft.Status.Effects[0].N != 1, "missing hooks or effect: %+v", r.Draft.Status)
	r.Draft.Status.Effects = []strength{{"aegis", 1}, {"fierce", 4}}
	saveWorkshop(t, b, r)
	r = openAura(t, shelfOf(t, b, "debug"), "debug_hand")
	for _, part := range []string{"aegis=true, -- keep this note", "fierce -- keep between\n     = 4", `text="Gain block", on_turn={ block(2) }`} {
		check.FatalIf(t, !strings.Contains(r.Original, part), "lost %q in %s", part, r.Original)
	}
	r.Draft.Status.Effects = []strength{}
	saveWorkshop(t, b, r)
	after := openAura(t, shelfOf(t, b, "debug"), "debug_hand")
	check.FatalIf(t, after.Draft.Status.Marker || !after.Draft.Status.Inline, "lost custom hooks in %s", after.Original)
}

func TestCompiledEffectAndAuraIdentity(t *testing.T) {
	b := workshopCopy(t)
	made := shelfOf(t, b, "debug") // a function writes these, so there's nothing in the file to edit
	for _, id := range []string{"debug_wolf_fades", "debug_bear_fades"} {
		check.ErrorIf(t, !slices.ContainsFunc(made.Entries, func(e effectEntry) bool { return e.ID == id && e.Name != "" && e.Locked != "" && e.TagsLocked }), "%s not present as read-only", id)
	}
	shelf := shelfOf(t, b, "game")
	r := experiment(shelf)
	r.Workspace = "game"
	r.Draft = effectDraft{ID: "aura:pip", Name: "Pip mark", Status: &statusDraft{ID: "pip", Tags: []string{"signal"}, Max: 1, Turns: 2, Effects: []strength{{"barbs", 1}}}}
	saveWorkshop(t, b, r)
	for _, hidden := range []bool{true, false} {
		r = openAura(t, shelfOf(t, b, "game"), "pip")
		r.Workspace = "game"
		r.Draft.Status.Hidden = hidden
		saveWorkshop(t, b, r)
		cat, err := sim.Compile(b.files())
		check.NoError(t, err)
		fresh := shelfOf(t, b, "game")
		check.FatalIf(t, !slices.ContainsFunc(fresh.Auras, func(a aura) bool { return a.ID == "pip" }) || slices.Contains(cat.EveryAura(), "pip") == hidden || !slices.Contains(fresh.Tags["aura"], "signal"), "lost aura on visibility change %v", hidden)
	}
}

// Both shelf entries refer to one source block. Exercise each editor
// through the same revision and transaction paths used by the browser.
func TestPairedAuraRoundTrip(t *testing.T) {
	b := workshopCopy(t)
	const source = `local settings = { lasts=1 }
local optional = nil
effect{id="debug_optional_pair",name="Optional",text="?",adds="damage_dealt",aura=optional}
aura{id="debug_separate",name="Separate",effects={debug_pair=2}}
effect{id="debug_separate",name="Separate",text="?",adds="damage_dealt",aura=optional}
effect{id="debug_computed_pair",name="Other",text="?",adds="damage_dealt",aura=settings}
effect{id="debug_pair", name="Paired", tags={"keep"}, text="gain block",
  on_play={block(n)}, aura={ -- keep this
  }}
`
	put(t, filepath.Join(b.home, "scenarios/content/paired.lua"), source)
	s := shelfOf(t, b, "debug")
	check.FatalIf(t, slices.ContainsFunc(s.Statuses, func(e effectEntry) bool { return e.ID == "aura:debug_optional_pair" }), "registered absent aura")
	check.FatalIf(t, openAura(t, s, "debug_separate").Draft.Status.Paired, "lost separate declaration")
	r := openAura(t, s, "debug_pair")
	check.FatalIf(t, !r.Draft.Status.EffectsLocked || !slices.Equal(r.Draft.Status.Effects, []strength{{"debug_pair", 1}}), "missing fixed link")
	check.FatalIf(t, openAura(t, s, "debug_computed_pair").Draft.Status.Turns != 1, "missing computed aura")
	r.Draft.Name = "New name"
	r.Draft.Status.Turns = 2
	r.Draft.Status.Tags = []string{"nested"}
	saveWorkshop(t, b, r)
	s = shelfOf(t, b, "debug")
	for _, e := range s.Entries {
		if e.ID != "debug_pair" {
			continue
		}
		check.FatalIf(t, e.Name != "New name" || e.Locked != "" || !slices.Equal(e.Tags, []string{"keep"}), "lost effect: %+v", e)
		change := experiment(s)
		change.Draft, change.Original = e.effectDraft, e.Lua
		change.Draft.Rule.Times = 2
		saveWorkshop(t, b, change)
	}
	r = openAura(t, shelfOf(t, b, "debug"), "debug_pair")
	check.FatalIf(t, r.Draft.Status.Turns != 2 || !slices.Equal(r.Draft.Status.Tags, []string{"nested"}) || !strings.Contains(r.Original, "-- keep this") || !strings.Contains(r.Original, "times = 2"), "lost source: %s", r.Original)
	r.TagsOnly = true
	r.Draft.Status.Tags = []string{"updated"}
	saveWorkshop(t, b, r)
	r = openAura(t, shelfOf(t, b, "debug"), "debug_pair")
	check.FatalIf(t, !slices.Equal(r.Draft.Status.Tags, []string{"updated"}) || !strings.Contains(r.Original, `tags={"keep"}`), "overwrote effect tags: %s", r.Original)
	r.Draft.Status.Effects[0].N = 2
	_, err := b.workshop(question{Do: "save effect", Workshop: r})
	check.ErrorIf(t, err == nil, "edited the fixed strength")
}
