package main

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"knifedrop/internal/budget"
	"knifedrop/internal/check"
	"knifedrop/sim"
)

// cards.lua sorts before class.lua, so a conflict writing the deck must
// restore the card file and leave the other editor's work alone.
func TestNewCardAndDeckRollBackTogether(t *testing.T) {
	b := tryOut(t)
	cards, class := read(t, b, cardFile), read(t, b, classFile)
	busy := classFile + ".new"
	put(t, filepath.Join(b.folder, busy), "another edit")
	_, err := b.saveNew(aNewCard(), source{Class: "test_class", Copies: 1})
	if !errors.Is(err, fs.ErrExist) {
		t.Fatalf("wanted a conflict on the second file, got %v", err)
	}
	if read(t, b, cardFile) != cards || read(t, b, classFile) != class || read(t, b, busy) != "another edit" {
		t.Fatal("a failed deck update left partial changes")
	}
}

// Even a harmless comment can move the offsets that a card edit relies on.
func TestCardSaveRechecksAfterPlanning(t *testing.T) {
	b := tryOut(t)
	c := cardsOf(t, b)["test_hit"]
	c.Draft.Cost = `"6"`
	_, plan, err := b.change(c.Draft, c.Lua)
	if err != nil {
		t.Fatal(err)
	}
	external := "-- another edit\n" + read(t, b, c.File)
	put(t, filepath.Join(b.folder, c.File), external)
	if _, err = b.writeAll(plan); !errors.Is(err, errMoved) {
		t.Fatalf("wanted a stale edit, got %v", err)
	}
	if read(t, b, c.File) != external {
		t.Fatal("overwrote an external edit")
	}
}

// A malformed draft must fail before the first file is replaced.
func TestValidateAllFilesBeforeSave(t *testing.T) {
	b := tryOut(t)
	_, plan, err := b.add(aNewCard(), source{Class: "test_class", Copies: 1})
	if err != nil {
		t.Fatal(err)
	}
	plan.set(classFile, "class {")
	if _, err := b.writeAll(plan); err == nil {
		t.Fatal("accepted invalid Lua")
	}
	if read(t, b, cardFile) != testCards || read(t, b, classFile) != testClass {
		t.Fatal("invalid content was written")
	}
}

// A name alone cannot identify a private deck that someone edited by hand.
func TestStalePrivateDeck(t *testing.T) {
	b := tryOut(t)
	d := sixAndFour("Mine")
	p, err := b.saveDeck(d, "")
	if err != nil {
		t.Fatal(err)
	}
	was := p.Decks.Mine[0].Was
	d.Cards[0] = "test_block"
	if _, err = b.saveDeck(d, was); err != nil {
		t.Fatal(err)
	}
	before := deckFile(t, b)
	if _, err = b.saveDeck(sixAndFour("Overwritten"), was); !errors.Is(err, errMoved) {
		t.Fatal("saved over changed deck", err)
	}
	if _, err = b.removeDeck(was); !errors.Is(err, errMoved) {
		t.Fatal("removed changed deck", err)
	}
	if deckFile(t, b) != before {
		t.Fatal("changed", budget.DecksFile)
	}
}

// An export preview includes the cards being moved as well as the class.
func TestStaleExport(t *testing.T) {
	b := tryOut(t)
	deck := classDeck(t, b, []sim.CardID{"test_plain"}, nil)
	plan, err := b.planExport(deck)
	if err != nil {
		t.Fatal(err)
	}
	put(t, filepath.Join(b.folder, cardFile), "-- extra comment\n"+testCards)
	if _, err = b.export(deck, plan.Was); !errors.Is(err, errMoved) {
		t.Fatal("exported a stale preview", err)
	}
}

func TestRollbackKeepsConcurrentChanges(t *testing.T) {
	dir := t.TempDir()
	put(t, filepath.Join(dir, "old.lua"), "original")
	edit, err := beginLua(dir, ".")
	check.NoError(t, err)
	root, err := os.OpenRoot(dir)
	check.NoError(t, err)
	defer func() { check.NoError(t, root.Close()) }()
	for _, file := range []string{"new.lua", "old.lua"} {
		edit.set(file, "ours")
		put(t, filepath.Join(dir, file), "second editor")
	}
	if err := edit.rollback(root, edit.diff()); !errors.Is(err, errMoved) {
		t.Fatalf("expected a conflict, got %v", err)
	}
	for _, change := range edit.diff() {
		if data, err := root.ReadFile(change.File); err != nil || string(data) != "second editor" {
			t.Fatalf("%s: %q %v", change.File, data, err)
		}
	}
}
