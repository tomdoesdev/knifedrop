package main

import (
	"io/fs"
	"slices"
	"strings"
	"testing"

	"knifedrop/internal/budget"
	"knifedrop/sim"
)

func deckFile(t *testing.T, b *builder) string {
	t.Helper()
	text, err := fs.ReadFile(b.prices(), budget.DecksFile)
	if err != nil {
		t.Fatal(err)
	}
	return string(text)
}

func sixAndFour(name string) budget.Deck {
	cards := slices.Concat(slices.Repeat([]sim.CardID{"test_hit"}, 6), slices.Repeat([]sim.CardID{"test_big_block"}, 4))
	return budget.Deck{Name: name, Adventurer: "test_person", Class: "test_class", Cards: cards}
}

func TestGameDecks(t *testing.T) {
	p, err := tryOut(t).everything()
	if err != nil || p.Decks.Problem != "" {
		t.Fatal(err, p)
	}
	if got := gameDeck(t, p); got.Name != "Test class" || got.Percent == nil || got.Adventurer != "test_person" || len(got.Cards) != 8 {
		t.Errorf("got %+v", got)
	}
	if noDeck := slices.ContainsFunc(p.Decks.Game, func(d scored) bool { return len(d.Cards) == 0 }); noDeck || len(p.Decks.Fights) == 0 {
		t.Errorf("only a class that you can start as has a deck: %+v", p.Decks.Game)
	}
}

func gameDeck(t *testing.T, p *page) scored {
	t.Helper()
	i := slices.IndexFunc(p.Decks.Game, func(d scored) bool { return d.Class == "test_class" })
	if i < 0 {
		t.Fatal("a Test class has no deck")
	}
	return p.Decks.Game[i]
}

func TestTryingDecks(t *testing.T) {
	b := tryOut(t)
	got, err := b.tryDeck(sixAndFour("A"), budget.Deck{})
	if err != nil {
		t.Fatal(err)
	}
	if got.Size != 10 || got.Lean != budget.Attacks || got.Percent == nil || got.More["test_hit"] == nil {
		t.Errorf("got %+v", got)
	}
	if _, ok := got.More["strain"]; ok {
		t.Error("you can't choose to have Strain")
	}
	if _, err := b.tryDeck(budget.Deck{Name: "A", Adventurer: "test_person"}, budget.Deck{}); err == nil {
		t.Error("a deck needs cards")
	}
}

// The page says what your changes did, next to the deck they started from.
func TestWhatYourChangesDid(t *testing.T) {
	b := tryOut(t)
	was, is := sixAndFour("A"), sixAndFour("A")
	is.Cards = append(is.Cards, "test_hits")
	got, err := b.tryDeck(is, was)
	if err != nil {
		t.Fatal(err)
	}
	if got.Before == nil || got.Before.Size != 10 || got.Since == nil || got.Since.By >= 0 || got.Since.Why != budget.WorseDraws {
		t.Errorf("Test Hits should make a draw worth less: %+v, %+v", got.Before, got.Since)
	}
	if got, err := b.tryDeck(is, budget.Deck{}); err != nil || got.Before != nil || got.Since != nil {
		t.Errorf("a new deck has nothing to compare with: %+v, %v", got, err)
	}
}

func TestFightingWithDecks(t *testing.T) {
	b := tryOut(t)
	good, bad := sixAndFour("A"), sixAndFour("B")
	bad.Cards = slices.Repeat([]sim.CardID{"test_block"}, 6)
	bad.Cards = append(bad.Cards, "test_hit", "test_hit")
	got, err := b.fightWith(good, bad)
	if err != nil || !got.Saves.Sure || got.Saves.Saves <= 0 {
		t.Fatalf("got %+v, %v", got, err)
	}
	good.Name = "C"
	if again, err := b.fightWith(good, bad); err != nil || again.Result != got.Result || again.Against != got.Against {
		t.Error("it should remember a deck that it's played, whatever it's called")
	}
}

func TestOwnClassSharesTrial(t *testing.T) {
	b := tryOut(t)
	explicit := sixAndFour("Test class")
	implicit := explicit
	implicit.Class = ""
	got, err := b.fightWith(explicit, implicit)
	if err != nil || got.Result != got.Against {
		t.Fatalf("equivalent decks should share a trial: %v", err)
	}
}

func TestSavingDecks(t *testing.T) {
	b := tryOut(t)
	before := deckFile(t, b)
	page, err := b.saveDeck(sixAndFour(`The "First"`), "")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(deckFile(t, b), before) {
		t.Error("a new deck should go at the end")
	}
	if _, err := b.saveDeck(sixAndFour(`The "First"`), ""); err == nil {
		t.Error("2 decks can't have the same name")
	}
	if _, err := b.removeDeck(page.Decks.Mine[0].Was); err != nil || deckFile(t, b) != before {
		t.Errorf("removing it should leave the file as it was: %v\n%s", err, deckFile(t, b))
	}
}

func TestChangingADeck(t *testing.T) {
	b := tryOut(t)
	before, err := b.saveDeck(sixAndFour("First"), "")
	if err != nil {
		t.Fatal(err)
	}
	p, err := b.saveDeck(sixAndFour("Renamed"), before.Decks.Mine[0].Was)
	if err != nil || len(p.Decks.Mine) != 1 || p.Decks.Mine[0].Name != "Renamed" || len(p.Decks.Mine[0].Cards) != 10 {
		t.Fatalf("it should have changed the 1 deck there is: %v", err)
	}
	if _, err := b.saveDeck(sixAndFour("Again"), "Nobody"); err == nil {
		t.Error("it can't change a deck that isn't there")
	}
}

func TestSavingADeckWithoutAClass(t *testing.T) {
	b, d := tryOut(t), sixAndFour("Plain")
	d.Class = ""
	if p, err := b.saveDeck(d, ""); err != nil || len(p.Decks.Mine) != 1 || p.Decks.Mine[0].Class != "" {
		t.Errorf("got %v", err)
	}
}

// If you've made a mistake in decks.lua, the rest of the builder still has to work.
func TestMistakesInDecks(t *testing.T) {
	b := tryOut(t)
	if err := replace(b.home+"/"+budget.DecksFile, `deck { name = "A" }`); err != nil {
		t.Fatal(err)
	}
	p, err := b.everything()
	if err != nil || p.Decks.Problem == "" || len(p.Decks.Game) == 0 || len(p.Cards) == 0 {
		t.Errorf("got %+v, %v", p, err)
	}
}
