package sim

import (
	"fmt"
	"slices"
)

// Square is where an enemy stands. There are two ways to line up:
//
//   - On a grid. It's written as a letter for the column and a number for the row,
//     counting from the front: a1 is the front left. Row 0 is the front.
//   - In single file, seen from the side. The ranks are r1, r2, and so on, and r1 is
//     the closest to you. Anyone past the last rank is waiting for room.
//
// A fight only ever uses one of them. Everything that depends on which is in this
// file.
type Square struct{ Col, Row int }

const (
	GridSize = 3 // columns and rows

	Ranks      = 6 // how many fit in single file
	FrontRanks = 2 // how many of those can reach you, and you them
	pushRanks  = 2 // so a push always gets someone out of the front
	mostRanked = 9 // counting everyone who's waiting

	rankCol = 'r' - 'a' // the column that means single file
)

func rank(row int) Square { return Square{rankCol, row} }

// Ranked is whether this is a place in single file.
func (s Square) Ranked() bool { return s.Col == rankCol }

// Waiting is being too far back to do anything, or have anything done to you.
func (s Square) Waiting() bool { return s.Ranked() && s.Row >= Ranks }

// Front is close enough for an enemy to hit you up close.
func (s Square) Front() bool { return s.Row == 0 || s.Ranked() && s.Row < FrontRanks }

// swept is whether an attack on a whole row, aimed at one square, also hits
// another. In single file, that's the rank on either side.
func (s Square) swept(other Square) bool {
	if s.Ranked() {
		return !other.Waiting() && distance(s.Row, other.Row) <= 1
	}
	return s.Row == other.Row
}

// pushed is where a push would put someone, if there's anywhere to go.
func (s Square) pushed() (to Square, ok bool) {
	if s.Ranked() {
		to = rank(min(s.Row+pushRanks, Ranks-1))
		return to, to != s
	}
	return Square{s.Col, s.Row + 1}, s.Row+1 < GridSize
}

// Place is how to say it to the player.
func (s Square) Place() string {
	if s.Ranked() {
		return fmt.Sprintf("rank %d", s.Row+1)
	}
	return s.String()
}

func (s Square) String() string { return fmt.Sprintf("%c%d", 'a'+s.Col, s.Row+1) }

func (s Square) MarshalText() ([]byte, error) { return []byte(s.String()), nil }

func (s *Square) UnmarshalText(b []byte) error {
	if len(b) == 2 {
		at := Square{Col: int(b[0]) - 'a', Row: int(b[1]) - '1'}
		if within := func(n, size int) bool { return n >= 0 && n < size }; at.Ranked() && within(at.Row, mostRanked) || within(at.Col, GridSize) && within(at.Row, GridSize) {
			*s = at
			return nil
		}
	}
	return fmt.Errorf("%q isn't a square, such as a1, or a rank, such as r1", b)
}

func (f *Fight) enemyAt(s Square) int {
	return slices.IndexFunc(f.Enemies, func(e Enemy) bool { return e.At == s })
}

// canAim is whether there's anyone in a square you could aim at.
func (f *Fight) canAim(s Square) bool { return f.enemyAt(s) >= 0 && !s.Waiting() }

// inTheWay is how much harder it is to reach a square, because of who's in front
// of it. In single file, you can reach past the first of them.
func (f *Fight) inTheWay(target Square) int {
	n := 0
	for _, e := range f.Enemies {
		if e.At.Col == target.Col && e.At.Row < target.Row {
			n++
		}
	}
	if target.Ranked() {
		return max(0, n-(FrontRanks-1))
	}
	return n
}

// freeSquare is where someone new would stand, if there's room. On a grid, that
// fills the back row first, then the middle, from the left. In single file, it's
// behind everyone else, or the furthest gap if the line reaches the end.
func freeSquare(enemies []Enemy) (at Square, ok bool) {
	taken := func(at Square) bool {
		return slices.ContainsFunc(enemies, func(e Enemy) bool { return e.At == at })
	}
	if len(enemies) > 0 && enemies[0].At.Ranked() {
		last := -1
		for _, e := range enemies {
			if !e.At.Waiting() {
				last = max(last, e.At.Row)
			}
		}
		if last+1 < Ranks {
			return rank(last + 1), true
		}
		for row := Ranks - 1; row >= 0; row-- {
			if !taken(rank(row)) {
				return rank(row), true
			}
		}
		return Square{}, false
	}
	for row := GridSize - 1; row >= 0; row-- {
		for col := range GridSize {
			if at := (Square{col, row}); !taken(at) {
				return at, true
			}
		}
	}
	return Square{}, false
}

// advance moves an enemy to the front, or into the line if it was waiting for
// room. If there isn't any, it stays put.
func (f *Fight) advance(e *Enemy) {
	switch {
	case e.At.Waiting():
		if at, free := freeSquare(f.Enemies); free {
			e.At = at
			f.tell(e.num, Event{Kind: EnemyJoined, Target: at})
		}
	case e.At.Ranked():
		for row := range FrontRanks {
			if f.enemyAt(rank(row)) < 0 {
				f.moveTo(e, rank(row))
				return
			}
		}
		f.tell(e.num, Event{Kind: EnemyWaited})
	default:
		f.moveToRow(e, 0)
	}
}

// retreat moves an enemy to the back. In single file, that's behind everyone else.
func (f *Fight) retreat(e *Enemy) {
	if !e.At.Ranked() {
		f.moveToRow(e, GridSize-1)
		return
	}
	others := slices.DeleteFunc(slices.Clone(f.Enemies), func(o Enemy) bool { return o.num == e.num })
	at := rank(FrontRanks)
	if len(others) > 0 {
		behind, free := freeSquare(others)
		if !free {
			f.tell(e.num, Event{Kind: EnemyWaited})
			return
		}
		at.Row = max(at.Row, behind.Row)
	}
	f.moveTo(e, at)
}

// moveToRow takes the nearest free square in a row of the grid, starting with the
// enemy's own column and preferring the left. If the row is full, it stays put.
func (f *Fight) moveToRow(e *Enemy, row int) {
	best := -1
	for col := range GridSize {
		if f.enemyAt(Square{col, row}) < 0 && (best < 0 || distance(col, e.At.Col) < distance(best, e.At.Col)) {
			best = col
		}
	}
	if best < 0 {
		f.tell(e.num, Event{Kind: EnemyWaited})
		return
	}
	f.moveTo(e, Square{best, row})
}

func (f *Fight) moveTo(e *Enemy, at Square) {
	e.At = at
	f.tell(e.num, Event{Kind: EnemyMoved, Target: at})
}

func distance(a, b int) int { return max(a-b, b-a) }

// singleFile lines enemies up in ranks. Anyone who has to be at the front to
// attack goes first.
func singleFile(ids []EnemyID) []Enemy {
	enemies := make([]Enemy, len(ids))
	row := 0
	for _, front := range []bool{true, false} {
		for i, id := range ids {
			if id.needsFront() == front {
				enemies[i] = NewEnemy(id, rank(row))
				row++
			}
		}
	}
	return enemies
}

// neverWaits gives someone the last rank, if they'd have had to wait for room.
func neverWaits(enemies []Enemy, id EnemyID) {
	for i := range enemies {
		if e := &enemies[i]; e.ID == id && e.At.Waiting() {
			for j := range enemies {
				if enemies[j].At == rank(Ranks-1) {
					enemies[j].At, e.At = e.At, enemies[j].At
					return
				}
			}
		}
	}
}

// needsFront is whether any of its attacks only work from the front.
func (id EnemyID) needsFront() bool {
	return slices.ContainsFunc(NewEnemy(id, Square{}).kind().plan, func(m Move) bool { return m.Front })
}
