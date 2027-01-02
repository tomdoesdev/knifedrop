package main

import (
	"os"
	"testing"

	"knifedrop/content"
	"knifedrop/internal/check"
)

// A direct field and the same unconditional operation use one price.
// A possible later reaction does not earn its value on every play.
func TestOperationPrice(t *testing.T) {
	prices := priceList{"block": 0.5}
	c := content.Card{Block: 4, Effects: []content.Effect{{When: "played", Op: "block", Amount: 2}}}
	got := estimate(&content.Pack{}, c, prices)
	check.ErrorIf(t, got.Points != 3 || got.Partial, "played effect missing: %+v", got)
	c.Effects[0].When = "hit"
	got = estimate(&content.Pack{}, c, prices)
	check.ErrorIf(t, got.Points != 2 || !got.Partial, "conditional effect counted: %+v", got)
}

// Strikes repeat the damage only. A sweep needs a line of enemies before
// its full value is known, and conditional block can't be promised.
func TestPriceOfAnAttack(t *testing.T) {
	prices := priceList{"damage": 1, "block": 1}
	c := content.Card{Damage: 3, Hits: 2, Block: 4}
	got := estimate(&content.Pack{}, c, prices)
	check.ErrorIf(t, got.Points != 10 || got.Partial, "two strikes: %+v", got)
	c.To = "enemies"
	got = estimate(&content.Pack{}, c, prices)
	check.ErrorIf(t, !got.Partial, "sweep: %+v", got)
	c.To = ""
	c.Effects = []content.Effect{{When: "played", Every: 2, Op: "block", Amount: 4}}
	got = estimate(&content.Pack{}, c, prices)
	check.ErrorIf(t, got.Points != 10 || !got.Partial, "conditional block: %+v", got)
}

// Every price that an operation asks for has to be in the file.
func TestEveryOperationHasItsPrice(t *testing.T) {
	prices, err := readPrices(os.DirFS("../.."))
	check.NoError(t, err)
	for _, a := range content.Actions() {
		_, ok := prices[a.Price]
		check.ErrorIf(t, a.Price != "" && !ok, "%s has no price for %q", a.Name, a.Price)
	}
}
