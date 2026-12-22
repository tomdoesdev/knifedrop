package sim

import (
	"slices"
	"testing"
)

// You know about an item you put on top of your draw pile, but nothing else.
func TestImagineOnlyKnowsWhatYouDo(t *testing.T) {
	f, _ := NewFight(1, Setup{Health: 50, MaxHealth: 50, Deck: slices.Concat(StartingDeck, StartingDeck),
		Satchel: []CardID{"bomb"}, Enemies: Encounters[0].Enemies})
	sameOrder := func() (same int) {
		for seed := range uint64(20) {
			if slices.Equal(f.Imagine(seed).Draw, f.Draw) {
				same++
			}
		}
		return same
	}
	mustApply(t, f, Command{Kind: TakeItem})
	for seed := range uint64(20) {
		if draw := f.Imagine(seed).Draw; draw[len(draw)-1].ID != "bomb" {
			t.Fatal("it forgot the item on top of the draw pile")
		}
	}
	if n := sameOrder(); n > 0 {
		t.Errorf("it knew the draw pile %d times out of 20", n)
	}
	mustApply(t, f, Command{Kind: EndTurn}) // draws the bomb
	top := map[CardID]bool{}
	for seed := range uint64(20) {
		draw := f.Imagine(seed).Draw
		top[draw[len(draw)-1].ID] = true
	}
	if len(top) < 3 {
		t.Errorf("it still knows what's on top after drawing the item: %v", top)
	}
}

func TestImagineDoesntKnowTheBag(t *testing.T) {
	f, _ := NewFight(1, Setup{Health: 50, MaxHealth: 50, Deck: StartingDeck,
		Satchel: slices.Concat(StartingSatchel, StartingSatchel), Enemies: Encounters[0].Enemies})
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
