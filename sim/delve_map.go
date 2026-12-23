package sim

import (
	"cmp"
	"maps"
	"slices"
)

// Each level of a dungeon is a map of stops, with paths between them. A path is as
// long as the rows you walk to get to the end of it. You choose which to take, and
// the stairs are the last stop.

const (
	columns     = 3 // of stops, between the way in and the stairs
	pastMiddle  = 2 // columns before there's more fixed in every row
	leavingCamp = 2 // the least rounds from a camp, so it's worth pressing on
	pressingOn  = 1 // how many rounds that saves

	wayIn = 0 // the first stop
)

// howFar is how many rounds a path can take. The ones listed more are more likely.
var howFar = []int{1, 1, 1, 2, 2, 3}

type StopID string

// StopKind is somewhere on the map. docs/content.md explains each field.
type StopKind struct {
	ID   StopID
	Name string

	Rest  bool // you can rest here, or press on
	Down  bool // it's the way to the next level
	Guard DelveCardID

	Threat, Gold, Items Levels // if it adds threat, you have to choose to open it

	// These are for the rows on the way.
	Quiet        bool // one less fixed card
	Banes, Boons int  // more of them, in percent
}

// Stop is one place on a level's map. The way in has no ID.
type Stop struct {
	ID     StopID `json:"id,omitempty"`
	Column int    `json:"column"`
	Paths  []Path `json:"paths,omitempty"`
}

type Path struct {
	To     int `json:"to"`
	Rounds int `json:"rounds"`
}

// Travel is where you are on the map. Stops are counted from the way in, which is 0.
type Travel struct {
	Stops []Stop `json:"stops"`
	From  int    `json:"from"`           // the last one you reached
	To    int    `json:"to,omitempty"`   // the one you're on your way to, if you are
	Left  int    `json:"left,omitempty"` // rounds until you get there, with this one
	Used  bool   `json:"used,omitempty"` // you've rested there, or opened it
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
func (k StopKind) opens() bool { return k.Threat != Levels{} }

// Here is the last stop you reached, and Heading is the one you're on your way to.
func (t Travel) Here() StopKind { return t.Stops[t.From].Kind() }

func (t Travel) Heading() StopKind { return t.Stops[t.To].Kind() }

// Rounds is how long a path from here takes. If you're at a camp and haven't
// rested, you can press on.
func (t Travel) Rounds(p Path) int {
	if t.Here().Rest && !t.Used {
		return max(1, p.Rounds-pressingOn)
	}
	return p.Rounds
}

// path is the one from here to another stop.
func (t Travel) path(to int) (Path, bool) {
	paths := t.Stops[t.From].Paths
	i := slices.IndexFunc(paths, func(p Path) bool { return p.To == to })
	if i < 0 {
		return Path{}, false
	}
	return paths[i], true
}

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
				d.Stops[from].Paths = append(d.Stops[from].Paths, Path{To: to, Rounds: v.measure(d.Stops[from])})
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

func (v *delver) measure(from Stop) int {
	n := pickOne(v.luck(), howFar)
	if from.Kind().Rest {
		return max(leavingCamp, n)
	}
	return n
}

// line is a map with only one way to go, for setting one up. It always ends at the
// stairs, and you're already on the first path.
func (d *Delve) line(along []Along) {
	d.Travel = Travel{Stops: []Stop{{}}, To: 1}
	if len(along) == 0 || !along[len(along)-1].Stop.Kind().Down {
		_, stairs := stopIDs()
		along = append(slices.Clone(along), Along{stairs, 1})
	}
	for _, a := range along {
		n := len(d.Stops)
		d.Stops[n-1].Paths = []Path{{To: n, Rounds: a.Rounds}}
		d.Stops = append(d.Stops, Stop{ID: a.Stop, Column: n})
	}
	d.Left = d.Stops[wayIn].Paths[0].Rounds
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
	if _, ok := d.path(c.Num); !ok {
		return ErrNoPath
	}
	return nil
}

// takePath sets off for another stop. The row is how you get there.
func (v *delver) takePath(to int) {
	d := v.Delve
	p, _ := d.path(to)
	if n := d.Rounds(p); n < p.Rounds {
		v.emit(Event{Kind: PressedOn, Amount: p.Rounds - n})
	}
	d.Left, d.To = d.Rounds(p), to
	v.emit(Event{Kind: PathTaken, Name: d.Heading().Name, Amount: d.Left})
	v.beginRound()
}

// arrive is for when you've walked every row on the way.
func (v *delver) arrive() {
	d := v.Delve
	d.From, d.To, d.Left, d.Used = d.To, 0, 0, false
	k := d.Here()
	v.emit(Event{Kind: StopReached, Name: k.Name})
	if k.Down {
		v.leaveLevel()
		return
	}
	d.Phase = Routing
	if !k.opens() {
		v.takeAll(k)
	}
}

// openUp takes what's here, and lets the Keeper hear it.
func (v *delver) openUp() {
	d := v.Delve
	d.Used = true
	k := d.Here()
	v.emit(Event{Kind: StopOpened, Name: k.Name})
	v.takeAll(k)
	v.addThreat(k.Threat.At(d.Level))
	v.settle()
}

func (v *delver) takeAll(k StopKind) {
	v.findGold(k.Gold.At(v.Delve.Level))
	v.findItems(k.Items.At(v.Delve.Level))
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

// fixedCards is how many are in every row on this path.
func (d *Delve) fixedCards() int {
	n := d.Plan().Levels[d.Level-1].Fixed
	if d.Stops[d.To].Column > pastMiddle {
		n++
	}
	if d.Heading().Quiet {
		n--
	}
	return max(0, n)
}

// guarded is whether the last place in this row is where you meet whoever guards
// the stop you're about to reach.
func (d *Delve) guarded() bool { return d.Left == 1 && d.Heading().Guard != "" }

// guardLevel is how strong a guard is. They're a level above anything else that's
// fixed in the row, and rise as you go down.
func guardLevel(level int) int { return min(TopLevel, level+1) }
