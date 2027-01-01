package run

import (
	"slices"

	core "knifedrop/content"
	"knifedrop/engine/internal/model"
	"knifedrop/internal/fit"
)

type place = model.Place

// A bag answers where one hero's gear can go. A class without containers has
// no bag, and all its gear works.
type bag struct {
	*hero
	pack  *core.Pack
	names []string
}

func (s *state) bag(p *core.Pack, class string) bag {
	return bag{&s.Hero, p, p.Classes[class].Containers}
}
func (r *Run) bag() bag         { return r.live.bag(r.content.p, r.start.Class) }
func (t *transaction) bag() bag { return t.state.bag(t.pack, t.start.Class) }

func (b bag) gear(id ID) (core.Gear, bool) {
	i := slices.IndexFunc(b.Gear, func(g copyID) bool { return g.ID == id })
	if i < 0 {
		return core.Gear{}, false
	}
	return b.pack.Gear[b.Gear[i].Key], true
}

// Cells are where the item would be. A slot is one cell, whatever goes in it.
func (b bag) cells(g core.Gear, at place) (fit.Shape, bool) {
	c := b.pack.Containers[at.Container]
	if !slices.Contains(b.names, at.Container) || !c.Takes(g) {
		return nil, false
	}
	if c.Slot {
		return c.Cells(), at == place{Container: at.Container}
	}
	turns := g.Cells().Turns()
	if at.Turn < 0 || at.Turn >= len(turns) {
		return nil, false
	}
	s := turns[at.Turn].At(at.X, at.Y)
	return s, s.Within(c.Cells())
}

// Under lists the items this one would land on, apart from any being moved.
func (b bag) under(g core.Gear, at place, moving ...ID) ([]ID, bool) {
	mine, ok := b.cells(g, at)
	if !ok {
		return nil, false
	}
	var hit []ID
	for _, x := range b.Gear {
		if !slices.Contains(moving, x.ID) && b.hits(x, at.Container, mine) {
			hit = append(hit, x.ID)
		}
	}
	return hit, true
}

func (b bag) hits(x copyID, container string, mine fit.Shape) bool {
	at, placed := b.Places[x.ID]
	if !placed || at.Container != container {
		return false
	}
	theirs, _ := b.cells(b.pack.Gear[x.Key], at)
	return mine.Overlaps(theirs)
}

// Everywhere lists each position in each container, best first.
func (b bag) everywhere(g core.Gear) []place {
	var out []place
	for _, name := range b.names {
		if b.pack.Containers[name].Slot {
			out = append(out, place{Container: name})
			continue
		}
		for turn := range g.Cells().Turns() {
			out = append(out, corners(name, b.pack.Containers[name].Rows, turn)...)
		}
	}
	return out
}

// The corner of a shape can be over a gap, so cells alone would miss places.
func corners(name string, rows []string, turn int) []place {
	var out []place
	for y, row := range rows {
		for x := range row {
			out = append(out, place{Container: name, X: x, Y: y, Turn: turn})
		}
	}
	return out
}

func (b bag) first(g core.Gear, moving ...ID) (place, bool) {
	for _, at := range b.everywhere(g) {
		if hit, ok := b.under(g, at, moving...); ok && len(hit) == 0 {
			return at, true
		}
	}
	return place{}, false
}

// NoRoom warns that a new item would go in the backpack. Ingredients leave first.
func (b bag) noRoom(key string, used ...ID) bool {
	if key == "" || len(b.names) == 0 {
		return false
	}
	_, ok := b.first(b.pack.Gear[key], used...)
	return !ok
}

func (b bag) settle(id ID) {
	g, _ := b.gear(id)
	if at, ok := b.first(g, id); ok {
		b.Places[id] = at
	}
}

// Reject a place that the item doesn't fit, or that two items share.
func (b bag) valid() bool {
	for id, at := range b.Places {
		g, owned := b.gear(id)
		hit, ok := b.under(g, at, id)
		if !owned || !ok || len(hit) > 0 {
			return false
		}
	}
	return true
}

// Every new item comes through here, and takes a free place by itself.
func (s *state) gain(p *core.Pack, class, key string) {
	x := s.Copy(key)
	s.Hero.Gear = append(s.Hero.Gear, x)
	s.bag(p, class).settle(x.ID)
}

type stow struct {
	id ID
	at place
}
type unequip struct{ id ID }

// The item that was there goes wherever a new one would.
func (c stow) apply(t *transaction) error {
	g, _ := t.bag().gear(c.id)
	hit, _ := t.bag().under(g, c.at, c.id)
	for _, id := range hit {
		delete(t.Hero.Places, id)
	}
	t.Hero.Places[c.id] = c.at
	for _, id := range hit {
		t.bag().settle(id)
	}
	return nil
}
func (c unequip) apply(t *transaction) error { delete(t.Hero.Places, c.id); return nil }

// Moves lists where one item can go. They are legal, but not a way forward,
// so Choices leaves them out. Landing on one other item swaps it out.
func (r *Run) Moves(id ID) []Command {
	b := r.bag()
	g, owned := b.gear(id)
	if !owned || r.Finished() || r.live.Combat != nil {
		return nil
	}
	o := options{number: r.live.Number}
	for _, at := range b.everywhere(g) {
		if hit, ok := b.under(g, at, id); ok && len(hit) < 2 && b.Places[id] != at {
			o.add(Command{Action: "stow", Source: id, Place: at})
		}
	}
	if _, placed := b.Places[id]; placed {
		o.add(Command{Action: "unequip", Source: id})
	}
	return o.all
}

func (r *Run) legal(c Command) bool {
	if c.Action == "stow" || c.Action == "unequip" {
		return slices.Contains(r.Moves(c.Source), c)
	}
	return slices.Contains(r.Choices(), c)
}
