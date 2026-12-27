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
	cards, err := b.dealt(budget.Deck{Talents: []sim.TalentID{"test_class"}})
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range out {
		i := slices.Index(cards, id)
		if i < 0 {
			t.Fatalf("a Test class doesn't have another %s", id)
		}
		cards = slices.Delete(cards, i, i+1)
	}
	return budget.Deck{Name: "Mine", Adventurer: "test_person", Talents: []sim.TalentID{"test_class"}, Cards: append(cards, in...)}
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

// Whatever you change, a new Test class has to be dealt exactly your deck.
func TestExportingAClass(t *testing.T) {
	for name, c := range map[string]struct{ out, in []sim.CardID }{
		"another card":            {nil, []sim.CardID{"test_dodge"}},
		"fewer of a swapped card": {[]sim.CardID{"test_jab", "test_weave"}, []sim.CardID{"test_dodge", "test_kick"}},
		"a card it used to lose":  {nil, []sim.CardID{"test_shut"}},
		"a card it used to swap":  {[]sim.CardID{"test_weave"}, []sim.CardID{"test_sweep"}},
		"one of the old punches":  {nil, []sim.CardID{"test_punch"}},
		"one that memories offer": {nil, []sim.CardID{"test_hit", "test_block"}},
	} {
		t.Run(name, func(t *testing.T) { checkExport(t, c.out, c.in) })
	}
}

func checkExport(t *testing.T, out, in []sim.CardID) {
	t.Helper()
	b := tryOut(t)
	d := classDeck(t, b, out, in)
	before := read(t, b, classFile)
	export(t, b, d)
	got, err := b.dealt(budget.Deck{Talents: d.Talents})
	if err != nil || !sameCards(got, d.Cards) {
		t.Errorf("got %v, want %v: %v", got, d.Cards, err)
	}
	_, was, _ := strings.Cut(before, "effects = {")
	if _, is, _ := strings.Cut(read(t, b, classFile), "effects = {"); is != was {
		t.Error("it changed something other than the talent's cards")
	}
}

// The game won't load a card that you could never have.
func TestExportingWithoutACard(t *testing.T) {
	b := tryOut(t)
	d := classDeck(t, b, []sim.CardID{"test_weave"}, nil)
	plan, err := b.planExport(d)
	if err != nil || !slices.Equal(plan.Offered, []string{sim.CardID("test_weave").Kind().Name}) || len(plan.Changes) != 3 {
		t.Fatalf("an unknown memory should offer Test Weave now: %+v, %v", plan, err)
	}
	export(t, b, d)
	if got := cardsOf(t, b)["test_weave"]; got.File != memories || !strings.Contains(got.Lua, "suits = function() return 2 end") {
		t.Errorf("in %s, got %s", got.File, got.Lua)
	}
	if plan, err := b.planExport(d); err != nil || len(plan.Offered) != 0 {
		t.Errorf("it's offered already: %+v, %v", plan, err)
	}
}

// Someone else has to be able to read what changed.
func TestExportingChangesLittle(t *testing.T) {
	b := tryOut(t)
	before := read(t, b, classFile)
	export(t, b, classDeck(t, b, nil, []sim.CardID{"test_dodge"}))
	want := strings.Replace(before, `"test_kick" },`, `"test_kick", "test_dodge" },`, 1)
	if got := read(t, b, classFile); got != want || got == before {
		t.Errorf("it should only add a Test Dodge, but got\n%s", got)
	}
}

func TestExportingToAClassWithoutSwaps(t *testing.T) {
	b := tryOut(t)
	cards, err := b.dealt(budget.Deck{Talents: []sim.TalentID{"test_key"}})
	if err != nil {
		t.Fatal(err)
	}
	d := budget.Deck{Name: "Mine", Adventurer: "test_person", Talents: []sim.TalentID{"test_key"}}
	d.Cards = append(slices.DeleteFunc(cards, func(id sim.CardID) bool { return id == "test_sweep" }), "test_jab")
	export(t, b, d)
	if got, err := b.dealt(d); err != nil || !sameCards(got, d.Cards) {
		t.Errorf("got %v, %v", got, err)
	}
}

func TestExportingTheStartingDeck(t *testing.T) {
	b := tryOut(t)
	before := read(t, b, startFile)
	bad := sixAndFour("Mine")
	bad.Talents = nil
	if _, err := b.planExport(bad); err == nil || !strings.Contains(err.Error(), "nobody starts with") {
		t.Errorf("a Test class trades cards that this doesn't have, but got %v", err)
	}
	d := budget.Deck{Name: "Mine", Adventurer: "test_person", Cards: append(slices.Clone(sim.StartingDeck()), "test_jab")}
	if p := export(t, b, d); !slices.Contains(p.Decks.Game[0].Cards, "test_jab") {
		t.Fatal("everyone should start with a Test Jab now")
	}
	want := strings.Replace(before, `"test_shut" }`, `"test_shut", "test_jab" }`, 1)
	if got := read(t, b, startFile); got != want || got == before {
		t.Errorf("it should only change the list of cards, but got\n%s", got)
	}
}

func TestDecksThatCannotBeExported(t *testing.T) {
	b := tryOut(t)
	before := read(t, b, classFile)
	boxer := classDeck(t, b, nil, nil)
	boxer.Talents = append(boxer.Talents, "test_boxer")
	for want, d := range map[string]budget.Deck{
		"just a keystone": boxer,
		"takes out or swaps " + sim.CardID("test_flurry").Kind().Name: classDeck(t, b, []sim.CardID{"test_flurry", "test_flurry"}, nil),
		"you earn " + sim.CardID("test_uppercut").Kind().Name:         classDeck(t, b, nil, []sim.CardID{"test_uppercut"}),
		"there's no card called \"x\"":                                classDeck(t, b, nil, []sim.CardID{"x"}),
	} {
		if _, err := b.planExport(d); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("got %v, want something about %q", err, want)
		}
	}
	if _, err := b.export(classDeck(t, b, nil, []sim.CardID{"test_jab"}), "talent {}"); err == nil {
		t.Error("it shouldn't write over a talent that's changed since you looked")
	}
	if read(t, b, classFile) != before {
		t.Error("none of those should have changed the file")
	}
}
