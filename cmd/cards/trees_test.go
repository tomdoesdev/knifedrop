package main

import (
	"maps"
	"slices"
	"strings"
	"testing"

	"knifedrop/sim"
)

func openTree(t *testing.T, b *builder, id string) tree {
	t.Helper()
	p, err := b.everything()
	if err != nil {
		t.Fatal(err)
	}
	i := slices.IndexFunc(p.Trees, func(one tree) bool { return one.Draft.ID == id })
	if i < 0 {
		t.Fatalf("there's no %s", id)
	}
	return p.Trees[i]
}

func (d *treeDraft) find(t *testing.T, id string) *talentDraft {
	t.Helper()
	i := slices.IndexFunc(d.Talents, func(one talentDraft) bool { return one.ID == id })
	if i < 0 {
		t.Fatalf("there's no %s", id)
	}
	return &d.Talents[i]
}

// saveTest saves the test tree, and returns how its file changed.
func saveTest(t *testing.T, b *builder, change func(*treeDraft)) (before, after string) {
	t.Helper()
	one := openTree(t, b, "test_tree")
	before = read(t, b, testTreeFile)
	d := one.Draft
	change(&d)
	if _, err := b.saveTree(d, one.Was); err != nil {
		t.Fatal(err)
	}
	return before, read(t, b, testTreeFile)
}

// Opening a tree and saving it can't change it, whatever's in it.
func TestSavingTheSameTreeChangesNothing(t *testing.T) {
	t.Run("in the game", func(t *testing.T) { checkSameTrees(t, aCopy(t)) })
	t.Run("made up", func(t *testing.T) { checkSameTrees(t, tryOut(t)) })
}

func checkSameTrees(t *testing.T, b *builder) {
	t.Helper()
	p, err := b.everything()
	if err != nil {
		t.Fatal(err)
	}
	for _, one := range p.Trees {
		got, err := b.tryTree(one.Draft, one.Was)
		if err != nil || got.Problem != "" || len(got.Changes) > 0 {
			t.Errorf("%s changed by itself: %+v, %v", one.Draft.ID, got, err)
		}
	}
}

func TestSavingTheSameEffectChangesNothing(t *testing.T) {
	p, err := aCopy(t).everything()
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range slices.DeleteFunc(p.Effects, func(e effect) bool { return e.Locked != "" }) {
		if same, err := again(e.Lua).changeEffect(e.effectDraft); err != nil || same != e.Lua {
			t.Errorf("%s changed by itself: %v\n%s", e.ID, err, same)
		}
	}
}

// Only the parts you changed are written again, so notes and spacing stay.
func TestChangingATree(t *testing.T) {
	for name, c := range map[string]struct {
		change  func(*testing.T, *treeDraft)
		was, is string
	}{
		"its wording": {func(_ *testing.T, d *treeDraft) { d.Text = "New words" }, `text = "For tests"`, `text = "New words"`},
		"a name":      {func(t *testing.T, d *treeDraft) { d.find(t, "test_first").Name = "Start" }, `name = "Test first"`, `name = "Start"`},
		"how strong":  {func(t *testing.T, d *treeDraft) { d.find(t, "test_first").Effects[0].N = 5 }, `test_spark = 2`, `test_spark = 5`},
		"where one leads": {func(t *testing.T, d *treeDraft) {
			d.find(t, "test_key").Paths["test_first"] = []string{"test_shield", "test_second"}
		}, `{ "test_second", "test_shield" }`, `{ "test_shield", "test_second" }`},
		"a list that two of them use": {func(t *testing.T, d *treeDraft) {
			for _, id := range []string{"test_second", "test_shield"} {
				d.find(t, "test_key").Paths[id] = []string{"test_other", "test_third"}
			}
		}, `local third = { "test_third", "test_other" }`, `local third = { "test_other", "test_third" }`},
		"a list for only one of them": {func(t *testing.T, d *treeDraft) {
			d.find(t, "test_key").Paths["test_shield"] = []string{"test_other"}
		}, `test_shield = third`, `test_shield = { "test_other" }`},
	} {
		t.Run(name, func(t *testing.T) {
			before, after := saveTest(t, tryOut(t), func(d *treeDraft) { c.change(t, d) })
			if want := strings.Replace(before, c.was, c.is, 1); after != want || after == before {
				t.Errorf("got\n%s", after)
			}
		})
	}
}

func TestAddingATalentAndAnEffect(t *testing.T) {
	b := tryOut(t)
	_, after := saveTest(t, b, func(d *treeDraft) {
		d.Talents = append(d.Talents, talentDraft{ID: "new1", New: true, Name: "Big Finish!", Cards: []string{"test_hit"}, Effects: []strength{{"new2", 3}}})
		d.Effects = []effectDraft{{ID: "new2", Name: "Test wind", Text: "when a fight starts, gain {n} block", When: "on_fight_start", Once: true, Does: []deed{{"block", []any{"n"}}}}}
		d.Minors = append(d.Minors, "new1")
	})
	for _, want := range []string{
		`minors = { "test_minor", "big_finish" }`,
		"talent {\n  id = \"big_finish\", name = \"Big Finish!\",\n  cards = { \"test_hit\" },\n  effects = { test_wind = 3 },\n}",
		"on_fight_start = { block(n) }",
	} {
		if !strings.Contains(after, want) {
			t.Errorf("there's no %s in\n%s", want, after)
		}
	}
	if got := sim.TalentID("big_finish").Kind(); got.Name != "Big Finish!" || !strings.Contains(got.Text, "gain 3 block") {
		t.Errorf("the game thinks it's %+v", got)
	}
}

func TestAddingAMajorAndAKeystone(t *testing.T) {
	b := tryOut(t)
	saveTest(t, b, func(d *treeDraft) {
		key := d.find(t, "test_key")
		key.Paths["test_second"] = append(slices.Clone(key.Paths["test_second"]), "new1")
		other := *key
		other.ID, other.New, other.Name, other.Cards = "new2", true, "Another key", []string{"test_block"}
		other.Paths = maps.Clone(key.Paths)
		d.Talents = append(d.Talents, talentDraft{ID: "new1", New: true, Name: "Last one", Cards: []string{"test_hits"}}, other)
		d.Keystones = append(d.Keystones, "new2")
	})
	if got := sim.TalentID("another_key").Kind(); !slices.Contains(got.Paths["test_second"], "last_one") || len(got.Majors) != 1 {
		t.Errorf("the new keystone leads to %+v", got)
	}
}

// A card that nothing else gives you goes to the unknown memories.
func TestDeletingATalent(t *testing.T) {
	b := tryOut(t)
	one := openTree(t, b, "test_tree")
	d := one.Draft
	d.Minors = nil
	d.Talents = slices.DeleteFunc(d.Talents, func(one talentDraft) bool { return one.ID == "test_minor" })
	d.find(t, "test_key").Cards = []string{"test_hit"}
	got, err := b.tryTree(d, one.Was)
	if err != nil || got.Problem != "" || !slices.Equal(got.Offered, []string{"Test Taught"}) {
		t.Fatalf("got %+v, %v", got, err)
	}
	if _, err := b.saveTree(d, one.Was); err != nil {
		t.Fatal(err)
	}
	if after := read(t, b, testTreeFile); strings.Contains(after, "test_minor") || strings.Contains(after, "test_taught") {
		t.Errorf("some of it's still there:\n%s", after)
	}
}

func TestTreesThatCannotBeSaved(t *testing.T) {
	b := tryOut(t)
	one := openTree(t, b, "test_tree")
	before := read(t, b, testTreeFile)
	for name, change := range map[string]func(*treeDraft){
		"a path that goes nowhere": func(d *treeDraft) { delete(d.find(t, "test_key").Paths, "test_second") },
		"a talent nothing leads to": func(d *treeDraft) {
			d.Talents = append(d.Talents, talentDraft{ID: "new1", New: true, Name: "Lost", Cards: []string{"test_hit"}})
		},
		"a name that's taken": func(d *treeDraft) {
			d.Talents = append(d.Talents, talentDraft{ID: "new1", New: true, Name: "Test first"})
			d.Minors = append(slices.Clone(d.Minors), "new1")
		},
		"code for an ID": func(d *treeDraft) {
			d.find(t, "test_first").Effects = []strength{{"x = 1 } os.exit() --", 1}}
		},
	} {
		fresh := openTree(t, b, "test_tree").Draft // because these change it
		change(&fresh)
		if _, err := b.saveTree(fresh, one.Was); err == nil {
			t.Errorf("it saved %s", name)
		}
	}
	if _, err := b.saveTree(one.Draft, "something else"); err == nil {
		t.Error("it wrote over a tree that's changed since you opened it")
	}
	if read(t, b, testTreeFile) != before {
		t.Error("none of those should have changed the file")
	}
}

func TestChangingAnEffect(t *testing.T) {
	b := tryOut(t)
	p, err := b.everything()
	if err != nil {
		t.Fatal(err)
	}
	find := func(id string) effect {
		return p.Effects[slices.IndexFunc(p.Effects, func(e effect) bool { return e.ID == id })]
	}
	if got := find("test_locked"); got.Locked == "" {
		t.Error("the form can't change code")
	}
	_, after := saveTest(t, b, func(d *treeDraft) {
		e := find("test_spark")
		e.Was, e.When, e.Once = e.Lua, "on_turn", true
		e.Does = append(e.Does, deed{"gain", []any{"test_glow", "n"}})
		d.Effects = []effectDraft{e.effectDraft}
	})
	if !strings.Contains(after, `on_turn = { recover(n), gain("test_glow", n) }`) || strings.Contains(after, "on_kill") || !strings.Contains(after, "once_a_turn = true") {
		t.Errorf("got\n%s", after)
	}
}
