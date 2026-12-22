package sim

import (
	"fmt"
	"slices"
)

// Square is a place on the enemy grid. Row 0 is the front.
//
// It's written as a letter for the column and a number for the row, counting
// from the front: a1 is the front left.
type Square struct{ Col, Row int }

// GridSize is how many columns and rows the grid has.
const GridSize = 3

func (s Square) String() string { return fmt.Sprintf("%c%d", 'a'+s.Col, s.Row+1) }

func (s Square) MarshalText() ([]byte, error) { return []byte(s.String()), nil }

func (s *Square) UnmarshalText(b []byte) error {
	if len(b) != 2 || b[0] < 'a' || b[0] > 'c' || b[1] < '1' || b[1] > '3' {
		return fmt.Errorf("%q isn't a square, such as a1", b)
	}
	*s = Square{Col: int(b[0] - 'a'), Row: int(b[1] - '1')}
	return nil
}

func (f *Fight) enemyAt(s Square) int {
	return slices.IndexFunc(f.Enemies, func(e Enemy) bool { return e.At == s })
}

// freeSquare fills the back row first, then the middle, from the left. There
// might not be one.
func freeSquare(enemies []Enemy) (at Square, ok bool) {
	for row := GridSize - 1; row >= 0; row-- {
		for col := range GridSize {
			at := Square{col, row}
			if !slices.ContainsFunc(enemies, func(e Enemy) bool { return e.At == at }) {
				return at, true
			}
		}
	}
	return Square{}, false
}
