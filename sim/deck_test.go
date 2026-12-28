package sim

import (
	"reflect"
	"testing"
)

func deckRun(seed uint64) *Run {
	return testCatalog().twoFights(seed, Setup{Health: 1, Class: "debug_first", Lasting: []Lasting{{Aura: Exhausted, Stacks: 2}}})
}

func (r *Run) deckEntry(id CardID, from string) DeckEntry {
	for _, e := range r.Deck() {
		if e.Card == id && e.From == from {
			return e
		}
	}
	return DeckEntry{}
}

func TestDeck(t *testing.T) {
	r := deckRun(1)
	want := r.Deck()
	total := 0
	for _, e := range want {
		total += e.Count
	}
	if bad := r.deckEntry("worn_out", "Exhausted"); total != len(r.Cards)+2 || bad.Count != 2 || bad.Cleared != 0 {
		t.Errorf("%d cards, with %d Worn Out: %+v", total, bad.Count, want)
	}
	if one := testDeck()[0]; r.deckEntry(one, "Debug First").Count == 0 {
		t.Errorf("want a %s from Debug First: %+v", one, want)
	}
	for seed := range uint64(20) {
		if got := deckRun(seed).Deck(); !reflect.DeepEqual(got, want) {
			t.Fatalf("seed %d gives away the order: %+v, not %+v", seed, got, want)
		}
	}
}

func TestDeckDuringAFight(t *testing.T) {
	r := deckRun(1)
	want := r.Deck()
	f := r.Fight
	f.slip("daze")
	if r.deckEntry("daze", "").Count != 1 {
		t.Errorf("want a Daze from this fight: %+v", r.Deck())
	}
	i := indexOf(f.Draw, "worn_out")
	if i >= 0 {
		f.Hand = append(f.Hand, takeOut(&f.Draw, i))
	}
	f.clear(clearInput{Num: f.Hand[indexOf(f.Hand, "worn_out")].Num})
	if got := r.deckEntry("worn_out", "Exhausted"); got.Count != 2 || got.Cleared != 1 {
		t.Errorf("cleared one Worn Out, but the deck says %+v", got)
	}

	r.winFight()
	if got := r.Deck(); !r.Between() || !reflect.DeepEqual(got, want) {
		t.Errorf("after the fight, want everything back and nothing extra: %+v", got)
	}
}
