package main

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"knifedrop/sim"
)

func classToCreate() classDraft {
	d := classDraft{
		New: true, ID: "test_scout", Name: "Test scout", Text: "Remember \"the path\".",
		Deck: []sim.CardID{"test_hit", "test_jab", "test_hit"}, Always: []strength{{"test_spark", 2}},
	}
	for _, name := range []string{"Scout guard", "Scout insight", "Scout resolve"} {
		d.Fragments = append(d.Fragments, fragmentDraft{ID: "new " + name, Name: name, Text: "when you play this card, draw 1 card", When: "on_play", Does: []deed{{"draw", []any{1.0}}}})
	}
	return d
}

func previewClass(t *testing.T, b *builder, d classDraft) *classTrial {
	t.Helper()
	trial, err := b.tryClass(d, "")
	if err != nil || trial.Problem != "" || trial.Revision == "" || len(trial.Changes) != 3 {
		t.Fatalf("preview: %v, %+v", err, trial)
	}
	return trial
}

// Recompile the files on disk, independently of Studio's returned page.
// Existing cards, classes and adventurers must not move with a copied deck.
func TestCreateClass(t *testing.T) {
	b, d := tryOut(t), classToCreate()
	preview := previewClass(t, b, d)
	const folder = "classes/test_scout/"
	if _, err := fs.Stat(b.files(), folder+"class.lua"); !errors.Is(err, fs.ErrNotExist) {
		t.Fatal("preview created a file", err)
	}
	p, err := b.saveClass(d, preview.Revision)
	if err != nil {
		t.Fatal(err)
	}
	checkNewOptions(t, p)
	checkClassOnDisk(t, b, d)
	if read(t, b, classFile) != testClass || read(t, b, cardFile) != testCards || read(t, b, "test_adventurers.lua") != testPerson {
		t.Fatal("changed the source class or adventurer")
	}
	if _, err := b.saveClass(d, preview.Revision); err == nil {
		t.Fatal("saved twice over the same class")
	}
	editCreatedClass(t, b, d)
}

func checkClassOnDisk(t *testing.T, b *builder, d classDraft) {
	t.Helper()
	cat, err := sim.Compile(b.files())
	if err != nil {
		t.Fatal(err)
	}
	c := sim.ClassID(d.ID).Kind(cat)
	if c.Name != d.Name || c.Text != d.Text || !slices.Equal(c.Deck, d.Deck) || len(c.ID.Fragments(cat)) != 3 || !strings.Contains(c.Always, "ain 2 block") {
		t.Fatalf("wrong class on disk: %+v", c)
	}
}

func checkNewOptions(t *testing.T, p *page) {
	t.Helper()
	if !slices.ContainsFunc(p.From, func(g giver) bool { return g.ID == "test_scout" && g.Plays }) ||
		!slices.ContainsFunc(p.Decks.Game, func(g scored) bool { return g.Class == "test_scout" }) ||
		slices.Contains(p.Decks.Starters, "test_uppercut") {
		t.Fatal("missing class or chain reward offered as a starting card")
	}
}

func editCreatedClass(t *testing.T, b *builder, d classDraft) {
	t.Helper()
	was := openClass(t, b, d.ID)
	change := was.Draft
	change.Name = "Scout renamed"
	if _, err := b.saveClass(change, was.Was); err != nil {
		t.Fatal(err)
	}
	if _, err := b.saveClass(change, was.Was); !errors.Is(err, errClassMoved) {
		t.Fatal("accepted stale class", err)
	}
	card := aNewCard()
	if _, err := b.saveNew(card, source{Class: d.ID, Copies: 1}); err != nil {
		t.Fatal(err)
	}
	got := openClass(t, b, d.ID)
	if got.Draft.Name != change.Name || !slices.Contains(got.Cards, sim.CardID(idFor(card.Name))) ||
		!strings.Contains(read(t, b, "classes/test_scout/cards.lua"), idFor(card.Name)) {
		t.Fatal("new card or class name lost")
	}
}

func TestClassWithoutDeck(t *testing.T) {
	b, d := tryOut(t), classToCreate()
	d.Deck, d.Always = nil, nil
	preview := previewClass(t, b, d)
	p, err := b.saveClass(d, preview.Revision)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.ContainsFunc(p.From, func(g giver) bool { return g.ID == d.ID && !g.Plays }) ||
		slices.ContainsFunc(p.Decks.Game, func(g scored) bool { return string(g.Class) == d.ID }) {
		t.Fatal("wrong starting deck for a fragment-only class")
	}
}

func TestNewClassRejected(t *testing.T) {
	b := tryOut(t)
	for name, change := range map[string]func(*classDraft){
		"path":               func(d *classDraft) { d.ID = "../other" },
		"debug":              func(d *classDraft) { d.ID = "debug_new" },
		"taken":              func(d *classDraft) { d.ID = "test_class" },
		"passive collision":  func(d *classDraft) { d.ID = "test_glow" },
		"blank name":         func(d *classDraft) { d.Name = "  " },
		"same name":          func(d *classDraft) { d.Name = "TEST class " },
		"no text":            func(d *classDraft) { d.Text = "" },
		"short":              func(d *classDraft) { d.Fragments = d.Fragments[:2] },
		"fragment collision": func(d *classDraft) { d.Fragments[0].Name = "Test guard" },
		"unknown":            func(d *classDraft) { d.Deck = []sim.CardID{"no_such_card"} },
		"reward":             func(d *classDraft) { d.Deck = []sim.CardID{"test_uppercut"} },
		"passive":            func(d *classDraft) { d.Always = []strength{{"no_effect", 1}} },
		"repeated":           func(d *classDraft) { d.Always = append(d.Always, d.Always[0]) },
		"delete":             func(d *classDraft) { d.Gone = []string{"test_guard"} },
		"replace": func(d *classDraft) {
			d.Fragments[0] = fragmentOf(t, openClass(t, b, "test_class"), "test_guard").changing()
		},
	} {
		d := classToCreate()
		change(&d)
		trial, err := b.tryClass(d, "")
		if err == nil && trial.Problem == "" {
			t.Errorf("accepted %s", name)
		}
	}
	if read(t, b, fragmentsFile) != testFragments {
		t.Fatal("touched another class")
	}
}

// A file outside the Lua snapshot can still occupy the intended path.
func TestClassFolderConflict(t *testing.T) {
	b, d := tryOut(t), classToCreate()
	preview := previewClass(t, b, d)
	path := filepath.Join(b.folder, "classes", d.ID, "notes.txt")
	put(t, path, "keep me")
	if _, err := b.writeAll(preview.layers); !errors.Is(err, fs.ErrExist) {
		t.Fatal(err)
	}
	if _, err := b.tryClass(d, ""); err == nil {
		t.Fatal("accepted existing folder")
	}
	if text, err := os.ReadFile(path); err != nil || string(text) != "keep me" {
		t.Fatal("overwrote unrelated data", err)
	}
}

func TestClassPreviewConflict(t *testing.T) {
	b, d := tryOut(t), classToCreate()
	preview := previewClass(t, b, d)
	put(t, filepath.Join(b.folder, cardFile), testCards+"\n-- changed\n")
	if _, err := b.saveClass(d, preview.Revision); err == nil {
		t.Fatal("accepted stale preview")
	}
	if _, err := fs.Stat(b.files(), "classes/test_scout"); !errors.Is(err, fs.ErrNotExist) {
		t.Fatal("left a directory", err)
	}
}
