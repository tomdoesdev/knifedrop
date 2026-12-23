package sim

import (
	"slices"
	"testing"
)

func TestImagineDoesntKnowTheDrawPile(t *testing.T) {
	f, _ := NewFight(1, Setup{Health: 50, MaxHealth: 50, Deck: slices.Concat(StartingDeck(), StartingDeck())}, Encounters()[0].Enemies)
	for seed := range uint64(20) {
		if slices.Equal(f.Imagine(seed).Draw, f.Draw) {
			t.Errorf("with seed %d, it knew the draw pile", seed)
		}
	}
}

func TestImagineDoesntKnowTheBag(t *testing.T) {
	f, _ := NewFight(1, Setup{Health: 50, MaxHealth: 50, Deck: StartingDeck(),
		Pack: slices.Concat(StartingPack, StartingPack)}, Encounters()[0].Enemies)
	mustApply(t, f, Command{Kind: Rummage})
	same := 0
	for seed := range uint64(20) {
		g := f.Imagine(seed)
		if !slices.Equal(g.Found(), f.Found()) {
			t.Fatal("it forgot what it was choosing from")
		}
		if slices.Equal(g.Bag, f.Bag) {
			same++
		}
	}
	if same > 0 {
		t.Errorf("it knew the bag %d times out of 20", same)
	}

	passed := slices.Clone(f.Found())
	mustApply(t, f, Command{Kind: TakeNothing})
	for seed := range uint64(20) {
		if g := f.Imagine(seed); !slices.Equal(g.Bag[len(g.Bag)-len(passed):], passed) {
			t.Fatal("it forgot what it had turned down")
		} else if slices.Equal(g.Bag, f.Bag) {
			t.Error("it knew what it hadn't seen yet")
		}
	}
}
