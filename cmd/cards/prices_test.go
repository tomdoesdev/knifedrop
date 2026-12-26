package main

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"knifedrop/budget"
)

// testPrices has a comment after the last aura, which is where a new one goes.
const testPrices = `-- What it's worth.
budget { each_exertion = 4, free_card = 4, weak_below = 80, strong_above = 120 }
effects {
  damage = 1, -- to 1 enemy
  block = .5,
}
auras {
  bleeding = .9,
  weaving = 3.5 -- a guess
}
multiply { front = .5 }
gear { each_hit = 2 }
`

func withPrices(t *testing.T, text string) *builder {
	t.Helper()
	b := tryOut(t)
	if err := os.WriteFile(filepath.Join(b.home, budget.File), []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	return b
}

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
	all, err := withPrices(t, testPrices).everyPrice()
	if err != nil {
		t.Fatal(err)
	}
	if got, want := all[budget.Auras], (price{"weaving", 3.5, "a guess"}); len(got) != 2 || got[1] != want {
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
	b := withPrices(t, testPrices)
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
	before, was := cardsOf(t, b)["jab"].Face, priceFile(t, b)
	got, err := b.tryPrices([]newPrice{priceOf(budget.Effects, "damage", new(1.0), 2)})
	if err != nil || got.Problem != "" {
		t.Fatal(err, got)
	}
	if after := got.Faces["jab"]; after.Points <= before.Points || after.Budget != before.Budget {
		t.Errorf("dearer damage should make Jab worth more: %+v, from %+v", after, before)
	}
	if priceFile(t, b) != was {
		t.Error("trying it changed the file")
	}
}

func TestPricesThatCannotBeSaved(t *testing.T) {
	b := withPrices(t, testPrices)
	empty := priceOf(budget.Effects, "damage", new(1.0), 0)
	empty.Value = nil
	for want, change := range map[string]newPrice{
		"needs a number":                empty,
		"has changed in its file":       priceOf(budget.Effects, "damage", new(9.0), 2),
		"block has changed":             priceOf(budget.Effects, "block", nil, 2),
		"heal has changed":              priceOf(budget.Effects, "heal", new(1.0), 2),
		`nothing called "nonsense"`:     priceOf(budget.Auras, "nonsense", nil, 2),
		"can't find exception":          priceOf("exception", "card", nil, 2),
		"have to be more than 0":        priceOf("budget", "each_exertion", new(4.0), 0),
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
	b := withPrices(t, testPrices)
	want := budget.Price{Group: budget.Effects, Name: "heal"}
	d := draft{Name: "Test Rest", Cost: 1, Description: "Heal {heal}.", Does: []deed{{"heal", []any{3.0}}}}
	got, err := b.tryNew(d, source{Suits: 2})
	if err != nil || got.Face == nil {
		t.Fatal(err, got)
	}
	if len(got.Face.Missing) != 1 || got.Face.Missing[0] != want || got.Face.Percent != nil {
		t.Errorf("got %+v, want it to need %+v", got.Face, want)
	}
	got, err = b.tryNew(d, source{Suits: 2}, newPrice{want, new(2.0), nil})
	if err != nil || got.Face == nil || got.Face.Points != 6 || got.Face.Missing != nil {
		t.Errorf("3 health at 2 points each should be worth 6: %v, %+v", err, got)
	}
	if all := cardsOf(t, tryOut(t)); all["rupture"].Face.Missing != nil {
		t.Error("a card that's meant to break the budget doesn't need prices")
	}
}
