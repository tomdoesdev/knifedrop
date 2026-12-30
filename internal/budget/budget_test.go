package budget

import (
	"maps"
	"math"
	"os"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"knifedrop/sim"
)

// Round numbers, so it's easy to see where a score comes from.
const testPrices = `
budget { each_die = 10, free_card = 5, weak_below = 80, strong_above = 120 }
effects { damage = 1, block = 2, draw_bonus = 4, loud = -1 }
auras { burning = 1, vulnerability = 1 }
multiply { front = .5, back = .25, everyone = 3, each_turn = 2, later = .5 }
gear { each_hit = 2 }
exception { card = "test_free", why = "it's a test" }
`

// Every one of these goes from Lua, through the game's own reader, to a number of points.
const testCards = `
card { id = "test_blows", name = "Blows", cost = "1-6", on_use = { damage(2, 3) } }
card { id = "test_front", name = "Front", cost = "1-6", on_use = { damage(6) }, range = { 1, 2 }, in_range = { draw_bonus(1) } }
card { id = "test_back", name = "Back", cost = "1-6", on_use = { damage(6) }, range = { 4, 6 }, in_range = { block(2) } }
card { id = "test_burn", name = "Burn", cost = "1-6", on_use = { apply("burning", 4, 2) } }
card { id = "test_all", name = "All", cost = "1-6", on_use = { block(2), apply_all("vulnerability", 2, 2) } }
card { id = "test_wide", name = "Wide", cost = "1-6", on_use = { damage_ranks(1, 2, 6) } }
card { id = "test_rank", name = "Rank", cost = "1-6", on_use = { damage_ranks(3, 3, 9) } }
card { id = "test_loud", name = "Loud", cost = "1-6 and 1-6", on_use = { damage(17) }, on_play = { threat(1) } }
card { id = "test_free", name = "Free", cost = "free", on_use = { damage(50) } }
card { id = "test_dear", name = "Dear", cost = "1-6 and 1-6 and 1-6", on_use = { damage(17) } }
card { id = "test_strike", name = "Strike", cost = "1-6", on_strike = { damage(30) } }
card { id = "test_stand", name = "Stand", cost = "1-6", on_turn = { damage(5) } }
card { id = "test_each", name = "Each", cost = "1-6", on_use = { damage(1, 3) }, while_used = { text = "each hit gives the enemy Burning 1", on_blow = { apply("burning", 1, 2) } } }
card { id = "test_move", name = "Move", cost = "1-6", on_use = { push(3), pull(5), swap(1, 3) } }
card { id = "test_mixed", name = "Mixed", cost = "1-6", on_use = { damage(6), apply_all("vulnerability", 1, 1) } }
card { id = "test_variable", name = "Variable", cost = "1-6", on_use = { damage(1, {value="health"}), push() } }
card { id = "test_push", name = "Push", cost = "1-6", on_use = { damage(9), push() } }
`

// loadCards adds the ones above to the real ones, because the rules need some of those.
func loadCards(t *testing.T) *sim.Catalog {
	t.Helper()
	files := fstest.MapFS{"test.lua": {Data: []byte(testCards)}}
	cat, err := sim.Compile(os.DirFS("../../assets/content"), os.DirFS("../../scenarios/content"), files)
	if err != nil {
		t.Fatal(err)
	}
	return cat
}

func read(cat *sim.Catalog, text string) (*Prices, error) {
	return Read(cat, fstest.MapFS{"prices.lua": {Data: []byte(text)}}, "prices.lua")
}

// result is what a test card should get.
type result struct {
	card           sim.CardID
	points, geared float64
	verdict        Verdict
}

// More ranks describe the landing, not several independent moves.
func TestPricePerMovement(t *testing.T) {
	cat := loadCards(t)
	p, err := read(cat, strings.Replace(testPrices, "effects {", "effects { push = 2, drag = 3, step_past = 4,", 1))
	if err != nil {
		t.Fatal(err)
	}
	if score := p.Score("test_move"); score.Points != 9 {
		t.Fatalf("want one push, one pull and one swap, got %+v", score)
	}
}

func TestScores(t *testing.T) {
	cat := loadCards(t)
	p, err := read(cat, testPrices)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []result{
		{"test_blows", 6, 12, Weak},  // 3 hits of 2, and gear adds to each one
		{"test_front", 8, 10, Fine},  // 6, and half of 4
		{"test_back", 7, 9, Weak},    // 6, and a quarter of 4
		{"test_burn", 8, 8, Fine},    // 4 each turn, for 2 turns
		{"test_all", 16, 16, Strong}, // your block counts once, and 2 for 2 turns counts for 3 enemies
		{"test_wide", 12, 12, Fine},  // 4 to 2 ranks can't reach more than 2 enemies, however many there usually are
		{"test_rank", 9, 9, Fine},    // and 1 rank is only ever 1 enemy
		{"test_loud", 16, 18, Fine},  // 17, less 1 for the threat
		{"test_free", 50, 52, OnPurpose},
		{"test_strike", 15, 15, Strong}, // half of 30, and it isn't you hitting them
		{"test_stand", 10, 10, Fine},    // 5, twice
		{"test_each", 9, 15, Fine},      // 3, and 1 for 2 turns with each of 3 hits
		{"test_mixed", 9, 9, Fine},      // 6 to 1 enemy, and 1 to each of 3
		{"test_push", 9, 11, Unknown},   // nothing says what a push is worth
	} {
		s := p.Score(want.card)
		// Rounded, because adding up fractions can be out by almost nothing.
		if got := (result{want.card, math.Round(s.Points), math.Round(s.Geared), s.Verdict}); got != want {
			t.Errorf("got %+v, want %+v", got, want)
		}
	}
	if got := p.Score("test_push").Note(); got != "no price for push" {
		t.Errorf("a card that can't be scored should say why, and not %q", got)
	}
}

// A mistake in the file has to say what's wrong, or a price would be quietly left out.
func TestMistakesInPrices(t *testing.T) {
	cat := loadCards(t)
	for text, want := range map[string]string{
		`effects { damge = 1 }`:                    `nothing called "damge"`,
		`auras { bleding = 1 }`:                    `nothing called "bleding"`,
		`multiply { frnt = 1 }`:                    `nothing called "frnt"`,
		`gear { each_hot = 1 }`:                    `each_hot`,
		`exception { card = "punhc", why = "no" }`: `no card called "punhc"`,
		`exception { card = "debug_hit" }`:         `needs a why`,
		`budget { each_die = 0 }`:                  `more than 0`,
		testPrices + `budget { weak_below = 130 }`: `weak_below`,
	} {
		if _, err := read(cat, text); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: got %v, want something about %q", strings.TrimSpace(text), err, want)
		}
	}
}

// The real prices only have to be readable. A card that's over or under its budget is something
// to look at, and not a mistake.
func TestRealPrices(t *testing.T) {
	cat := loadCards(t)
	p, err := Read(cat, os.DirFS("../.."), File)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := len(p.ScoreAll()), len(cat.EveryCard()); got < want/2 {
		t.Errorf("only %d cards were scored", got)
	}
}

// A shared price has to be for something, or the deeds that use it could never be scored.
func TestSharedPrices(t *testing.T) {
	deeds := sim.ActionNames()
	checkNamed(t, deeds, slices.Collect(maps.Keys(samePrice)))
	checkNamed(t, deeds, slices.Collect(maps.Values(samePrice)))
	checkNamed(t, sim.Meanings(), slices.Collect(maps.Keys(signNames)))
	checkNamed(t, deeds, slices.Collect(maps.Values(signNames)))
}

func checkNamed(t *testing.T, all, names []string) {
	t.Helper()
	for _, name := range names {
		if !slices.Contains(all, name) {
			t.Errorf("there's nothing called %q to price", name)
		}
	}
}

func TestCombatConditionsAreNotPrices(t *testing.T) {
	cat := loadCards(t)
	checkVariableCard(t, cat, testPrices, []Price{{Effects, "push"}})
	checkVariableCard(t, cat, testPrices+"\neffects { push = 1 }", nil)
}

func checkVariableCard(t *testing.T, cat *sim.Catalog, text string, want []Price) {
	t.Helper()
	p, err := read(cat, text)
	if err != nil {
		t.Fatal(err)
	}
	s := p.Score("test_variable")
	if s.Scorable() || !s.CombatDependent || s.Verdict != Unknown || !strings.Contains(s.Note(), "combat conditions") {
		t.Fatalf("combat-dependent card got a fixed score: %s, %s", s.Verdict, s.Note())
	}
	if !slices.Equal(s.Missing, want) {
		t.Fatalf("expected only editable prices %v, got %v", want, s.Missing)
	}
	if cards := p.scorable([]sim.CardID{"test_variable", "test_blows"}); len(cards) != 1 || cards[0].ID != "test_blows" {
		t.Fatal("variable card included in fixed deck score")
	}
}
