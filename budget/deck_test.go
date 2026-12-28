package budget

import (
	"math"
	"os"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"knifedrop/sim"
)

var testRules = Rules{Lopsided: 1.5, DudAbove: 10, WeakLink: 2}

func deckOf(counts ...any) Deck {
	d := Deck{Name: "Test", Adventurer: "debug_marta"}
	for i := 0; i < len(counts); i += 2 {
		d.Cards = append(d.Cards, slices.Repeat([]sim.CardID{sim.CardID(counts[i].(string))}, counts[i+1].(int))...)
	}
	return d
}

func near(got, want float64) bool { return math.Abs(got-want) < .05 }

func realPrices(t *testing.T) *Prices {
	t.Helper()
	cat := loadCards(t)
	p, err := read(cat, testPrices)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// Marta gets back 1 exertion, and 1 for each of the 3 cards she'd usually leave. So a turn on budget
// is 4 exertion, at 10 points each.
func TestDeckPower(t *testing.T) {
	p := realPrices(t)
	for _, want := range []struct {
		deck         Deck
		plays, power float64
		short        string
		verdict      Verdict
	}{
		{deckOf("test_blows", 10), 3, 18, "", Weak},                 // she can pay for 3 cards of 6 points
		{deckOf("test_strike", 10), 3, 45, "", Fine},                // she can pay for 3, and each is a bit over budget
		{deckOf("test_loud", 10), 2, 32, "", Fine},                  // it costs 2, so she can only pay for 2
		{deckOf("test_loud", 5, "test_free", 5), 3, 99, "", Strong}, // half cost nothing
		{deckOf("test_loud", 10, "test_push", 3), 2, 32, "", Fine},  // there's no price for a push, so it's left out
		{deckOf("test_free", 10), 5, 250, Draws, Strong},            // she could pay for 6, but only draws 5
		{deckOf("test_push", 3), 0, 0, "", Unknown},
	} {
		s := p.ScoreDeck(want.deck, testRules)
		if !near(s.Plays, want.plays) || !near(s.Points, want.power) || s.Budget != 40 || s.Short != want.short || s.Verdict != want.verdict {
			t.Errorf("%v: got %+v, want %+v", want.deck.Cards, s, want)
		}
	}
}

// Dear cards are good for a draw, but you can't keep playing them.
func TestDearDecksRunOutOfExertion(t *testing.T) {
	p := realPrices(t)
	s := p.ScoreDeck(deckOf("debug_loud_hit", 10), testRules) // it costs 4, and 6 / 5 is 1.2
	if !near(s.Plays, 1.2) || s.Short != Exertion {
		t.Errorf("got %+v", s)
	}
}

func TestDeckMix(t *testing.T) {
	p := realPrices(t)
	for _, want := range []struct {
		deck           Deck
		lean           string
		noHit, noGuard float64
		dud            bool
	}{
		{deckOf("debug_hit", 6, "debug_big_block", 4), Attacks, 0, 2.38, false}, // 6 ways in 252
		{deckOf("debug_hit", 5, "debug_big_block", 5), "", .4, .4, false},
		{deckOf("debug_hit", 8, "debug_big_block", 2), Attacks, 0, 22.22, true},
		{deckOf("debug_hit", 2, "debug_big_block", 8), Defenses, 22.22, 0, true},
		{deckOf("debug_hit", 10), Attacks, 0, 100, true},
		{deckOf("debug_hit", 2, "debug_big_block", 1), Attacks, 0, 0, false}, // you draw all of it
	} {
		s := p.ScoreDeck(want.deck, testRules)
		if s.Lean != want.lean || !near(s.NoHit, want.noHit) || !near(s.NoGuard, want.noGuard) || s.Dud != want.dud {
			t.Errorf("%v: got %+v, want %+v", want.deck.Cards, s, want)
		}
	}
}

func TestWeakLinks(t *testing.T) {
	p := realPrices(t)
	d := deckOf("test_loud", 9, "test_blows", 1, "test_push", 1)
	s := p.ScoreDeck(d, testRules)
	if len(s.Cards) != 3 || s.Cards[0].Count != 9 || s.Cards[0].Weak || !s.Cards[1].Weak || s.Cards[2].Less != nil {
		t.Errorf("only Blows should be holding it back: %+v", s.Cards)
	}
	if more := p.More(d, "test_blows"); more == nil || more.By >= 0 {
		t.Errorf("another weak card should make it worse, and not %+v", more)
	}
	if more := p.More(d, "test_push"); more != nil {
		t.Errorf("a card with no price can't change the score: %+v", *more)
	}
}

// The score is for a turn, so what matters is how a card compares with the rest of the deck.
func TestWhyTheScoreMoves(t *testing.T) {
	p := realPrices(t)
	for _, want := range []struct {
		deck Deck
		card sim.CardID
		up   bool
		why  string
	}{
		{deckOf("test_loud", 10), "test_blows", false, WorseDraws},
		{deckOf("test_blows", 10), "test_loud", true, BetterDraws},
		{deckOf("test_loud", 10), "debug_loud_hit", false, FewerPlays},
		{deckOf("debug_loud_hit", 10), "test_all", true, MorePlays},
		{deckOf("test_loud", 10), "test_loud", false, ""}, // more of the same changes nothing
	} {
		is := want.deck
		is.Cards = append(slices.Clone(is.Cards), want.card)
		more := p.More(want.deck, want.card)
		if more == nil || more.Why != want.why || (more.By > 0) != want.up {
			t.Errorf("%s in %v: got %+v, want %+v", want.card, want.deck.Cards, more, want)
			continue
		}
		moved := *p.ScoreDeck(is, testRules).Percent - *p.ScoreDeck(want.deck, testRules).Percent
		if !near(more.By, moved) || *p.Since(want.deck, is) != *more {
			t.Errorf("%s in %v moves it by %v, and not %+v", want.card, want.deck.Cards, moved, more)
		}
	}
}

func TestDecksThatYouCannotCompare(t *testing.T) {
	p := realPrices(t)
	if since := p.Since(deckOf("test_push", 3), deckOf("test_loud", 3)); since != nil {
		t.Errorf("the first has no score, but got %+v", since)
	}
}

func TestCombos(t *testing.T) {
	p := realPrices(t)
	s := p.ScoreDeck(deckOf("debug_chain_hit", 2, "debug_big_block", 8), testRules)
	// Both of them, and any 3 of the other 8, is 56 of the 252 hands.
	if len(s.Combos) != 1 || s.Combos[0].Earns != "debug_finisher" || !near(s.Combos[0].Chance, 22.22) {
		t.Errorf("got %+v", s.Combos)
	}
	if s := p.ScoreDeck(deckOf("debug_chain_hit", 1, "debug_big_block", 8), testRules); len(s.Combos) != 0 {
		t.Errorf("1 of them can't finish it: %+v", s.Combos)
	}
}

func TestReadingDecks(t *testing.T) {
	cat := loadCards(t)
	if d, err := ReadDecks(cat, os.DirFS(".."), DecksFile); err != nil || len(d.Fights) == 0 || d.Rules.Lopsided <= 1 {
		t.Errorf("the real file: %v, %+v", err, d)
	}
	const fight = `fight { name = "Rat", enemies = { { id = "debug_rat", rank = 1 } } } `
	for text, want := range map[string]string{
		`rules { lopsided = 2 }`: "needs a fight",
		`fight { name = "A", enemies = { { id = "rta", rank = 1 } } }`:                                         `no enemy called "rta"`,
		`fight { name = "A", enemies = { { id = "debug_rat", rank = 1 }, { id = "debug_rat", rank = 1 } } }`:   "its own rank",
		`fight { name = "A", enemies = { { id = "debug_rat", rank = 7 } } }`:                                   "from 1 to 6",
		fight + `deck { name = "A", adventurer = "debug_marta", cards = { "punhc" } }`:                         `no card called "punhc"`,
		fight + `deck { name = "A", adventurer = "mrata", cards = { "debug_hit" } }`:                           "no adventurer",
		fight + `deck { name = "A", adventurer = "debug_marta" }`:                                              "needs some cards",
		fight + `deck { adventurer = "debug_marta", cards = { "debug_hit" } }`:                                 "needs a name",
		fight + strings.Repeat(`deck { name = "A", adventurer = "debug_marta", cards = { "debug_hit" } } `, 2): "2 decks",
	} {
		if _, err := ReadDecks(cat, fstest.MapFS{"d.lua": {Data: []byte(text)}}, "d.lua"); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: got %v, want something about %q", text, err, want)
		}
	}
}
