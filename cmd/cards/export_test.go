package main

import (
	"slices"
	"strings"
	"testing"

	"knifedrop/budget"
	"knifedrop/sim"
)

// classDeck is the game's own deck, with some cards taken out and others put in.
func classDeck(t *testing.T, b *builder, out, in []sim.CardID) budget.Deck {
	t.Helper()
	p, err := b.everything()
	if err != nil {
		t.Fatal(err)
	}
	d := gameDeck(t, p).Deck
	d.Name, d.Cards = "Mine", slices.Clone(d.Cards)
	for _, id := range out {
		i := slices.Index(d.Cards, id)
		if i < 0 {
			t.Fatalf("a Test class doesn't have another %s", id)
		}
		d.Cards = slices.Delete(d.Cards, i, i+1)
	}
	d.Cards = append(d.Cards, in...)
	return d
}

func export(t *testing.T, b *builder, d budget.Deck) *page {
	t.Helper()
	plan, err := b.planExport(d)
	if err != nil {
		t.Fatal(err)
	}
	p, err := b.export(d, plan.Was)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// Whatever you change, everyone who starts as a Test class has to be dealt exactly your deck.
func TestExportingADeck(t *testing.T) {
	for name, c := range map[string]struct{ out, in []sim.CardID }{
		"another card":            {nil, []sim.CardID{"test_dodge"}},
		"fewer cards":             {[]sim.CardID{"test_jab", "test_weave"}, []sim.CardID{"test_dodge", "test_kick"}},
		"one that memories offer": {nil, []sim.CardID{"test_hit", "test_block"}},
		"more than fit on a line": {nil, slices.Repeat([]sim.CardID{"test_big_block"}, 12)},
	} {
		t.Run(name, func(t *testing.T) { checkExport(t, c.out, c.in) })
	}
}

func checkExport(t *testing.T, out, in []sim.CardID) {
	t.Helper()
	b := tryOut(t)
	d := classDeck(t, b, out, in)
	before := read(t, b, classFile)
	if got := gameDeck(t, export(t, b, d)); !sameCards(got.Cards, d.Cards) {
		t.Errorf("got %v, want %v", got.Cards, d.Cards)
	}
	_, was, _ := strings.Cut(before, "always = {")
	if _, is, _ := strings.Cut(read(t, b, classFile), "always = {"); is != was {
		t.Error("it changed something other than the class's deck")
	}
}

// The game won't load a card that you could never have. One with a class is always offered.
func TestExportingWithoutACard(t *testing.T) {
	b := tryOut(t)
	d := classDeck(t, b, []sim.CardID{"test_plain", "test_weave"}, nil)
	plan, err := b.planExport(d)
	if err != nil || !slices.Equal(plan.Offered, []string{"Test Plain"}) || len(plan.Changes) != 3 {
		t.Fatalf("an unknown memory should offer Test Plain now: %+v, %v", plan, err)
	}
	export(t, b, d)
	if got := cardsOf(t, b)["test_plain"]; got.File != memories || !strings.Contains(got.Lua, "suits = function() return 2 end") {
		t.Errorf("in %s, got %s", got.File, got.Lua)
	}
	if plan, err := b.planExport(d); err != nil || len(plan.Offered) != 0 || len(plan.Changes) != 0 {
		t.Errorf("it's all done already: %+v, %v", plan, err)
	}
}

func TestDecksThatCannotBeExported(t *testing.T) {
	b := tryOut(t)
	before := read(t, b, classFile)
	nobody := classDeck(t, b, nil, nil)
	nobody.Class = ""
	for want, d := range map[string]budget.Deck{
		"which class":                  nobody,
		"you earn Test Uppercut":       classDeck(t, b, nil, []sim.CardID{"test_uppercut"}),
		"there's no card called \"x\"": classDeck(t, b, nil, []sim.CardID{"x"}),
	} {
		if _, err := b.planExport(d); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("got %v, want something about %q", err, want)
		}
	}
	if _, err := b.export(classDeck(t, b, nil, []sim.CardID{"test_jab"}), "class {}"); err == nil {
		t.Error("it shouldn't write over a class that's changed since you looked")
	}
	if read(t, b, classFile) != before {
		t.Error("none of those should have changed the file")
	}
}
