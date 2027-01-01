package model

import (
	"slices"

	core "knifedrop/content"
	"knifedrop/internal/fit"
)

// Working is the gear whose effects apply, in the order it was found.
func (h Hero) Working(class core.Class) []Copy {
	if len(class.Containers) == 0 {
		return h.Gear
	}
	var out []Copy
	for _, g := range h.Gear {
		if _, placed := h.Places[g.ID]; placed {
			out = append(out, g)
		}
	}
	return out
}

// Beside lists the gear that touches this piece in a grid, each once. A slot
// has no neighbours, and neither does the backpack.
func (h Hero) Beside(id ID, p *core.Pack) []string {
	mine := h.cells(id, p)
	var out []string
	for _, g := range h.Gear {
		if g.ID != id && h.Places[g.ID].Container == h.Places[id].Container && touching(mine, h.cells(g.ID, p)) {
			out = append(out, g.Key)
		}
	}
	return out
}

// Cells is empty for anything that isn't in a grid.
func (h Hero) cells(id ID, p *core.Pack) fit.Shape {
	at, placed := h.Places[id]
	i := slices.IndexFunc(h.Gear, func(g Copy) bool { return g.ID == id })
	if !placed || i < 0 || p.Containers[at.Container].Slot {
		return nil
	}
	return p.Gear[h.Gear[i].Key].Cells().Turns()[at.Turn].At(at.X, at.Y)
}

func touching(a, b fit.Shape) bool {
	return slices.ContainsFunc(a, func(c fit.Cell) bool {
		return slices.ContainsFunc(b, func(d fit.Cell) bool { return fit.Touch(c, d) })
	})
}
