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
		Satchel: slices.Concat(StartingSatchel, StartingSatchel)}, Encounters()[0].Enemies)
	same := 0
	for seed := range uint64(20) {
		g := f.Imagine(seed)
		if !slices.Equal(g.Satchel, f.Satchel) {
			t.Fatal("it forgot the items on show")
		}
		if slices.Equal(g.Bag, f.Bag) {
			same++
		}
	}
	if same > 0 {
		t.Errorf("it knew the bag %d times out of 20", same)
	}
}
