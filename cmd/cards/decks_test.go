package main

import (
	"io/fs"
	"slices"
	"strings"
	"testing"

	"knifedrop/budget"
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
	return budget.Deck{Name: name, Adventurer: "test_person", Talents: []sim.TalentID{"test_class"}, Cards: cards}
}

func TestGameDecks(t *testing.T) {
	b := tryOut(t)
	p, err := b.everything()
	if err != nil || p.Decks.Problem != "" {
		t.Fatal(err, p)
	}
	if first := p.Decks.Game[0]; first.Name != "Bare hands" || first.Percent == nil || len(p.Decks.Game) != 3 || len(p.Decks.Fights) == 0 {
		t.Errorf("it should have bare hands and 2 keystones: %+v", p.Decks.Game)
	}
	// A major changes the keystone's cards, whichever order you chose them in.
	cards, err := b.dealt(budget.Deck{Talents: []sim.TalentID{"test_boxer", "test_class"}})
	if err != nil {
		t.Fatal(err)
	}
	if want := (sim.Setup{Talents: []sim.TalentID{sim.BareHands, "test_class", "test_boxer"}}).Dealt(); !sameCards(cards, want) {
		t.Errorf("got %v, want %v", cards, want)
	}
	if _, err := b.dealt(budget.Deck{Talents: []sim.TalentID{"nobody"}}); err == nil {
		t.Error("there's no such talent")
	}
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
	if again, err := b.fightWith(good, bad); err != nil || again.Result != got.Result || len(b.played) != 2 {
		t.Error("it should remember a deck that it's played, whatever it's called")
	}
}

func TestSavingDecks(t *testing.T) {
	b := tryOut(t)
	before := deckFile(t, b)
	if _, err := b.saveDeck(sixAndFour(`The "First"`), ""); err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(deckFile(t, b), before) {
		t.Error("a new deck should go at the end")
	}
	if _, err := b.saveDeck(sixAndFour(`The "First"`), ""); err == nil {
		t.Error("2 decks can't have the same name")
	}
	if _, err := b.removeDeck(`The "First"`); err != nil || deckFile(t, b) != before {
		t.Errorf("removing it should leave the file as it was: %v\n%s", err, deckFile(t, b))
	}
}

func TestChangingADeck(t *testing.T) {
	b := tryOut(t)
	if _, err := b.saveDeck(sixAndFour("First"), ""); err != nil {
		t.Fatal(err)
	}
	p, err := b.saveDeck(sixAndFour("Renamed"), "First")
	if err != nil || len(p.Decks.Mine) != 1 || p.Decks.Mine[0].Name != "Renamed" || len(p.Decks.Mine[0].Cards) != 10 {
		t.Fatalf("it should have changed the 1 deck there is: %v", err)
	}
	if _, err := b.saveDeck(sixAndFour("Again"), "Nobody"); err == nil {
		t.Error("it can't change a deck that isn't there")
	}
}

// Most of your decks start without any talents.
func TestSavingADeckWithoutTalents(t *testing.T) {
	b, d := tryOut(t), sixAndFour("Plain")
	d.Talents = nil
	p, err := b.saveDeck(d, "")
	if err != nil || len(p.Decks.Mine) != 1 || p.Decks.Mine[0].Talents == nil {
		t.Errorf("got %v, and its talents should be an empty list", err)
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
