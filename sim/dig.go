package sim

import (
	"fmt"
	"math/rand/v2"
	"slices"
)

// DungeonPlan says what a dungeon should have in it. Drawing it with a seed gives
// a different one each time.
type DungeonPlan struct {
	ID     string
	Name   string
	Floors []FloorPlan
}

type FloorPlan struct {
	Name    string
	Packs   int         // how many to put here
	Enemies [][]EnemyID // the packs to choose from
	Loot    int         // how many items to leave lying around
	Items   []CardID    // the ones to choose from. Listing one twice makes it likelier
	Always  []CardID    // these are always here somewhere
	Locked  []CardID    // behind an iron door, with a key somewhere else on the floor
	Guards  []EnemyID   // asleep in there with them
	Hidden  []CardID    // behind a fake wall
	Gear    []string    // one of these is lying around
	Shrine  bool
}

const (
	floorWidth  = 60
	floorHeight = 28
	mostRooms   = 30
	leastRooms  = 9 // not counting corridors
	digTries    = 2500
	mostLoops   = 5
	loopGain    = 18 // a shortcut has to save this many steps
	ironKey     = CardID("iron_key")
)

// Draw makes the whole dungeon at once, so going back up a floor is no surprise.
func (p DungeonPlan) Draw(seed uint64) DungeonKind {
	var k DungeonKind
	for i, floor := range p.Floors {
		luck := rand.New(rand.NewPCG(seed, 1<<40+uint64(i)))
		k.Floors = append(k.Floors, floor.draw(luck, i == len(p.Floors)-1))
	}
	return k
}

// draw keeps trying until there's a floor with room for everything. It's nearly
// always the first.
func (p FloorPlan) draw(luck *rand.Rand, last bool) FloorKind {
	for range 100 {
		d := &digger{luck: luck, legend: map[string]Thing{}, letters: map[string]byte{}}
		d.dig()
		if d.furnish(p, last) {
			f := FloorKind{Name: p.Name, Legend: d.legend}
			for _, row := range d.tiles {
				f.Map = append(f.Map, string(row))
			}
			return f
		}
	}
	panic(fmt.Sprintf("nothing fits in the %s", p.Name))
}

// digger carves one floor out of solid rock. Each new room is joined to one
// that's already there, so you can always get everywhere.
type digger struct {
	luck    *rand.Rand
	tiles   [][]byte
	rooms   []*dugRoom
	legend  map[string]Thing
	letters map[string]byte // for each item, and for gear
	packs   int
	full    bool // something didn't fit
}

type dugRoom struct {
	tiles    []Point
	door     Point
	from     *dugRoom // the one it was joined to
	joined   int      // how many were joined to it
	corridor bool
	sealed   bool // you need something to get in
}

func (d *digger) at(p Point) byte {
	if p.X < 1 || p.Y < 1 || p.X >= floorWidth-1 || p.Y >= floorHeight-1 {
		return Unknown // the edge, which nothing can be carved into
	}
	return d.tiles[p.Y][p.X]
}

func (d *digger) set(p Point, tile byte) { d.tiles[p.Y][p.X] = tile }

func (d *digger) between(least, most int) int { return least + d.luck.IntN(most-least+1) }

func (d *digger) chance(percent int) bool { return d.luck.IntN(100) < percent }

func (d *digger) dig() {
	for range floorHeight {
		row := make([]byte, floorWidth)
		for x := range row {
			row[x] = Wall
		}
		d.tiles = append(d.tiles, row)
	}
	first := &dugRoom{tiles: box(d.between(6, 9), d.between(4, 5))}
	move(first.tiles, Point{d.between(4, floorWidth-14), d.between(3, floorHeight-9)})
	d.carve(first)
	for tries := 0; tries < digTries && len(d.rooms) < mostRooms; tries++ {
		d.attach()
	}
	d.trim()
}

func (d *digger) carve(r *dugRoom) {
	for _, p := range r.tiles {
		d.set(p, Ground)
	}
	d.rooms = append(d.rooms, r)
}

// attach tries to join one new room to a wall of one that's already there.
func (d *digger) attach() {
	from := pickOne(d.luck, d.rooms)
	way := Directions[d.luck.IntN(4)] // only the straight ones
	door := way.From(pickOne(d.luck, from.tiles))
	if !d.frames(door, way) {
		return
	}
	room := &dugRoom{door: door, from: from}
	room.tiles, room.corridor = d.shape(from.corridor)
	// Slide it so one of its near edges is just past the door.
	edges := slices.DeleteFunc(slices.Clone(room.tiles), func(p Point) bool { return slices.Contains(room.tiles, back(way, p)) })
	edge, past := pickOne(d.luck, edges), way.From(door)
	move(room.tiles, Point{past.X - edge.X, past.Y - edge.Y})
	for _, p := range room.tiles {
		if d.at(p) != Wall || nextTo(p, func(q Point) bool { return d.at(q) != Wall && d.at(q) != Unknown }) {
			return
		}
	}
	d.carve(room)
	d.set(door, Door)
	if d.chance(35) {
		d.set(door, Ground)
	}
	from.joined++
}

// frames says whether a door would have wall on both sides of it.
func (d *digger) frames(p Point, way Direction) bool {
	side := Direction("e")
	if way == "e" || way == "w" {
		side = "n"
	}
	return d.at(p) == Wall && d.at(side.From(p)) == Wall && d.at(back(side, p)) == Wall
}

func back(way Direction, p Point) Point {
	next := way.From(p)
	return Point{2*p.X - next.X, 2*p.Y - next.Y}
}

// shape is a new room, somewhere near 0,0.
func (d *digger) shape(afterCorridor bool) (tiles []Point, corridor bool) {
	switch n := d.luck.IntN(100); {
	case n < 30 && !afterCorridor:
		if d.chance(65) {
			return box(d.between(4, 12), 1), true
		}
		return box(1, d.between(3, 7)), true
	case n < 60:
		return box(d.between(4, 11), d.between(3, 6)), false
	case n < 80: // two that overlap
		wide, tall := box(d.between(7, 12), d.between(2, 3)), box(d.between(3, 5), d.between(5, 8))
		move(tall, Point{d.between(0, 4), -d.between(1, 3)})
		return union(wide, tall), false
	default:
		return d.cave(), false
	}
}

func box(width, height int) []Point {
	var tiles []Point
	for y := range height {
		for x := range width {
			tiles = append(tiles, Point{x, y})
		}
	}
	return tiles
}

// cave is a rough blob, made by smoothing out noise.
func (d *digger) cave() []Point {
	width, height := d.between(9, 15), d.between(6, 10)
	solid := map[Point]bool{}
	for _, p := range box(width, height) {
		solid[p] = d.chance(56)
	}
	for range 4 {
		next := map[Point]bool{}
		for _, p := range box(width, height) {
			n := 0
			for _, q := range around(p) {
				if solid[q] {
					n++
				}
			}
			next[p] = n >= 5 || n == 4 && solid[p]
		}
		solid = next
	}
	// Only the biggest piece, or a plain room if that's too small to be one.
	var best []Point
	for _, p := range box(width, height) {
		piece := []Point{p}
		for i := 0; solid[p] && i < len(piece); i++ {
			for _, way := range Directions[:4] {
				if q := way.From(piece[i]); solid[q] && !slices.Contains(piece, q) {
					piece = append(piece, q)
				}
			}
		}
		if len(piece) > len(best) {
			best = piece
		}
		for _, q := range piece {
			solid[q] = false
		}
	}
	if len(best) < 15 {
		return box(5, 4)
	}
	return best
}

func move(tiles []Point, by Point) {
	for i := range tiles {
		tiles[i].X += by.X
		tiles[i].Y += by.Y
	}
}

func union(a, b []Point) []Point {
	for _, p := range b {
		if !slices.Contains(a, p) {
			a = append(a, p)
		}
	}
	return a
}

// trim fills in corridors that go nowhere.
func (d *digger) trim() {
	for i := len(d.rooms) - 1; i > 0; i-- {
		r := d.rooms[i]
		if !r.corridor || r.joined > 0 {
			continue
		}
		for _, p := range append(r.tiles, r.door) {
			d.set(p, Wall)
		}
		r.from.joined--
		d.rooms = slices.Delete(d.rooms, i, i+1)
	}
}

// loop adds doors that save a long walk, so there's more than one way round.
func (d *digger) loop() {
	var walls []Point
	for _, p := range box(floorWidth, floorHeight) {
		if d.at(p) == Wall {
			walls = append(walls, p)
		}
	}
	d.luck.Shuffle(len(walls), func(i, j int) { walls[i], walls[j] = walls[j], walls[i] })
	made := 0
	for _, p := range walls {
		for _, way := range []Direction{"e", "s"} {
			a, b := back(way, p), way.From(p)
			if made == mostLoops || !d.frames(p, way) || d.at(a) != Ground || d.at(b) != Ground || d.sealed(a) || d.sealed(b) {
				continue
			}
			if far := d.steps(a); far(b) >= loopGain {
				d.set(p, Door)
				made++
			}
		}
	}
}

func (d *digger) sealed(p Point) bool {
	return slices.ContainsFunc(d.rooms, func(r *dugRoom) bool { return r.sealed && slices.Contains(r.tiles, p) })
}

// steps measures how far everywhere is from a tile, without going through
// anything that needs opening.
func (d *digger) steps(from Point) func(Point) int {
	m := make(Map, 0, floorHeight)
	for _, row := range d.tiles {
		m = append(m, string(row))
	}
	far := m.distances(from, func(p Point) bool { return walkable(m.At(p)) })
	return func(p Point) int { return far[m.index(p)] }
}

// furnish puts everything in its place, or says it doesn't fit.
func (d *digger) furnish(p FloorPlan, last bool) bool {
	var ends []*dugRoom // with only one way in
	rooms := 0
	for _, r := range d.rooms[1:] {
		if !r.corridor {
			rooms++
			if r.joined == 0 && len(r.tiles) >= 12 {
				ends = append(ends, r)
			}
		}
	}
	d.luck.Shuffle(len(ends), func(i, j int) { ends[i], ends[j] = ends[j], ends[i] })
	seal := func(contents []CardID, door byte) (*dugRoom, bool) {
		if len(contents) == 0 {
			return nil, true
		}
		if len(ends) == 0 {
			return nil, false
		}
		r := ends[0]
		ends = ends[1:]
		r.sealed = true
		d.set(r.door, door)
		return r, true
	}
	locked, ok := seal(p.Locked, IronDoor)
	hidden, ok2 := seal(p.Hidden, FakeWall)
	if rooms < leastRooms || !ok || !ok2 {
		return false
	}
	d.loop()

	start := d.rooms[0]
	up := d.spot(start)
	d.set(up, StairsUp)
	far := d.steps(up)
	open := slices.DeleteFunc(slices.Clone(d.rooms[1:]), func(r *dugRoom) bool { return r.corridor || r.sealed })
	slices.SortStableFunc(open, func(a, b *dugRoom) int { return far(b.tiles[0]) - far(a.tiles[0]) })
	if !last {
		d.set(d.spot(open[0]), StairsDown)
	}

	// Lights and shrines first, because lights need the most space.
	for _, r := range d.rooms {
		if r.corridor || !d.chance(45) {
			continue
		}
		if at := d.spot(r); !nextTo(at, func(q Point) bool { return d.at(q) != Ground }) {
			d.set(at, Brazier)
		}
	}
	if p.Shrine {
		d.set(d.spot(pickOne(d.luck, open)), Shrine)
	}
	if locked != nil {
		d.packAt(locked, p.Guards, true)
		for _, id := range p.Locked {
			d.lay(locked, id)
		}
		d.lay(pickOne(d.luck, open), ironKey)
	}
	for _, id := range p.Hidden {
		d.lay(hidden, id)
	}
	for _, id := range p.Always {
		d.lay(pickOne(d.luck, open), id)
	}
	for range p.Loot {
		d.lay(pickOne(d.luck, open), pickOne(d.luck, p.Items))
	}
	d.luck.Shuffle(len(open), func(i, j int) { open[i], open[j] = open[j], open[i] })
	for i := range min(p.Packs, len(open)) {
		d.packAt(open[i], pickOne(d.luck, p.Enemies), d.chance(50))
	}
	d.dress(Water, d.between(0, 2), 14)
	d.dress(Moss, d.between(2, 4), 12)
	d.dress(Rubble, d.between(6, 12), 2)
	if len(p.Gear) > 0 { // last, so it's no reason for a seed to draw anything else differently
		g, _ := FindGear(pickOne(d.luck, p.Gear))
		d.layThing(pickOne(d.luck, open), "gear", Thing{Gear: &g})
	}
	return !d.full
}

// spot is an empty place in a room, away from its doors if there's a choice.
func (d *digger) spot(r *dugRoom) Point {
	free := slices.DeleteFunc(slices.Clone(r.tiles), func(p Point) bool { return d.at(p) != Ground })
	clear := slices.DeleteFunc(slices.Clone(free), func(p Point) bool {
		return nextTo(p, func(q Point) bool { return d.at(q) != Ground && d.at(q) != Wall })
	})
	if len(clear) > 0 {
		return pickOne(d.luck, clear)
	}
	if len(free) == 0 {
		d.full = true // so it starts again
		return r.tiles[0]
	}
	return pickOne(d.luck, free)
}

// lay leaves an item in a room. Every one of the same kind shares a letter.
func (d *digger) lay(r *dugRoom, id CardID) {
	d.layThing(r, "item "+string(id), Thing{Items: []CardID{id}})
}

func (d *digger) layThing(r *dugRoom, what string, thing Thing) {
	letter, ok := d.letters[what]
	if !ok {
		letter = 'a' + byte(len(d.letters))
		d.letters[what] = letter
		d.legend[string(letter)] = thing
	}
	d.set(d.spot(r), letter)
}

// packAt puts some enemies in a room, standing close together.
func (d *digger) packAt(r *dugRoom, ids []EnemyID, asleep bool) {
	if len(ids) == 0 {
		return
	}
	lead := d.spot(r)
	near := slices.DeleteFunc(slices.Clone(r.tiles), func(p Point) bool { return d.at(p) != Ground })
	slices.SortStableFunc(near, func(a, b Point) int { return a.steps(lead) - b.steps(lead) })
	letter := 'A' + byte(d.packs)
	d.packs++
	for _, p := range near[:min(len(ids), len(near))] {
		d.set(p, letter)
	}
	d.legend[string(letter)] = Thing{Enemies: formation(ids[:min(len(ids), len(near))]), Asleep: asleep}
}

// dress scatters patches of something that only changes how a floor looks.
func (d *digger) dress(tile byte, patches, size int) {
	for range patches {
		p := pickOne(d.luck, pickOne(d.luck, d.rooms).tiles)
		for range size {
			if d.at(p) == Ground {
				d.set(p, tile)
			}
			if q := Directions[d.luck.IntN(4)].From(p); d.at(q) == Ground || d.at(q) == tile {
				p = q
			}
		}
	}
}

// formation lines a pack up for a fight. Anyone who has to be at the front to
// attack starts there, and everyone else starts at the back.
func formation(ids []EnemyID) []Enemy {
	var enemies []Enemy
	for _, id := range ids {
		at, rows := Square{}, []int{2, 1, 0}
		if slices.ContainsFunc(NewEnemy(id, at).kind().plan, func(m Move) bool { return m.Front }) {
			rows = []int{0, 1, 2}
		}
	place:
		for _, row := range rows {
			for col := range GridSize {
				at = Square{col, row}
				if !slices.ContainsFunc(enemies, func(e Enemy) bool { return e.At == at }) {
					break place
				}
			}
		}
		enemies = append(enemies, NewEnemy(id, at))
	}
	return enemies
}

func nextTo(p Point, matches func(Point) bool) bool {
	near := around(p)
	return slices.ContainsFunc(near[:], matches)
}

func pickOne[T any](luck *rand.Rand, from []T) T { return from[luck.IntN(len(from))] }
