package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"knifedrop/sim"
)

// Use two made-up classes in a disposable project.
const abilityClasses = `-- original notes
class {
  id="test_rest", name="Rester", text="Leave this alone", ability = { name = "Rest", -- inside
    description = "Gain {block}.", on_use = { block(4) } },
}
class {
  id="test_draw", name="Drawer", text="Unchanged", ability = { name = "Draw", on_use = { draw_bonus(1) } },
}
`

const roster = "test_classes.lua"

func abilityProject(t *testing.T) *builder {
	t.Helper()
	b := workshopCopy(t)
	put(t, filepath.Join(b.folder, roster), abilityClasses)
	var fragments strings.Builder // every class needs some to choose from
	for _, class := range []string{"test_rest", "test_draw"} {
		for n := range 3 {
			fmt.Fprintf(&fragments, "fragment { id = \"%s_%d\", class = \"%s\", name = \"Test\", text = \"gain block\", on_play = { block(1) } }\n", class, n, class)
		}
	}
	put(t, filepath.Join(b.folder, "test_fragments.lua"), fragments.String())
	return b
}

func newAbilityRequest(s *effectShelf) workshopRequest {
	r := experiment(s)
	r.Workspace = "game"
	q := &quickAction{Kind: "ability", Owner: "test_brace", Name: "Brace", Charges: 2, Role: "both",
		Does: []deed{{"block", []any{3.0}}, {"damage", []any{4.0, 1.0, "poison"}}}}
	r.Draft = effectDraft{ID: "ability:" + q.Owner, Name: q.Name, Quick: q}
	return r
}

func reopenAbility(t *testing.T, b *builder, id string) workshopRequest {
	t.Helper()
	s := shelfOf(t, b, "game")
	at := slices.IndexFunc(s.Quick, func(e effectEntry) bool { return e.ID == id })
	if at < 0 {
		t.Fatalf("missing %s", id)
	}
	e := s.Quick[at]
	if e.Locked != "" {
		t.Fatal(e.Locked)
	}
	r := newAbilityRequest(s)
	r.Original, r.Draft = e.Lua, e.effectDraft
	return r
}

func saveAbility(t *testing.T, b *builder, r workshopRequest) {
	t.Helper()
	if _, err := b.workshop(question{Do: "save effect", Workshop: r}); err != nil {
		t.Fatal(err)
	}
}

// An unassigned activation must be usable in a trial, without touching
// the fixture or anyone's slot. Reload to assign the same definition.
func TestAbilityLibrary(t *testing.T) {
	b := abilityProject(t)
	r := newAbilityRequest(shelfOf(t, b, "game"))
	test := trialOf(t, b, r)
	if len(test.Changes) != 1 || test.Trial.AbilityLeft != 2 || !test.Trial.Targeted {
		t.Fatalf("trial: %+v", test)
	}
	use := test.Trial.Options[optionIndex(t, test.Trial, "Use ability")]
	if use.Damage != 4 || use.Block != 3 {
		t.Fatal(use)
	}
	saveAbility(t, b, r)
	if read(t, b, roster) != abilityClasses {
		t.Fatal("unrequested assignment")
	}
	r = reopenAbility(t, b, r.Draft.ID)
	r.Attach = attachment{Kind: "class", ID: "test_rest"}
	if trialOf(t, b, r).Trial.Testing != "Rester" {
		t.Fatal("tested the wrong owner")
	}
	saveAbility(t, b, r)
	assertAbilityFight(t, b)
	checkQuickRoundTrip(t, shelfOf(t, b, "game"))
	checkReassignment(t, b)
}

// Compile from disk and use the same commands the player sends. Illegal
// targets and a second user must not spend extra charges.
func assertAbilityFight(t *testing.T, b *builder) {
	t.Helper()
	f := abilityFight(t, b, "test_rest")
	use := sim.Command{Kind: sim.UseAbility, Target: 2}
	if _, err := f.Apply(sim.Command{Kind: sim.UseAbility}); !errors.Is(err, sim.ErrNoTarget) || f.AbilityLeft() != 2 {
		t.Fatal(err)
	}
	playAbilityStep(t, f, use)
	if f.Enemies[1].Health != 96 || f.Enemies[0].Health != 100 || f.Block != 3 || f.AbilityLeft() != 1 {
		t.Fatal("wrong target, action or charge")
	}
	playAbilityStep(t, f, sim.Command{Kind: sim.EndTurn})
	use.Target = f.Enemies[1].At
	playAbilityStep(t, f, use)
	if f.AbilityLeft() != 0 || !errors.Is(f.Check(use), sim.ErrAbilityUsed) {
		t.Fatal("not exhausted")
	}
}

func abilityFight(t *testing.T, b *builder, who sim.ClassID) *sim.Fight {
	t.Helper()
	cat, err := sim.Compile(b.files(), os.DirFS(filepath.Join(b.home, "scenarios/content")))
	if err != nil {
		t.Fatal(err)
	}
	setup := sim.Setup{Health: 50, MaxHealth: 50, Class: who, Adventurer: "debug_tester", Deck: slices.Repeat([]sim.CardID{"debug_tap"}, 9)}
	f, _ := cat.NewFight(42, setup, []sim.Enemy{cat.NewEnemy("debug_target", 1), cat.NewEnemy("debug_target", 2)})
	return f
}

func playAbilityStep(t *testing.T, f *sim.Fight, c sim.Command) {
	t.Helper()
	if _, err := f.Apply(c); err != nil {
		t.Fatal(err)
	}
}

func checkReassignment(t *testing.T, b *builder) {
	t.Helper()
	r := reopenAbility(t, b, "ability:test_brace")
	r.Draft.Quick.Name = "Brace again"
	r.Draft.Quick.Charges = 3
	r.Attach = attachment{Kind: "class", ID: "test_draw"}
	saveAbility(t, b, r)
	for _, id := range []sim.ClassID{"test_rest", "test_draw"} {
		f := abilityFight(t, b, id)
		if f.AbilityLeft() != 3 || f.Who().AbilityName != "Brace again" {
			t.Fatal(id)
		}
	}
	checkRestoredAbility(t, b)
}

func checkRestoredAbility(t *testing.T, b *builder) {
	t.Helper()
	restore := reopenAbility(t, b, "ability:test_rest_original")
	restore.Attach = attachment{Kind: "class", ID: "test_rest"}
	restore.Draft.Quick.Name = "Back"
	saveAbility(t, b, restore)
	after := read(t, b, roster)
	for _, keep := range []string{"-- original notes", "-- inside", "Leave this alone", "Unchanged", "draw_bonus(1)"} {
		if !strings.Contains(after, keep) {
			t.Fatal(after)
		}
	}
	f := abilityFight(t, b, "test_rest")
	playAbilityStep(t, f, sim.Command{Kind: sim.UseAbility})
	if f.Block != 4 || f.AbilityLeft() != 0 {
		t.Fatal("could not restore previous ability")
	}
}

func TestAbilityValidation(t *testing.T) {
	b := abilityProject(t)
	s := shelfOf(t, b, "game")
	for name, change := range map[string]func(*workshopRequest){
		"empty":             func(r *workshopRequest) { r.Draft.Quick.Name = " " },
		"no actions":        func(r *workshopRequest) { r.Draft.Quick.Does = nil },
		"invalid":           func(r *workshopRequest) { r.Draft.Quick.Owner = "../outside" },
		"unknown recipient": func(r *workshopRequest) { r.Attach = attachment{Kind: "class", ID: "nobody"} },
		"debug recipient":   func(r *workshopRequest) { r.Attach = attachment{Kind: "class", ID: "debug_workshop"} },
		"zero":              func(r *workshopRequest) { r.Draft.Quick.Charges = 0 },
		"excess":            func(r *workshopRequest) { r.Draft.Quick.Charges = 100 },
		"wrong workspace":   func(r *workshopRequest) { r.Draft.Quick.Owner = "debug_brace"; r.Draft.ID = "ability:debug_brace" },
		"bad caption":       func(r *workshopRequest) { r.Draft.Quick.Description = "{unknown}" },
	} {
		t.Run(name, func(t *testing.T) {
			r := newAbilityRequest(s)
			change(&r)
			rejectAbility(t, b, r)
		})
	}
	saveAbility(t, b, newAbilityRequest(s))
	rejectAbility(t, b, newAbilityRequest(shelfOf(t, b, "game")))
}

func rejectAbility(t *testing.T, b *builder, r workshopRequest) {
	t.Helper()
	for _, do := range []string{"try effect", "save effect"} {
		if _, err := b.workshop(question{Do: do, Workshop: r}); err == nil {
			t.Fatal("accepted " + do)
		}
	}
	if shelfOf(t, b, r.Workspace).Revision != r.Revision {
		t.Fatal("a failed request changed the project")
	}
}

func TestAbilitySourceSafety(t *testing.T) {
	b := abilityProject(t)
	r := newAbilityRequest(shelfOf(t, b, "game"))
	r.Attach = attachment{Kind: "class", ID: "test_rest"}
	custom := strings.Replace(abilityClasses, "block(4)", "block(2+2)", 1)
	put(t, filepath.Join(b.folder, roster), custom)
	if _, err := b.workshop(question{Do: "save effect", Workshop: r}); !errors.Is(err, errMoved) {
		t.Fatal(err)
	}
	for _, value := range []string{"block(2+2)", "-- keep me\n block(4)"} {
		put(t, filepath.Join(b.folder, roster), strings.Replace(abilityClasses, "block(4)", value, 1))
		r.Revision = shelfOf(t, b, "game").Revision
		rejectAbility(t, b, r)
	}
}

// A new debug ability may only ever change the overlay. Exercise
// assignment and reopening without relying on a game-only fallback.
func TestDebugAbility(t *testing.T) {
	b := abilityProject(t)
	game := shelfOf(t, b, "game")
	r := newAbilityRequest(shelfOf(t, b, "debug"))
	r.Workspace = "debug"
	r.Draft.Quick.Owner = "debug_test_brace"
	r.Draft.ID = "ability:debug_test_brace"
	r.Attach = attachment{Kind: "class", ID: "test_draw"}
	rejectAbility(t, b, r)
	r.Attach.ID = "debug_workshop"
	trialOf(t, b, r)
	saveAbility(t, b, r)
	checkQuickRoundTrip(t, shelfOf(t, b, "debug"))
	if shelfOf(t, b, "game").Revision != game.Revision {
		t.Fatal("debug assignment changed the game")
	}
}

// Removing a library entry must neither clear a required slot nor delete
// a different definition when the editor has an old revision.
func TestAbilityRemoval(t *testing.T) {
	b := abilityProject(t)
	r := newAbilityRequest(shelfOf(t, b, "game"))
	saveAbility(t, b, r)
	r = reopenAbility(t, b, r.Draft.ID)
	r.RemoveAbility = true
	remove := func() error { _, err := b.workshop(question{Do: "save effect", Workshop: r}); return err }
	if err := remove(); err != nil {
		t.Fatal(err)
	}
	if err := remove(); !errors.Is(err, errMoved) {
		t.Fatal(err)
	}
	r = newAbilityRequest(shelfOf(t, b, "game"))
	r.Attach = attachment{Kind: "class", ID: "test_draw"}
	saveAbility(t, b, r)
	r = reopenAbility(t, b, r.Draft.ID)
	r.RemoveAbility = true
	before := read(t, b, roster)
	if err := remove(); err == nil {
		t.Fatal("removed an assigned ability")
	}
	if read(t, b, roster) != before {
		t.Fatal("removal changed roster")
	}
}

// Inline edits should remain inline and preserve both unrelated fields
// and default charge spelling. They use the same quick-action controls.
func TestInlineAbilityEdit(t *testing.T) {
	b := abilityProject(t)
	r := reopenAbility(t, b, "class:test_draw")
	r.Draft.Quick.Name = "A little more"
	r.Draft.Quick.Description = "Draw {bonus}."
	saveAbility(t, b, r)
	got := reopenAbility(t, b, r.Draft.ID)
	if got.Draft.Quick.Name != "A little more" || strings.Contains(got.Original, "charges") {
		t.Fatal(got.Original)
	}
	f := abilityFight(t, b, "test_draw")
	before := len(f.Hand)
	playAbilityStep(t, f, sim.Command{Kind: sim.UseAbility})
	if len(f.Hand) != before+1 || !f.Hand[before].Bonus(f.Catalog) || f.AbilityLeft() != 0 {
		t.Fatal("missing bonus draw")
	}
}

// The card can be declared after an ability in another file. Wording
// and validation both consult the catalog while reading add_to_hand.
func TestAbilityNamesLaterCard(t *testing.T) {
	b := abilityProject(t)
	put(t, filepath.Join(b.folder, "zz_ability_card.lua"), `card {id="test_late",name="Test late",class="pugilist",cost="1-6",on_use={block(1)}}`)
	r := newAbilityRequest(shelfOf(t, b, "game"))
	r.Draft.Quick.Does = []deed{{"add_to_hand", []any{"test_late", 1.0}}}
	r.Attach = attachment{Kind: "class", ID: "test_draw"}
	saveAbility(t, b, r)
	f := abilityFight(t, b, "test_draw")
	playAbilityStep(t, f, sim.Command{Kind: sim.UseAbility})
	if f.Hand[len(f.Hand)-1].ID != "test_late" {
		t.Fatal(f.Hand)
	}
}

// A realistic first turn needs cards left to draw.
func TestAbilityStartingConditions(t *testing.T) {
	b := abilityProject(t)
	r := reopenAbility(t, b, "class:test_draw")
	before := trialOf(t, b, r).Trial
	draw := before.Options[optionIndex(t, before, "Use ability")]
	r.Trial.Steps = []string{draw.Key}
	after := trialOf(t, b, r).Trial
	if after.HandSize != before.HandSize+1 || draw.ExtraCards != 1 || after.BonusCards != 1 {
		t.Fatal(after)
	}
}
