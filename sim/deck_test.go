package sim

import (
	"slices"
	"testing"
)

func TestDeck(t *testing.T) {
	weak := []Enemy{{ID: "skeleton", At: Square{Col: 0, Row: 1}, Health: 1}}
	start := func(seed uint64) *Run {
		r, _ := NewRun(seed, RunSetup{Fights: [][]Enemy{weak, weak}, Setup: Setup{Health: 1, Gear: Outfit(Weapons()[0], Offhands()[0]),
			Satchel: []CardID{Potion}, Lasting: []Lasting{{Aura: Exhausted, Stacks: 2}}}})
		return r
	}
	count := func(r *Run, id CardID, from string) (got DeckEntry) {
		for _, e := range r.Deck() {
			if e.Card == id && e.From == from {
				return e
			}
		}
		return got
	}
	r := start(1)
	want := r.Deck()
	total := 0
	for _, e := range want {
		total += e.Count
	}
	if bad := count(r, "worn_out", "Exhausted"); total != 14 || bad.Count != 2 || bad.Cleared != 0 {
		t.Errorf("%d cards, with %d Worn Out: %+v", total, bad.Count, want)
	}
	if count(r, "fumble", Weapons()[0].Name).Count != 1 {
		t.Errorf("no Fumble from the %s: %+v", Weapons()[0].Name, want)
	}
	for seed := range uint64(20) {
		if got := start(seed).Deck(); !slices.Equal(got, want) {
			t.Fatalf("seed %d gives away the order: %+v, not %+v", seed, got, want)
		}
	}

	f := r.Fight
	f.slip("daze")
	f.take(Command{Index: 0})
	if count(r, "daze", "").Count != 1 || count(r, Potion, "").Count != 1 {
		t.Errorf("want a Daze and a Potion from this fight: %+v", r.Deck())
	}
	i := indexOf(f.Draw, "worn_out")
	if i >= 0 {
		f.Hand = append(f.Hand, takeOut(&f.Draw, i))
	}
	f.clear(Command{Index: indexOf(f.Hand, "worn_out")})
	if got := count(r, "worn_out", "Exhausted"); got.Count != 2 || got.Cleared != 1 {
		t.Errorf("cleared one Worn Out, but the deck says %+v", got)
	}

	f.Enemies = nil
	f.settle()
	r.catchUp()
	if got := r.Deck(); !r.Between() || !slices.Equal(got, want) {
		t.Errorf("after the fight, want everything back and nothing extra: %+v", got)
	}
}
