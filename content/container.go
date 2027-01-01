package content

import (
	"slices"

	"knifedrop/internal/fit"
)

// MaxGrid keeps cells readable in the window, whatever an author draws.
const MaxGrid = 8

// A Container is somewhere to put gear. A slot holds one item and ignores its
// shape. Rows draw a grid instead, where "#" is a cell and "." is a gap.
type Container struct {
	Name    string
	Slot    bool
	Accepts []string // kinds of gear, or everything when empty
	Rows    []string
}

func (c Container) Takes(g Gear) bool {
	return len(c.Accepts) == 0 || slices.Contains(c.Accepts, g.Kind)
}

// Cells is one cell for a slot. Loading has already checked the rows.
func (c Container) Cells() fit.Shape { return drawn(c.Rows) }
func (g Gear) Cells() fit.Shape      { return drawn(g.Shape) }

func drawn(rows []string) fit.Shape {
	if len(rows) == 0 {
		return fit.Shape{{}}
	}
	s, _ := fit.Read(rows)
	return s
}

func (p *Pack) containers(v *checks) {
	kinds := p.kinds()
	for id, g := range named("gear", p.Gear) {
		v.want(tidy(g.Shape), id, "draw a joined shape with # and ., without empty edges")
	}
	for id, c := range named("containers", p.Containers) {
		v.want(c.Name != "", id, "need a name")
		v.want(c.Slot == (len(c.Rows) == 0), id, "need either slot or rows")
		v.want(drawable(c.Rows), id, "draw equal rows with # and ., at most 8 by 8")
		for _, kind := range c.Accepts {
			v.want(kinds[kind], id, "no gear is the kind "+kind)
		}
	}
	for id, h := range named("classes", p.Classes) {
		p.storage(v, id, h)
	}
}

func drawable(rows []string) bool {
	if len(rows) == 0 {
		return true
	}
	_, err := fit.Read(rows)
	return err == nil && len(rows) <= MaxGrid && len(rows[0]) <= MaxGrid
}

func tidy(rows []string) bool { return drawable(rows) && drawn(rows).Tidy() }

// Any class can find any gear, so each piece needs somewhere to go.
func (p *Pack) storage(v *checks, id string, h Class) {
	refs(v, id, p.Gear, h.Gear...)
	refs(v, id, p.Containers, h.Containers...)
	v.want(len(slices.Compact(slices.Sorted(slices.Values(h.Containers)))) == len(h.Containers), id, "list each container once")
	v.want((h.Inventory == "") == (len(h.Containers) == 0), id, "name an inventory window if there are containers")
	if len(h.Containers) == 0 {
		return
	}
	for name, g := range p.Gear {
		v.want(slices.ContainsFunc(h.Containers, func(c string) bool { return p.Containers[c].holds(g) }), id, "nowhere to put "+name)
	}
}

// Holds asks about an empty container.
func (c Container) holds(g Gear) bool {
	if !c.Takes(g) || !drawable(c.Rows) || !tidy(g.Shape) {
		return false
	}
	return c.Slot || slices.ContainsFunc(g.Cells().Turns(), c.fits)
}

func (c Container) fits(s fit.Shape) bool {
	grid := c.Cells()
	return slices.ContainsFunc(grid, func(at fit.Cell) bool {
		return s.At(at.X-s[0].X, at.Y-s[0].Y).Within(grid)
	})
}
