package main

import (
	"maps"
	"slices"
	"strings"

	"knifedrop/cmd/game/internal/dialog"
	"knifedrop/engine"
)

var (
	single = engine.Shape{{X: 0, Y: 0}}
	bar    = engine.Shape{{X: 0, Y: 0}, {X: 1, Y: 0}}
	post   = engine.Shape{{X: 0, Y: 0}, {X: 0, Y: 1}}
	crook  = engine.Shape{{X: 0, Y: 0}, {X: 1, Y: 0}, {X: 0, Y: 1}, {X: 0, Y: 2}}
)

// One item for each kind of shape. The places never overlap, and anything
// that a small grid can't hold goes in the backpack instead.
func sampleItems() []engine.Item {
	return []engine.Item{
		{ID: 1, Name: "Shepherd's crook", Text: "After a direct hit, deal 2 more damage.", Art: "shepherds_crook", Kind: "weapon", Turns: crook.Turns(), Place: engine.Place{X: 0, Y: 0}},
		{ID: 2, Name: "Grudge plate", Text: "Gain 2 block at the start of your turn.", Art: "grudge_plate", Kind: "armour", Turns: block(2).Turns(), Place: engine.Place{X: 2, Y: 0}},
		{ID: 3, Name: "War horn", Text: "Your first attack deals 4 more damage.", Art: "war_horn", Kind: "charm", Turns: []engine.Shape{bar, post}, Place: engine.Place{X: 1, Y: 2}},
		{ID: 4, Name: "Spiked knuckles", Text: "Hits of 15 or more deal 6 extra damage.", Art: "spiked_knuckles", Kind: "weapon", Turns: []engine.Shape{single}},
		{ID: 5, Name: "Ragged cloak", Text: "Each card you play also gives 1 block.", Art: "ragged_cloak", Kind: "armour", Turns: []engine.Shape{bar, post}},
	}
}

// Build each example from the window itself, so an author can add one or
// rename a container and see it here straight away.
func inventorySamples(sheets map[string]dialog.Sheet) []example {
	var out []example
	for _, name := range slices.Sorted(maps.Keys(sheets)) {
		window, ok := strings.CutPrefix(name, dialog.Inventories)
		if !ok {
			continue
		}
		v := engine.View{Decision: engine.Table, Inventory: window}
		for _, n := range sheets[name].Containers() {
			v.Containers = append(v.Containers, sampleBox(n))
		}
		v.Gear = settled(v.Containers)
		out = append(out, example{"Inventory · " + window, "gear", v, nil})
	}
	return out
}

func sampleBox(n dialog.Node) engine.Container {
	title := strings.ToUpper(n.Value[:1]) + n.Value[1:]
	if n.Kind == "slot" {
		return engine.Container{Key: n.Value, Name: title, Slot: true, Columns: 1, Rows: 1, Cells: single}
	}
	box := engine.Container{Key: n.Value, Name: title, Columns: n.Columns, Rows: n.Rows}
	for i := range n.Columns * n.Rows {
		box.Cells = append(box.Cells, engine.Cell{X: i % n.Columns, Y: i / n.Columns})
	}
	return box
}

// Fill the slots first, then put the rest in the first grid.
func settled(boxes []engine.Container) []engine.Item {
	items := sampleItems()
	grid := slices.IndexFunc(boxes, func(b engine.Container) bool { return !b.Slot })
	slots := slices.DeleteFunc(slices.Clone(boxes), func(b engine.Container) bool { return !b.Slot })
	for i := range items {
		at := &items[i]
		if i < len(slots) {
			at.Place = engine.Place{Container: slots[i].Key}
		} else if i < 3 && grid >= 0 && at.Cells().Within(boxes[grid].Cells) {
			at.Place.Container = boxes[grid].Key
		} else {
			at.Place = engine.Place{}
		}
	}
	return items
}

// The preview has no engine to ask, so it offers any place inside a box.
// Dropping an item there only says what the game would do.
func (a *app) sampleMoves(id engine.ID) []engine.Command {
	out := []engine.Command{{Action: "unequip", Source: id}}
	for _, box := range a.view.Containers {
		for _, at := range samplePlaces(box, a.view.Item(id).Turns) {
			out = append(out, engine.Command{Action: "stow", Source: id, Place: at})
		}
	}
	return out
}

func samplePlaces(box engine.Container, turns []engine.Shape) []engine.Place {
	if box.Slot {
		return []engine.Place{{Container: box.Key}}
	}
	var out []engine.Place
	for i := range len(turns) * len(box.Cells) {
		turn, c := i%len(turns), box.Cells[i/len(turns)]
		if turns[turn].At(c.X, c.Y).Within(box.Cells) {
			out = append(out, engine.Place{Container: box.Key, X: c.X, Y: c.Y, Turn: turn})
		}
	}
	return out
}
