package sim

import (
	"slices"
	"testing"
)

// However unlucky you are, there's something in there for you, and nothing twice.
func TestUnknownMemoriesSuitYou(t *testing.T) {
	offered := map[CardID]int{}
	for seed := range uint64(200) {
		for _, id := range offeredTo(t, seed) {
			offered[id]++
		}
	}
	if all := len(startDelve(1, Delves()[0].ID).suited()); len(offered) != all {
		t.Errorf("only %d of the %d cards ever came up: %v", len(offered), all, offered)
	}
}

func offeredTo(t *testing.T, seed uint64) []CardID {
	t.Helper()
	r := startDelve(seed, Delves()[0].ID)
	good := best(r.suited())
	v := newDelver(r.Person, r.Delve, seed)
	v.findMemories(3, 1)
	cards := v.Delve.Found[0].Cards
	if len(cards) != 3 || len(union(nil, cards)) != 3 {
		t.Fatalf("seed %d: want 3 different cards, not %v", seed, cards)
	}
	if !slices.ContainsFunc(good, func(w weighted) bool { return slices.Contains(cards, w.id) }) {
		t.Fatalf("seed %d: none of %v suits you, out of %v", seed, cards, good)
	}
	return cards
}

// Without anything to choose from, there's nothing to stop for.
func TestNoUnknownMemories(t *testing.T) {
	withContent(t, "")
	cards := loaded.cards
	loaded.cards = map[CardID]CardKind{}
	defer func() { loaded.cards = cards }()
	v := newDelver(&Person{}, &Delve{}, 1)
	if v.findMemories(3, 1); len(v.Delve.Found) != 0 {
		t.Errorf("found %+v", v.Delve.Found)
	}
}

func TestExperience(t *testing.T) {
	for _, c := range []struct{ had, gained, memories, left int }{
		{0, 0, 0, 0},
		{0, ExperienceFor - 1, 0, ExperienceFor - 1},
		{ExperienceFor - 1, 1, 1, 0},
		{2, 2 * ExperienceFor, 2, 2},
	} {
		v := newDelver(&Person{Experience: c.had}, &Delve{}, 1)
		if v.learn(c.gained); v.Memories != c.memories || v.Experience != c.left {
			t.Errorf("%+v: got %d memories, and %d left", c, v.Memories, v.Experience)
		}
	}
}
