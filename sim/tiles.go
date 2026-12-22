package sim

import (
	"slices"
	"strings"
)

// Point is a tile on a floor of the dungeon. 0,0 is the top left.
type Point struct {
	X int `json:"x"`
	Y int `json:"y"`
}

// steps is how many moves apart two tiles are, if nothing's in the way. A
// diagonal move is one step.
func (p Point) steps(q Point) int { return max(distance(p.X, q.X), distance(p.Y, q.Y)) }

// within says whether q is inside a circle around p.
func (p Point) within(radius int, q Point) bool {
	x, y := p.X-q.X, p.Y-q.Y
	return x*x+y*y <= radius*radius+radius // the extra makes it look rounder
}

// Direction is one of the eight ways you can step.
type Direction string

// Directions are the straight ones first, so a path only turns when it has to.
var Directions = []Direction{"n", "e", "s", "w", "ne", "se", "sw", "nw"}

// From is the next tile that way.
func (d Direction) From(p Point) Point { return around(p)[slices.Index(Directions, d)] }

// around is the eight tiles next to one, in the same order as Directions.
func around(p Point) [8]Point {
	x, y := p.X, p.Y
	return [8]Point{{x, y - 1}, {x + 1, y}, {x, y + 1}, {x - 1, y}, {x + 1, y - 1}, {x + 1, y + 1}, {x - 1, y + 1}, {x - 1, y - 1}}
}

// What a tile can be. Maps are drawn with these.
const (
	Unknown     = ' '
	Wall        = '#'
	FakeWall    = '%' // looks like a wall, until you can see through illusions
	Ground      = '.'
	Moss        = '"'
	Rubble      = ','
	Water       = '~' // only shallow
	Door        = '+' // swings shut behind you, so you can't see through it
	IronDoor    = '=' // locked
	OpenDoor    = '/' // an iron door you've been through
	Brazier     = '*' // lights up what's around it
	StairsUp    = '<' // the way out, on the first floor
	StairsDown  = '>'
	Shrine      = '_'
	SpentShrine = '-'
)

var tileNames = map[byte]string{
	Wall: "a stone wall", FakeWall: "a wall that isn't there", Ground: "bare stone", Moss: "moss", Rubble: "rubble",
	Water: "shallow water", Door: "a door", IronDoor: "a locked iron door", OpenDoor: "an open iron door",
	Brazier: "a burning brazier", StairsUp: "stairs up", StairsDown: "stairs down", Shrine: "a shrine", SpentShrine: "a silent shrine",
}

// TileName describes a tile to the player.
func TileName(tile byte) string { return tileNames[tile] }

// needs says which effect gets you past a tile. It's never an item, so anything
// that gives you the effect will do.
var needs = map[byte]EffectID{IronDoor: "opens_iron", FakeWall: "true_sight"}

func walkable(tile byte) bool {
	switch tile {
	case Ground, Moss, Rubble, Water, Door, OpenDoor, StairsUp, StairsDown, Shrine, SpentShrine:
		return true
	}
	return false
}

func seeThrough(tile byte) bool { return walkable(tile) && tile != Door || tile == Brazier }

// Map is a floor drawn as text, with a row in each string.
type Map []string

// At is the tile at a point. Everything outside the map is wall.
func (m Map) At(p Point) byte {
	if p.Y < 0 || p.Y >= len(m) || p.X < 0 || p.X >= len(m[p.Y]) {
		return Wall
	}
	return m[p.Y][p.X]
}

func (m Map) set(p Point, tile byte) {
	row := []byte(m[p.Y])
	row[p.X] = tile
	m[p.Y] = string(row)
}

func (m Map) width() int { return len(m[0]) }

func (m Map) index(p Point) int { return p.Y*m.width() + p.X }

func (m Map) contains(p Point) bool { return p.Y >= 0 && p.Y < len(m) && p.X >= 0 && p.X < m.width() }

// find is where a tile first appears.
func (m Map) find(tile byte) (Point, bool) {
	for y, row := range m {
		if x := strings.IndexByte(row, tile); x >= 0 {
			return Point{x, y}, true
		}
	}
	return Point{}, false
}

// points are all of them, in reading order.
func (m Map) points() []Point {
	all := make([]Point, 0, len(m)*m.width())
	for y := range m {
		for x := range m.width() {
			all = append(all, Point{x, y})
		}
	}
	return all
}

// distances is how many steps each tile is from a target, or -1 if there's no
// way. The target itself doesn't have to be open.
func (m Map) distances(target Point, open func(Point) bool) []int {
	far := slices.Repeat([]int{-1}, len(m)*m.width())
	if !m.contains(target) {
		return far
	}
	far[m.index(target)] = 0
	queue := append(make([]Point, 0, len(far)), target)
	for i := 0; i < len(queue); i++ {
		next := far[m.index(queue[i])] + 1
		for _, p := range around(queue[i]) {
			if m.contains(p) && far[m.index(p)] < 0 && open(p) {
				far[m.index(p)] = next
				queue = append(queue, p)
			}
		}
	}
	return far
}

// toward is the step that gets closest to where distances were measured from.
func (m Map) toward(from Point, far []int) (Direction, bool) {
	var best Direction
	least := far[m.index(from)]
	if least < 0 {
		least = len(far) // it can still walk out of somewhere closed
	}
	for _, d := range Directions {
		if p := d.From(from); m.contains(p) && far[m.index(p)] >= 0 && far[m.index(p)] < least {
			best, least = d, far[m.index(p)]
		}
	}
	return best, best != ""
}

// sight is every tile you could see from somewhere, if they were all lit. It's
// symmetric: if you can see someone, they can see you.
//
// This is Albert Ford's symmetric shadowcasting. It looks along each row of
// tiles in turn, going outwards, and narrows the view whenever a wall gets in
// the way. Slopes are fractions, so it's exact.
func (m Map) sight(from Point, clear func(Point) bool) []bool {
	seen := make([]bool, len(m)*m.width())
	seen[m.index(from)] = true
	for _, turn := range []func(depth, col int) Point{
		func(depth, col int) Point { return Point{from.X + col, from.Y - depth} },
		func(depth, col int) Point { return Point{from.X + col, from.Y + depth} },
		func(depth, col int) Point { return Point{from.X + depth, from.Y + col} },
		func(depth, col int) Point { return Point{from.X - depth, from.Y + col} },
	} {
		var look func(depth int, start, end slope)
		look = func(depth int, start, end slope) {
			blocked, first := false, true
			for col := start.roundUp(depth); col <= end.roundDown(depth); col++ {
				p := turn(depth, col)
				inside := m.contains(p)
				open := inside && clear(p)
				if inside && (!open || start.atMost(depth, col) && end.atLeast(depth, col)) {
					seen[m.index(p)] = true
				}
				edge := slope{2*col - 1, 2 * depth}
				if !first && blocked && open {
					start = edge
				}
				if !first && !blocked && !open {
					look(depth+1, start, edge)
				}
				blocked, first = !open, false
			}
			if !first && !blocked {
				look(depth+1, start, end)
			}
		}
		look(1, slope{-1, 1}, slope{1, 1})
	}
	return seen
}

// slope is a fraction, and its bottom is never negative.
type slope struct{ top, bottom int }

func (s slope) roundUp(depth int) int { return floorDiv(2*depth*s.top+s.bottom, 2*s.bottom) }

func (s slope) roundDown(depth int) int { return -floorDiv(-(2*depth*s.top - s.bottom), 2*s.bottom) }

func (s slope) atMost(depth, col int) bool { return depth*s.top <= col*s.bottom }

func (s slope) atLeast(depth, col int) bool { return depth*s.top >= col*s.bottom }

func floorDiv(a, b int) int {
	if q := a / b; a%b >= 0 {
		return q
	} else {
		return q - 1
	}
}
