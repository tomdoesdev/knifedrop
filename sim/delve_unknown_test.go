package sim

import (
	"slices"
	"testing"

	"knifedrop/internal/check"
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
	check.FatalIf(t, len(cards) != 3 || len(union(nil, cards)) != 3, "seed %d: want 3 different cards, not %v", seed, cards)
	check.FatalIf(t, !slices.ContainsFunc(good, func(w weighted) bool { return slices.Contains(cards, w.id) }), "seed %d: none of %v suits you, out of %v", seed, cards, good)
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

// Nothing you could find is only for testing.
func TestDebugCardsAreNeverFound(t *testing.T) {
	for id, c := range loaded.cards {
		check.ErrorIf(t, c.debug && c.suits != nil, "you could be offered %s", id)
	}
	for _, c := range Classes() {
		if id, found := find(slices.Concat(c.Deck, c.ID.Cards()), func(id CardID) bool { return loaded.cards[id].debug }); found {
			t.Errorf("%s gives you %s", c.ID, id)
		}
	}
}
