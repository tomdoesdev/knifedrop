package main

import (
	"io/fs"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"knifedrop/internal/budget"
)

func priceFile(t *testing.T, b *builder) string {
	t.Helper()
	text, err := fs.ReadFile(b.prices(), budget.File)
	if err != nil {
		t.Fatal(err)
	}
	return string(text)
}

func priceOf(group, name string, was *float64, value float64) newPrice {
	return newPrice{budget.Price{Group: group, Name: name}, &value, was}
}

func TestReadingPrices(t *testing.T) {
	all, err := everyPrice(tryOut(t).prices())
	if err != nil {
		t.Fatal(err)
	}
	if got, want := all[budget.Auras], (price{"test_glow", 3.5, "a guess"}); len(got) != 2 || got[1] != want {
		t.Errorf("got %+v, want 2 that end with %+v", got, want)
	}
	if got, want := all[budget.Effects][0], (price{"damage", 1, "to 1 enemy"}); got != want {
		t.Errorf("got %+v, want %+v", got, want)
	}
	if len(all["budget"]) != 4 || len(all["gear"]) != 1 {
		t.Errorf("some are missing: %+v", all)
	}
}

func TestSavingPrices(t *testing.T) {
	b := tryOut(t)
	changes := []newPrice{
		priceOf(budget.Effects, "damage", new(1.0), 1.25),
		priceOf(budget.Auras, "stunned", nil, .75),
		priceOf(budget.Effects, "end_turn", nil, -.5),
	}
	if _, err := b.savePrices(changes); err != nil {
		t.Fatal(err)
	}
	want := strings.NewReplacer("damage = 1,", "damage = 1.25,", "block = .5,\n", "block = .5,\n  end_turn = -.5,\n",
		"3.5 -- a guess\n", "3.5, -- a guess\n  stunned = .75,\n").Replace(testPrices)
	if got := priceFile(t, b); got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
}

// Trying prices scores every card with them, and doesn't save them.
func TestTryingPrices(t *testing.T) {
	b := tryOut(t)
	before, was := cardsOf(t, b)["test_hit"].Faces[0], priceFile(t, b)
	got, err := b.tryPrices([]newPrice{priceOf(budget.Effects, "damage", new(1.0), 2)})
	if err != nil || got.Problem != "" {
		t.Fatal(err, got)
	}
	if after := got.Faces["test_hit"][0]; after.Points <= before.Points || after.Budget != before.Budget {
		t.Errorf("dearer damage should make it worth more: %+v, from %+v", after, before)
	}
	if priceFile(t, b) != was {
		t.Error("trying it changed the file")
	}
}

func TestPricesThatCannotBeSaved(t *testing.T) {
	b := tryOut(t)
	empty := priceOf(budget.Effects, "damage", new(1.0), 0)
	empty.Value = nil
	for want, change := range map[string]newPrice{
		"needs a number":                empty,
		"has changed in its file":       priceOf(budget.Effects, "damage", new(9.0), 2),
		"block has changed":             priceOf(budget.Effects, "block", nil, 2),
		"heal has changed":              priceOf(budget.Effects, "heal", new(1.0), 2),
		`nothing called "nonsense"`:     priceOf(budget.Auras, "nonsense", nil, 2),
		"can't find exception":          priceOf("exception", "card", nil, 2),
		"have to be more than 0":        priceOf("budget", "each_die", new(4.0), 0),
		"weak_below can't be more than": priceOf("budget", "weak_below", new(80.0), 200),
	} {
		if _, err := b.savePrices([]newPrice{change}); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("got %v, want something about %q", err, want)
		}
	}
	if priceFile(t, b) != testPrices {
		t.Error("the file changed anyway")
	}
}

// A card that can't be scored says which price it needs, so the page can ask for it.
func TestMissingPrices(t *testing.T) {
	b := tryOut(t)
	want := budget.Price{Group: budget.Effects, Name: "heal"}
	d := draft{Name: "Test Rest", Cost: `"1-6"`, Description: "Heal {heal}.", Does: []deed{{"heal", []any{3.0}}}}
	got, err := b.tryNew(d, source{Suits: 2})
	if err != nil || got.Faces == nil {
		t.Fatal(err, got)
	}
	if len(got.Faces[0].Missing) != 1 || got.Faces[0].Missing[0] != want || got.Faces[0].Percent != nil {
		t.Errorf("got %+v, want it to need %+v", got.Faces[0], want)
	}
	got, err = b.tryNew(d, source{Suits: 2}, newPrice{want, new(2.0), nil})
	if err != nil || got.Faces == nil || got.Faces[0].Points != 6 || got.Faces[0].Missing != nil {
		t.Errorf("3 health at 2 points each should be worth 6: %v, %+v", err, got)
	}
	if all := cardsOf(t, tryOut(t)); all["test_code"].Faces[0].Missing != nil {
		t.Error("a card that's meant to break the budget doesn't need prices")
	}
}

func TestPriceNamesAreData(t *testing.T) {
	b := tryOut(t)
	// A stale request from a previous release must never put the display
	// label into the Lua text, even alongside otherwise valid changes.
	mixed := []newPrice{priceOf(budget.Effects, "damage", new(1.0), 2), priceOf(budget.Effects, "combat-dependent effect", nil, 1.5)}
	if _, err := b.tryPrices(mixed); err == nil || !strings.Contains(err.Error(), "price name") {
		t.Fatalf("invalid preview: %v", err)
	}
	if _, err := b.savePrices(mixed); err == nil || !strings.Contains(err.Error(), "price name") {
		t.Fatalf("invalid save: %v", err)
	}
	if priceFile(t, b) != testPrices {
		t.Fatal("invalid request changed prices")
	}
}

func TestPriceKeyRoundTrip(t *testing.T) {
	b := tryOut(t)
	// A sparse table can end in a semicolon, an inline comment, or a
	// plain value. Keep the last comment attached when appending two prices.
	before := strings.Replace(testPrices, "  block = .5,", "  block = .5; -- shield\n\n  -- Spare space", 1)
	put(t, filepath.Join(b.home, budget.File), before)
	changes := []newPrice{
		priceOf(budget.Effects, "or", nil, 0),
		priceOf(budget.Effects, "block", new(.5), .25),
		priceOf(budget.Effects, "hurt", nil, -.5),
		priceOf(budget.Effects, "damage", new(1.0), 2),
	}
	trial, err := b.tryPrices(changes)
	if err != nil || trial.Problem != "" || trial.Faces["test_block"][0].Points != 1 {
		t.Fatalf("price preview failed: %v, %v", err, trial)
	}
	if priceFile(t, b) != before {
		t.Fatal("preview changed disk")
	}
	if _, err = b.savePrices(changes); err != nil {
		t.Fatal(err)
	}
	want := strings.NewReplacer("damage = 1,", "damage = 2,", "block = .5;", "block = .25;", "-- Spare space\n", "-- Spare space\n  [\"or\"] = 0,\n  hurt = -.5,\n").Replace(before)
	if got := priceFile(t, b); got != want {
		t.Fatalf("got %s, want %s", got, want)
	}
	checkReopenedPrices(t, b, want)
}

func checkReopenedPrices(t *testing.T, b *builder, first string) {
	t.Helper()
	p, err := b.everything()
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []price{{"or", 0, ""}, {"block", .25, "shield"}, {"hurt", -.5, ""}} {
		if !slices.Contains(p.Prices[budget.Effects], want) {
			t.Errorf("missing %+v on reload", want)
		}
	}
	checkQuotedPriceEdit(t, b, first)
}

func checkQuotedPriceEdit(t *testing.T, b *builder, first string) {
	t.Helper()
	edit := priceOf(budget.Effects, "or", new(0.0), 1.5)
	if _, err := b.savePrices([]newPrice{edit}); err != nil {
		t.Fatal(err)
	}
	if _, err := b.savePrices([]newPrice{edit}); err == nil || !strings.Contains(err.Error(), "has changed") {
		t.Fatalf("stale quoted key: %v", err)
	}
	if got := priceFile(t, b); got != strings.Replace(first, `["or"] = 0`, `["or"] = 1.5`, 1) {
		t.Fatal("quoted key duplicated or adjacent entry changed")
	}
}
