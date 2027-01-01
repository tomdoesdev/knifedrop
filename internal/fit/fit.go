// Package fit answers whether shapes fit in a grid. It knows nothing about items or runs.
package fit

import (
	"cmp"
	"errors"
	"slices"
	"strings"
)

// Cell counts from the top left.
type Cell struct{ X, Y int }

// Shape lists its cells from the top left, row by row.
type Shape []Cell

// Read turns rows into cells. "#" is a cell and "." is a gap.
func Read(rows []string) (Shape, error) {
	var s Shape
	for y, row := range rows {
		if len(row) != len(rows[0]) || strings.Trim(row, "#.") != "" {
			return nil, errors.New("draw equal rows with # for a cell and . for a gap")
		}
		s = append(s, across(row, y)...)
	}
	if len(s) == 0 {
		return nil, errors.New("draw at least one cell")
	}
	return s, nil
}

func across(row string, y int) (s Shape) {
	for x, mark := range row {
		if mark == '#' {
			s = append(s, Cell{x, y})
		}
	}
	return s
}

// Tidy means nothing is wasted at an edge, so turning never shifts the shape.
func (s Shape) Tidy() bool { return slices.Equal(s, s.corner()) && s.joined() }

func (s Shape) joined() bool {
	seen := Shape{s[0]}
	for i := 0; i < len(seen); i++ {
		for _, c := range s {
			if Touch(seen[i], c) && !slices.Contains(seen, c) {
				seen = append(seen, c)
			}
		}
	}
	return len(seen) == len(s)
}

// Touch is sharing an edge.
func Touch(a, b Cell) bool {
	dx, dy := a.X-b.X, a.Y-b.Y
	return dx*dx+dy*dy == 1
}

func (s Shape) corner() Shape {
	x, y := s[0].X, s[0].Y
	for _, c := range s {
		x, y = min(x, c.X), min(y, c.Y)
	}
	return s.At(-x, -y)
}

// At moves every cell and keeps the reading order.
func (s Shape) At(x, y int) Shape {
	out := make(Shape, len(s))
	for i, c := range s {
		out[i] = Cell{c.X + x, c.Y + y}
	}
	slices.SortFunc(out, func(a, b Cell) int { return cmp.Or(a.Y-b.Y, a.X-b.X) })
	return out
}

// Turns lists each different way round, clockwise from how it was drawn.
// A square has one, a bar has two.
func (s Shape) Turns() []Shape {
	out := []Shape{s}
	for next := s.quarter(); !slices.Equal(next, s); next = next.quarter() {
		out = append(out, next)
	}
	return out
}

func (s Shape) quarter() Shape {
	out := make(Shape, len(s))
	for i, c := range s {
		out[i] = Cell{-c.Y, c.X}
	}
	return out.corner()
}

// Within reports whether every cell of s is one of the grid's.
func (s Shape) Within(grid Shape) bool {
	for _, c := range s {
		if !slices.Contains(grid, c) {
			return false
		}
	}
	return true
}

func (s Shape) Overlaps(other Shape) bool {
	return slices.ContainsFunc(s, func(c Cell) bool { return slices.Contains(other, c) })
}

// Span is the size of the smallest box around a tidy shape.
func (s Shape) Span() (w, h int) {
	for _, c := range s {
		w, h = max(w, c.X+1), max(h, c.Y+1)
	}
	return w, h
}
