package sim

import (
	"cmp"
	"slices"
)

// Each level of a dungeon is a map of stops, with paths between them. You walk one board
// to get to the end of a path. You choose which to take, and the stairs are the last stop.

const wayIn = 0 // the first stop

type StopID string

// StopKind describes a place on the map. readStop validates its Lua fields.
type StopKind struct {
	ID   StopID
	Name string

	Says  string // what it's for, if that isn't clear from what happens there
	Down  bool   // it's the way to the next level
	Quiet bool   // there's no stair on the way, so you're there at once
	Guard DelveCardID

	Offers []Offer
	Picks  int      // how many offers you can take, or 0 for as many as you like
	OneOf  []StopID // what it could turn out to be when you get there

	own      ownSigns // what it's for, if what happens there doesn't say
	onArrive []rowDeed
	onOpen   []rowDeed // only if you choose to open it
}

// Stop is one place on a level's map. The way in has no ID.
type Stop struct {
	ID     StopID `json:"id,omitempty"`
	Column int    `json:"column"`
	Lane   int    `json:"lane,omitempty"`  // how far across the map it is
	Paths  []int  `json:"paths,omitempty"` // the stops you can go to from here

	Guard DelveCardID `json:"guard,omitempty"` // who's waiting there, if that's different every time
}

// Travel is where you are on the map. Stops are counted from the way in, which is 0.
type Travel struct {
	Stops []Stop `json:"stops"`
	From  int    `json:"from"`           // the last one you reached
	To    int    `json:"to,omitempty"`   // the one you're on your way to, if you are
	Used  bool   `json:"used,omitempty"` // you've opened it

	Visit *Visit `json:"visit,omitempty"` // what it has for you
}

func (id StopID) kind(cat *Catalog) StopKind { return lookup(cat.stops, id, "delve stop") }

func (id StopID) Known(cat *Catalog) bool { _, ok := cat.stops[id]; return ok }

// Stops is everything there could be on a map.
func (cat *Catalog) Stops() []StopKind {
	return project(every(cat.stops), func(id StopID) StopKind { return id.Kind(cat) })
}

func (s Stop) kind(cat *Catalog) StopKind {
	if s.ID == "" {
		return StopKind{Name: "Way in"}
	}
	k := s.ID.kind(cat)
	k.Guard = cmp.Or(s.Guard, k.Guard)
	return k
}

// opens is whether you have to choose to take what's there.
func (k StopKind) opens() bool { return k.onOpen != nil }

// Here is the last stop you reached, and Heading is the one you're on your way to.
func (d *Delve) Here() StopKind { return d.Stops[d.From].Kind(d.Catalog) }

func (d *Delve) Heading() StopKind { return d.Stops[d.To].Kind(d.Catalog) }

// line is a map with only one way to go, for setting one up. It always ends at the
// stairs, and you're already on the first path.
func (d *Delve) line(along []Stop) {
	d.Travel = Travel{Stops: []Stop{{}}, To: 1}
	if len(along) == 0 || !along[len(along)-1].kind(d.Catalog).Down {
		along = append(slices.Clone(along), Stop{ID: d.plan().Levels[0].Map.Down})
	}
	for _, s := range along {
		n := len(d.Stops)
		d.Stops[n-1].Paths = []int{n}
		d.Stops = append(d.Stops, Stop{ID: s.ID, Guard: s.Guard, Column: n})
	}
}

type route struct {
	Kind CommandKind
	Num  int
}

func (c Command) route() (route, error) {
	r := route{Kind: c.Kind}
	if c.Kind == TakePath {
		r.Num = take(&c.Num)
	}
	return r, c.noArguments()
}

// checkTravel says why you can't take a path, or open what's here.
func (r *Run) checkTravel(c route) error {
	d := r.Delve
	if d.Phase != Routing {
		return ErrNotNow
	}
	if c.Kind == OpenUp {
		return errorIf(!d.Here().opens() || d.Used, ErrNothingToOpen)
	}
	return errorIf(!slices.Contains(d.Stops[d.From].Paths, c.Num), ErrNoPath)
}

// takePath sets off for another stop. The board is how you get there, unless it's somewhere quiet.
func (v *delver) takePath(to int) {
	d := v.Delve
	d.To, d.Visit = to, nil
	v.emit(Event{Kind: PathTaken, Name: d.Heading().Name})
	if d.Heading().Quiet {
		v.arrive()
		return
	}
	v.dealStair()
}

// arrive is for when you've got there.
func (v *delver) arrive() {
	d := v.Delve
	d.From, d.To, d.Used = d.To, 0, false
	k := d.Here()
	v.emit(Event{Kind: StopReached, Name: k.Name})
	if k.Down {
		v.leaveLevel()
		return
	}
	d.Phase = Routing
	v.happen(k.onArrive, d.Level, passing{from: k.Name})
	if len(k.OneOf) > 0 {
		k = pickOne(v.luck(), k.OneOf).kind(v.Catalog)
		v.emit(Event{Kind: StopReached, Name: k.Name})
		v.happen(k.onArrive, d.Level, passing{from: k.Name})
	}
	v.openVisit(k)
	if !v.offerLoot() {
		v.settle()
	}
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
		v.stairKeeper()
		return
	}
	v.emit(Event{Kind: LevelDone, Amount: d.Level})
	v.descend()
}

func (d *Delve) LastLevel() bool { return d.Level == len(d.plan().Levels) }

// guarded is whether someone guards the stop you're on your way to. They're in the last
// place on the board.
func (d *Delve) guarded() bool { return d.Heading().Guard != "" }

// guardLevel is how strong a guard is. They're always a level above the dungeon's other
// monsters, and rise as you go down.
func guardLevel(level int) int { return min(TopLevel, level+1) }
