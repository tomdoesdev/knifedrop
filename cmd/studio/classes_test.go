package main

import (
	"strings"
	"testing"
)

func openClass(t *testing.T, b *builder, id string) class {
	t.Helper()
	p, err := b.everything()
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range p.Classes {
		if c.Draft.ID == id {
			return c
		}
	}
	t.Fatalf("there's no class called %s", id)
	return class{}
}

func fragmentOf(t *testing.T, c class, id string) fragment {
	t.Helper()
	for _, f := range c.Fragments {
		if f.ID == id {
			return f
		}
	}
	t.Fatalf("there's no fragment called %s", id)
	return fragment{}
}

// changing is a fragment that you're about to change.
func (f fragment) changing() fragmentDraft {
	d := f.fragmentDraft
	d.Was = f.Lua
	return d
}

func (c class) allOpen() []fragmentDraft {
	var all []fragmentDraft
	for _, f := range c.Fragments {
		if f.Locked == "" {
			all = append(all, f.changing())
		}
	}
	return all
}

func TestReadingAClass(t *testing.T) {
	c := openClass(t, tryOut(t), "test_class")
	if c.Locked != "" || len(c.Draft.Always) != 1 || c.Draft.Always[0] != (strength{"test_spark", 1}) || !strings.Contains(c.Always, "ain 1 block") {
		t.Errorf("got %+v", c)
	}
	if rush := fragmentOf(t, c, "test_rush"); rush.Locked != "" || rush.When != "on_kill" || rush.Fits != "attack" || len(rush.Does) != 1 {
		t.Errorf("got %+v", rush)
	}
	if fist := fragmentOf(t, c, "test_fist"); fist.Locked == "" {
		t.Error("the form can't change code")
	}
}

// The form can't spoil a real class or fragment, however it's written.
func TestSavingTheSameClassChangesNothing(t *testing.T) {
	b := aCopy(t)
	p, err := b.everything()
	if err != nil || len(p.Classes) == 0 {
		t.Fatal(err)
	}
	for _, c := range p.Classes {
		d := c.Draft
		d.Fragments = c.allOpen()
		if got, err := b.tryClass(d, c.Was); err != nil || got.Problem != "" || len(got.Changes) != 0 {
			t.Errorf("%s changed by itself: %v, %+v", d.ID, err, got)
		}
	}
}

func TestChangingAClass(t *testing.T) {
	b := tryOut(t)
	c := openClass(t, b, "test_class")
	before := read(t, b, classFile)
	d := c.Draft
	d.Name, d.Always = "Better", []strength{{"test_spark", 2}, {"test_locked", 3}}
	guard := fragmentOf(t, c, "test_guard").changing()
	guard.When, guard.Text, guard.Does = "on_kill", "when this card defeats an enemy, gain 5 block", []deed{{"block", []any{5.0}}}
	d.Fragments, d.Gone = []fragmentDraft{guard}, []string{"test_rush"}
	if _, err := b.saveClass(d, c.Was); err != nil {
		t.Fatal(err)
	}
	want := strings.NewReplacer(`name = "Test class"`, `name = "Better"`, `{ test_spark = 1 }`, `{ test_spark = 2, test_locked = 3 }`).Replace(before)
	if got := read(t, b, classFile); got != want {
		t.Errorf("got\n%s", got)
	}
	text := read(t, b, fragmentsFile)
	if strings.Contains(text, "test_rush") || !strings.Contains(text, "on_kill = { block(5) },") || !strings.HasPrefix(text, "-- Three that") {
		t.Errorf("got\n%s", text)
	}
	if _, err := b.saveClass(d, c.Was); err != errClassMoved {
		t.Errorf("the page has an old copy now, so it can't save, but got %v", err)
	}
}

func TestANewFragment(t *testing.T) {
	b := tryOut(t)
	c := openClass(t, b, "test_class")
	d := c.Draft
	d.Fragments = []fragmentDraft{{ID: "new 1", Name: "Brand new", Fits: "attack", Text: "when you play this card, draw 1 card", When: "on_play", Does: []deed{{"draw", []any{1.0}}}}}
	tried, err := b.tryClass(d, c.Was)
	if err != nil || tried.Problem != "" || tried.Says["new 1"] == "" {
		t.Fatalf("%v, %+v", err, tried)
	}
	if _, err := b.saveClass(d, c.Was); err != nil {
		t.Fatal(err)
	}
	c = openClass(t, b, "test_class")
	if f := fragmentOf(t, c, "brand_new"); f.Locked != "" || f.File != fragmentsFile {
		t.Errorf("got %+v", f)
	}
	if _, err := b.saveClass(d, c.Was); err == nil || !strings.Contains(err.Error(), "already") {
		t.Errorf("there's one already, but got %v", err)
	}
}

func TestClassesThatWontWork(t *testing.T) {
	b := tryOut(t)
	c := openClass(t, b, "test_class")
	for want, change := range map[string]func(*fragmentDraft){
		"needs a name":        func(f *fragmentDraft) { f.Name = " " },
		"wording":             func(f *fragmentDraft) { f.Text = "" },
		"do something":        func(f *fragmentDraft) { f.Does = nil },
		"doesn't know":        func(f *fragmentDraft) { f.When = "on_use = os.exit() on" },
		"sort of card called": func(f *fragmentDraft) { f.Fits = "sideways" },
	} {
		d, f := c.Draft, fragmentOf(t, c, "test_guard").changing()
		change(&f)
		d.Fragments = []fragmentDraft{f}
		if _, err := b.saveClass(d, c.Was); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("got %v, want something about %q", err, want)
		}
	}
	d := c.Draft
	d.Always = []strength{{"os.exit()", 1}}
	if _, err := b.saveClass(d, c.Was); err == nil || !strings.Contains(err.Error(), "can't be an effect") {
		t.Errorf("got %v", err)
	}
}
