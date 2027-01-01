package dialog

import (
	"fmt"
	"slices"

	"knifedrop/content"
)

// Cells below this are hard to hit and hide the pictures.
const smallestCell = 72

// CaptionHeight is the room for a container's name above its box.
const CaptionHeight = 44

// Slots, grids and the backpack hold items. A slot takes a height, and the
// others reserve a box of cells. Layouts load before a run exists, so the
// size can't come from the content. The client checks that the two agree.
func (n Node) Holds() bool { return n.Kind == "slot" || n.Kind == "grid" || n.Kind == "backpack" }

func (c contract) hasTray() bool { return slices.Contains(c.fields, "backpack") }

func (v check) container(n Node, repeated bool) error {
	if !v.hasTray() || repeated {
		return fmt.Errorf("kind: %s belongs in an inventory window", n.Kind)
	}
	if n.Text != "" || n.groupFields() || n.buttonOptions() {
		return fmt.Errorf("%s: unexpected field", n.Kind)
	}
	if err := n.box(); err != nil {
		return err
	}
	if n.Kind == "backpack" {
		*v.capacity = n.capacity()
	}
	return v.once(n)
}

func (v check) once(n Node) error {
	if (n.Kind == "backpack") != (n.Value == "") {
		return fmt.Errorf("value: name the container on a slot or grid")
	}
	if n.Kind == "backpack" {
		v.seen["backpack"]++
		return nil
	}
	v.seen["container"]++
	v.seen["container "+n.Value]++
	if v.seen["container "+n.Value] > 1 {
		return fmt.Errorf("value: duplicate container %s", n.Value)
	}
	return nil
}

func (n Node) box() error {
	if n.Kind == "slot" {
		return n.slot()
	}
	if n.Height != 0 || n.Cell < smallestCell || n.Cell > 160 {
		return fmt.Errorf("cell: use %d to 160, without a height", smallestCell)
	}
	if min(n.Columns, n.Rows) < 1 || max(n.Columns, n.Rows) > content.MaxGrid {
		return fmt.Errorf("columns and rows: use 1 to %d", content.MaxGrid)
	}
	return nil
}

func (n Node) slot() error {
	if n.Columns != 0 || n.Rows != 0 || n.Cell != 0 || n.Height < smallestCell || n.badSize() {
		return fmt.Errorf("slot: use a height from %d to 540", smallestCell)
	}
	return nil
}

// Containers lists the slots and grids of an inventory window.
func (s Sheet) Containers() []Node { return containers(s.Children) }

func containers(nodes []Node) []Node {
	var out []Node
	for _, n := range nodes {
		if n.Kind == "slot" || n.Kind == "grid" {
			out = append(out, n)
		}
		out = append(out, containers(n.Children)...)
	}
	return out
}

// Fits checks a class's container against the box the author reserved.
func (n Node) Fits(slot bool, columns, rows int) bool {
	if slot {
		return n.Kind == "slot"
	}
	return n.Kind == "grid" && columns <= n.Columns && rows <= n.Rows
}
