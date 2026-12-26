package sim

import (
	"cmp"
	"maps"
	"slices"
)

// Each level of a dungeon is a map of stops, with paths between them. You walk one board
// to get to the end of a path. You choose which to take, and the stairs are the last stop.

const (
	columns = 3 // of stops, between the way in and the stairs
	wayIn   = 0 // the first stop
)

type StopID string

// StopKind describes a place on the map. readStop validates its Lua fields.
type StopKind struct {
	ID   StopID
	Name string

	Rest  bool // it's a camp, so you can rest here, or prepare your equipment
	Down  bool // it's the way to the next level
	Guard DelveCardID
	Room  // on the way there

	onArrive []rowDeed
	onOpen   []rowDeed // only if you choose to open it
}

// Stop is one place on a level's map. The way in has no ID.
type Stop struct {
	ID     StopID `json:"id,omitempty"`
	Column int    `json:"column"`
	Paths  []int  `json:"paths,omitempty"` // the stops you can go to from here
}

// Travel is where you are on the map. Stops are counted from the way in, which is 0.
type Travel struct {
	Stops []Stop `json:"stops"`
	From  int    `json:"from"`           // the last one you reached
	To    int    `json:"to,omitempty"`   // the one you're on your way to, if you are
	Used  bool   `json:"used,omitempty"` // you've rested there, or opened it

	Prepared bool `json:"prepared,omitempty"` // you've prepared your equipment there, so you can't rest
}

func (id StopID) Kind() StopKind { return lookup(loaded.stops, id, "delve stop") }

func (id StopID) Known() bool { _, ok := loaded.stops[id]; return ok }

// Stops is everything there could be on a map.
func Stops() []StopKind {
	return slices.SortedFunc(maps.Values(loaded.stops), func(a, b StopKind) int { return cmp.Compare(a.ID, b.ID) })
}

func (s Stop) Kind() StopKind {
	if s.ID == "" {
		return StopKind{Name: "Way in"}
	}
	return s.ID.Kind()
}

// opens is whether you have to choose to take what's there.
func (k StopKind) opens() bool { return k.onOpen != nil }

// camped is whether you've stopped at a camp, and haven't set off again.
func (d *Delve) camped() bool { return d.Phase == Routing && d.Here().Rest }

// Here is the last stop you reached, and Heading is the one you're on your way to.
func (t Travel) Here() StopKind { return t.Stops[t.From].Kind() }

func (t Travel) Heading() StopKind { return t.Stops[t.To].Kind() }

// drawMap makes a new one for this level. There's one of everything in the last
// column, so there's always a camp somewhere.
func (v *delver) drawMap() {
	between, stairs := stopIDs()
	d := v.Delve
	d.Travel = Travel{Stops: []Stop{{}}}
	last := []int{wayIn}
	for column := 1; column <= columns; column++ {
		shuffled(v.luck(), between)
		n := len(between)
		if column < columns {
			n = min(n, 2+v.luck().IntN(2))
		}
		last = v.addColumn(last, between[:n])
	}
	v.addColumn(last, []StopID{stairs})
}

// stopIDs is every stop there could be on the way, and the one that goes down.
func stopIDs() (between []StopID, stairs StopID) {
	for _, k := range Stops() {
		if k.Down {
			stairs = k.ID
			continue
		}
		between = append(between, k.ID)
	}
	return between, stairs
}

// addColumn adds some stops, and paths to them from the ones before.
func (v *delver) addColumn(before []int, ids []StopID) []int {
	d := v.Delve
	column := d.Stops[before[0]].Column + 1
	var added []int
	for _, id := range ids {
		added = append(added, len(d.Stops))
		d.Stops = append(d.Stops, Stop{ID: id, Column: column})
	}
	for i, from := range before {
		for j, to := range added {
			if near(i, len(before), j, len(added)) {
				d.Stops[from].Paths = append(d.Stops[from].Paths, to)
			}
		}
	}
	return added
}

// near is whether there's a path from one stop to another in the next column, by how
// far down they are. A stop on its own is joined to everything.
func near(i, ofHere, j, ofNext int) bool {
	return ofHere == 1 || ofNext == 1 || max(i-j, j-i) <= 1
}

// line is a map with only one way to go, for setting one up. It always ends at the
// stairs, and you're already on the first path.
func (d *Delve) line(along []StopID) {
	d.Travel = Travel{Stops: []Stop{{}}, To: 1}
	if len(along) == 0 || !along[len(along)-1].Kind().Down {
		_, stairs := stopIDs()
		along = append(slices.Clone(along), stairs)
	}
	for _, id := range along {
		n := len(d.Stops)
		d.Stops[n-1].Paths = []int{n}
		d.Stops = append(d.Stops, Stop{ID: id, Column: n})
	}
}

// canTravel says why you can't take a path, or open what's here.
func (d *Delve) canTravel(c Command) error {
	if d.Phase != Routing {
		return ErrNotNow
	}
	if c.Kind == OpenUp {
		if !d.Here().opens() || d.Used {
			return ErrNothingToOpen
		}
		return nil
	}
	if !slices.Contains(d.Stops[d.From].Paths, c.Num) {
		return ErrNoPath
	}
	return nil
}

// takePath sets off for another stop. The board is how you get there.
func (v *delver) takePath(to int) {
	d := v.Delve
	d.To = to
	v.emit(Event{Kind: PathTaken, Name: d.Heading().Name})
	v.beginRound()
}

// arrive is for when you've walked the board on the way.
func (v *delver) arrive() {
	d := v.Delve
	d.From, d.To, d.Used, d.Prepared = d.To, 0, false, false
	k := d.Here()
	v.emit(Event{Kind: StopReached, Name: k.Name})
	if k.Down {
		v.leaveLevel()
		return
	}
	d.Phase = Routing
	v.happen(k.onArrive, d.Level, passing{from: k.Name})
	v.offerLoot()
}

// openUp takes what's here, and lets the Keeper hear it.
func (v *delver) openUp() {
	d := v.Delve
	d.Used = true
	k := d.Here()
	v.emit(Event{Kind: StopOpened, Name: k.Name})
	v.happen(k.onOpen, d.Level, passing{from: k.Name})
	if !v.offerLoot() {
		v.settle()
	}
}

// leaveLevel goes down to the next, or meets the Keeper after the last one.
func (v *delver) leaveLevel() {
	d := v.Delve
	if d.LastLevel() {
		v.meetKeeper()
		return
	}
	v.emit(Event{Kind: LevelDone, Amount: d.Level})
	v.descend()
}

func (d *Delve) LastLevel() bool { return d.Level == len(d.Plan().Levels) }

// guarded is whether someone guards the stop you're on your way to. They're in the last
// place on the board.
func (d *Delve) guarded() bool { return d.Heading().Guard != "" }

// guardLevel is how strong a guard is. They're always a level above the dungeon's other
// monsters, and rise as you go down.
func guardLevel(level int) int { return min(TopLevel, level+1) }
