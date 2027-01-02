package main

import (
	"io/fs"

	"knifedrop/content"
	"knifedrop/internal/luafile"
)

// priceFile is in the project and not in the app, so you can change a number and try again.
const priceFile = "cmd/studio/prices.lua"

// priceList is what 1 of each thing is worth, by the name in the file.
type priceList map[string]float64

func readPrices(project fs.FS) (priceList, error) {
	var all priceList
	err := luafile.Run(project, priceFile, luafile.Words{"prices": func(b []byte) error { return luafile.Strictly(b, &all) }})
	return all, err
}

type cardEstimate struct {
	Name    string
	Points  float64
	Partial bool
}

// Sum base values in a stable order. Played effects can use the same
// price as the corresponding direct field. Never guess a condition,
// a check, a scripted request, how many enemies an effect reaches or a price the designer has not supplied.
func estimate(p *content.Pack, c content.Card, prices priceList) cardEstimate {
	result := cardEstimate{Name: c.Name, Partial: unpriced(c)}
	if c.Sweeps() {
		result.Partial = true
	} else {
		result.add(prices, content.ActionOf("damage").Price, c.Damage*c.Strikes())
	}
	result.add(prices, content.ActionOf("block").Price, c.Block)
	result.add(prices, "delay", c.Delay)
	for _, e := range c.Effects {
		e = p.Meaning(e)
		price := content.ActionOf(e.Op).Price
		if e.When != "played" || e.To != "" || e.Rank != 0 || e.Counts() || !e.Only.Empty() || price == "" {
			result.Partial = true
			continue
		}
		result.add(prices, price, e.Amount)
	}
	return result
}

// A missing estimate must never prevent trying the card in combat.
func (c *cardEstimate) add(prices priceList, key string, n int) {
	if n == 0 {
		return
	}
	value, ok := prices[key]
	if !ok {
		c.Partial = true
		return
	}
	c.Points += value * float64(n)
}

func unpriced(c content.Card) bool {
	return c.Mark != "" || c.RankBonus != 0 || c.Dispel || c.Interrupt || len(c.Reveal) > 0 || c.ExtraDice > 0 || c.Cover != ""
}
