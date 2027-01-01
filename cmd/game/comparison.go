package main

import (
	"fmt"
	"slices"

	"knifedrop/cmd/game/internal/dialog"
	"knifedrop/engine"
)

// Browsing is client-only. The originating control carries the exact
// card ID or the index of a recipe in this decision's immutable view.
type browse struct {
	page         int
	nav, inspect zone
	pair         engine.Command
	opener       pointerGuard
}

// Invalidate pointer capture with each layout transition. The next input
// must see the new page, even when two clicks arrive before the next draw.
func (a *app) moveFocus(z zone) {
	a.nav = z
	a.held = zone{}
	a.zones = nil
}

// Only entry actions open details. Back restores both page and focus.
func (a *app) compare(z zone) {
	if !a.enabled(z) {
		return
	}
	if z.kind == "forge" {
		a.pair, _ = a.combineCommand(z.id)
	}
	a.inspect = z
	a.moveFocus(zone{})
}

func (a *app) backToList() {
	a.moveFocus(a.inspect)
	a.inspect = zone{}
	a.opener = pointerGuard{}
	a.pair = engine.Command{}
}

// Capture both exact pieces when entering the comparison. Revalidate
// them against the live decision before committing a single combine.
func (a *screens) combineCommand(index engine.ID) (engine.Command, bool) {
	if index < 0 || int(index) >= len(a.view.Merges) {
		return engine.Command{}, false
	}
	m := a.view.Merges[index]
	for _, c := range a.choices {
		if c.Action == "combine" && c.Source == m.Left && c.Target == m.Right {
			return c, true
		}
	}
	return engine.Command{}, false
}

func (a *screens) validPair() bool {
	_, ok := a.currentPair()
	return ok
}

// Making room in the inventory is a decision too, so the command that was
// captured can be out of date while the pieces are still the same.
func (a *screens) currentPair() (engine.Command, bool) {
	c, ok := a.combineCommand(a.inspect.id)
	return c, ok && a.inspect.kind == "forge" && c.Source == a.pair.Source && c.Target == a.pair.Target
}

// Names can repeat. A displayed copy number distinguishes two otherwise
// identical pieces just as it does in the recipe selection.
func (a *screens) piece(id engine.ID) engine.Item {
	for _, item := range a.view.Gear {
		if item.ID == id {
			return item
		}
	}
	return engine.Item{}
}
func (a *screens) pieceName(id engine.ID) string {
	return fmt.Sprintf("%s #%d", a.piece(id).Name, id)
}

func (a *screens) mergeText(field string) string {
	m := a.view.Merges[a.inspect.id]
	switch field {
	case "left.name":
		return a.pieceName(m.Left)
	case "left.effect":
		return a.piece(m.Left).Text
	case "right.name":
		return a.pieceName(m.Right)
	case "right.effect":
		return a.piece(m.Right).Text
	case "result.name":
		return m.Name
	}
	return m.Text + noRoomNote(m.NoRoom)
}

// A branch is meaningful only for its original copy. The engine supplies
// its number, legality, and the actual resulting card.
func (a *screens) branchCommand(number int) (engine.Command, bool) {
	for _, c := range a.choices {
		if c.Action == "upgrade" && c.Source == a.inspect.id && c.Branch == number && a.inspect.kind == "improve" {
			return c, true
		}
	}
	return engine.Command{}, false
}

// Both the current portrait and every branch use this exact deck copy.
func (a *screens) inspectedCard() engine.Card {
	i := slices.IndexFunc(a.view.Deck, func(c engine.Card) bool { return c.ID == a.inspect.id })
	if i < 0 {
		return engine.Card{}
	}
	return a.view.Deck[i]
}

// Use the same bound index as the choice button, even when Lua changes
// orientation or reorders the surrounding card and caption.
func (a *screens) boundCard(c dialog.Cell) engine.Card {
	switch c.Node.Value {
	case "entry.card":
		return a.view.Deck[c.Index]
	case "branch.card":
		return a.inspectedCard().Upgrades[c.Index]
	}
	return a.inspectedCard()
}

// All surfaces draw the same card and sockets. Only the paid offers
// register an inspection area and a focus preview beside the panel.
func (a *screens) portraitCell(p pen, c dialog.Cell) {
	if c.Node.Value == "offer.card" {
		a.offerPortrait(p, c)
		return
	}
	card := a.boundCard(c)
	p.sized(min(c.W/236, c.H/308)).to(-110, -152).cardPortrait(card)
}
