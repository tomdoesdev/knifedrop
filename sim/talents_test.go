package sim

import (
	"slices"
	"strings"
	"testing"
)

// A made-up tree, so that changing a real talent's cards can't break the rules about them. Each
// major is named after what it does.
const madeUpTree = `
card { id = "a", name = "A", cost = 1, on_use = { block(1) } }
card { id = "b", name = "B", cost = 1, on_use = { block(1) } }
card { id = "c", name = "C", cost = 1, on_use = { block(1) } }
card { id = "d", name = "D", cost = 1, on_use = { block(1) } }
card { id = "x", name = "X", cost = 1, on_use = { block(1) } }
card { id = "y", name = "Y", cost = 1, on_use = { block(1) } }
card { id = "z", name = "Z", cost = 1, on_use = { block(1) } }
talent { id = "bare_hands", name = "B", cards = { "a", "a", "b", "c" } }

effect { id = "ruled", name = "Ruled", text = "?", on_turn = { heal(1) } }
talent {
	id = "who", name = "Who", effects = { ruled = true },
	swaps = { a = "x", b = "y" }, loses = { "c" }, cards = { "z", "z" },
	majors = { "swaps", "other" },
	paths = { swaps = { "loses", "adds" }, other = { "loses", "adds" }, loses = { "trades" }, adds = { "trades" } },
}
talent { id = "swaps", name = "Swaps", swaps = { z = "x" } }
talent { id = "other", name = "Other", cards = { "d" } }
talent { id = "loses", name = "Loses", loses = { "y" } }
talent { id = "adds", name = "Adds", cards = { "y" } }
talent { id = "trades", name = "Trades", replace_with = "d" }
tree { id = "made_up", name = "Made up", text = "?", keystones = { "who" } }`

// madeUp is someone with some of those talents, and enough to get the rest.
func madeUp(t *testing.T, s Setup) *Run {
	t.Helper()
	withContent(t, madeUpTree)
	s.Health, s.Memories, s.Keepsakes = 50, 9, 1
	r, _ := NewRun(1, RunSetup{Setup: s, Delve: DelveStart{ID: Delves()[0].ID}})
	return r
}

// deckIs also checks that your deck's the same once it's been saved.
func deckIs(t *testing.T, r *Run, want string) {
	t.Helper()
	saved, err := r.Save()
	if err != nil {
		t.Fatal(err)
	}
	again, _, err := throughJSON(t, saved).Continue()
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range []*Run{r, again} {
		var got []string
		for _, id := range idsOf(r.Cards) {
			got = append(got, string(id))
		}
		if strings.Join(got, " ") != want {
			t.Fatalf("your deck is %v, want %s", got, want)
		}
	}
}

func TestAKeystoneChangesYourDeck(t *testing.T) {
	r := madeUp(t, Setup{Talents: []TalentID{BareHands}, Trees: []TreeID{"made_up"}})
	deckIs(t, r, "a a b c")
	mustDo(t, r, Command{Kind: Remember, Talent: "who"})
	deckIs(t, r, "x x y z z")
	if auras := r.Auras(); !slices.ContainsFunc(auras, func(a AuraOn) bool { return a.ID == "who" }) {
		t.Errorf("want its rule too, but you have %v", auras)
	}
}

// A keystone from another tree only adds to who you are. You get one of each card it would have
// swapped in, and what it adds, but not its rule.
func TestASecondKeystoneOnlyAdds(t *testing.T) {
	r := madeUp(t, Setup{Talents: []TalentID{"debug_rain"}, Deck: []CardID{"a", "a", "c"}})
	r.Cards = slices.DeleteFunc(r.Cards, func(c Card) bool { return c.Talent != "" }) // whatever Debug Rain gives you
	mustDo(t, r, Command{Kind: OpenTree, Tree: "made_up"})
	mustDo(t, r, Command{Kind: Remember, Talent: "who"})
	deckIs(t, r, "a a c z z x y")
	if auras := r.Auras(); slices.ContainsFunc(auras, func(a AuraOn) bool { return a.ID == "who" }) {
		t.Errorf("you only have its cards, and not %v", auras)
	}
}

// What a major swaps or takes away is only ever what the keystone gave you. A card with the same
// name from anywhere else stays.
func TestMajorsChangeYourDeck(t *testing.T) {
	r := madeUp(t, Setup{Talents: []TalentID{BareHands, "who"}, Deck: []CardID{"z", "y"}})
	deckIs(t, r, "x x y z z z y")
	mustDo(t, r, Command{Kind: Remember, Talent: "swaps"})
	deckIs(t, r, "x x y x x z y")
	if r.Memories != 6 {
		t.Errorf("you have %d memories, want 6", r.Memories)
	}
	if err := r.Check(Command{Kind: Remember, Talent: "other"}); !says(err, "need a talent that leads to that") {
		t.Errorf("choosing one path should shut the other: %v", err)
	}
	mustDo(t, r, Command{Kind: Remember, Talent: "loses"})
	deckIs(t, r, "x x x x z y")
}

func TestTradingACard(t *testing.T) {
	r := madeUp(t, Setup{Talents: []TalentID{BareHands, "who", "other"}})
	deckIs(t, r, "x x y z z d")
	if err := r.Check(Command{Kind: Remember, Talent: "adds", Num: r.Cards[0].Num}); !says(err, "does not replace") {
		t.Errorf("this one only adds a card: %v", err)
	}
	mustDo(t, r, Command{Kind: Remember, Talent: "adds"})
	deckIs(t, r, "x x y z z d y")
	for what, num := range map[string]int{"nothing": 0, "a card you don't have": 999, "another of the same": r.Cards[5].Num} {
		if err := r.Check(Command{Kind: Remember, Talent: "trades", Num: num}); !says(err, "choose a card") {
			t.Errorf("trading %s: got %v", what, err)
		}
	}
	mustDo(t, r, Command{Kind: Remember, Talent: "trades", Num: r.Cards[1].Num})
	deckIs(t, r, "x d y z z d y")
}
