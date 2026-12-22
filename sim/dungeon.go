package sim

import (
	"cmp"
	"errors"
	"fmt"
	"slices"
)

// BashNoise is the price of getting through a locked door without what it needs.
const BashNoise = 5

var (
	ErrNotExploring = errors.New("you aren't exploring")
	ErrChooseRoom   = errors.New("nothing's next until you choose where to go")
	ErrNoWay        = errors.New("there's no way there from here")
	ErrLocked       = errors.New("that door is locked")
	ErrNotLocked    = errors.New("you can already get through there")
	ErrNotHere      = errors.New("that isn't in this room")
	ErrNoExit       = errors.New("this isn't the way out")
)

type RoomID string

// DungeonKind is a dungeon before anyone goes in.
type DungeonKind struct {
	ID    string
	Name  string
	Start RoomID
	Rooms []RoomKind
	Doors []Door
}

type RoomKind struct {
	ID      RoomID
	Name    string
	Text    string // what you see inside
	Hint    string // what you can tell from the next room
	At      Square // where it is on the map
	Exit    bool   // you can leave the dungeon from here
	Items   []CardID
	Enemies []Enemy // with 0 health for the usual amount
}

// Door joins two rooms, and works both ways. It asks what's true about you, and
// never what you're carrying.
type Door struct {
	From   RoomID   `json:"from"`
	To     RoomID   `json:"to"`
	Needs  EffectID `json:"needs,omitempty"`
	Hidden bool     `json:"hidden,omitempty"` // it looks like a wall until you have what it needs
	Open   bool     `json:"open,omitempty"`   // for good, so losing what it needed can't trap you
}

func (d Door) other(id RoomID) (RoomID, bool) {
	switch id {
	case d.From:
		return d.To, true
	case d.To:
		return d.From, true
	}
	return "", false
}

// Dungeon is the one you're in, as you've left it.
type Dungeon struct {
	Here  RoomID `json:"here"`
	Rooms []Room `json:"rooms"`
	Doors []Door `json:"doors"`
}

type Room struct {
	ID    RoomID `json:"id"`
	Name  string `json:"name"`
	Text  string `json:"text,omitempty"`
	Hint  string `json:"hint,omitempty"`
	At    Square `json:"at"`
	Exit  bool   `json:"exit,omitempty"`
	Known bool   `json:"known,omitempty"` // you've noticed a way there, so it's on your map
	Seen  bool   `json:"seen,omitempty"`  // you've been inside
	Fight int    `json:"fight,omitempty"` // which of the run's fights is waiting here, from 1, or 0
	Items []Card `json:"items,omitempty"`
}

// Way is somewhere you can see to go from here.
type Way struct {
	Room   Room
	Hidden bool // most people would only see a wall
	Locked bool
}

// Check looks at how the rooms fit together.
func (k DungeonKind) Check() error {
	rooms, taken := map[RoomID]RoomKind{}, map[Square]RoomID{}
	exit := false
	for _, r := range k.Rooms {
		if _, twice := rooms[r.ID]; twice {
			return fmt.Errorf("there are two rooms called %q", r.ID)
		}
		if other, full := taken[r.At]; full {
			return fmt.Errorf("%q and %q are both at %s", other, r.ID, r.At)
		}
		rooms[r.ID], taken[r.At] = r, r.ID
		exit = exit || r.Exit
	}
	if _, ok := rooms[k.Start]; !ok {
		return fmt.Errorf("there's no room called %q to start in", k.Start)
	}
	if !exit {
		return errors.New("there's no way out, so one room needs exit")
	}
	for i, d := range k.Doors {
		for _, id := range []RoomID{d.From, d.To} {
			if _, ok := rooms[id]; !ok {
				return fmt.Errorf("door %d: there's no room called %q", i+1, id)
			}
		}
		from, to := rooms[d.From].At, rooms[d.To].At
		if distance(from.Col, to.Col)+distance(from.Row, to.Row) != 1 {
			return fmt.Errorf("door %d: %q and %q aren't next to each other", i+1, d.From, d.To)
		}
		if d.Hidden && d.Needs == "" {
			return fmt.Errorf("door %d: it's hidden, so it needs something to find it with", i+1)
		}
		if slices.ContainsFunc(k.Doors[:i], func(o Door) bool { other, joins := o.other(d.From); return joins && other == d.To }) {
			return fmt.Errorf("door %d: there's already a door between %q and %q", i+1, d.From, d.To)
		}
	}
	return nil
}

// enterDungeon makes the rooms real, and puts you in the first one.
func (r *Run) enterDungeon(k DungeonKind) {
	r.Dungeon = &Dungeon{Here: k.Start, Doors: slices.Clone(k.Doors)}
	for _, kind := range k.Rooms {
		room := Room{ID: kind.ID, Name: kind.Name, Text: kind.Text, Hint: kind.Hint, At: kind.At, Exit: kind.Exit, Items: r.newCards(kind.Items)}
		if len(kind.Enemies) > 0 {
			enemies := slices.Clone(kind.Enemies)
			for i, e := range enemies {
				enemies[i].Health = cmp.Or(e.Health, e.kind().health)
			}
			r.fights = append(r.fights, enemies)
			room.Fight = len(r.fights)
		}
		r.Dungeon.Rooms = append(r.Dungeon.Rooms, room)
	}
	r.arrive()
	r.notice()
}

// notice puts every room you can see a way to on your map, for good.
func (r *Run) notice() {
	if r.Dungeon == nil || !r.Between() {
		return
	}
	for _, w := range r.Ways() {
		r.Dungeon.room(w.Room.ID).Known = true
	}
}

func (d *Dungeon) clone() *Dungeon {
	if d == nil {
		return nil
	}
	c := &Dungeon{Here: d.Here, Rooms: slices.Clone(d.Rooms), Doors: slices.Clone(d.Doors)}
	for i := range c.Rooms {
		c.Rooms[i].Items = slices.Clone(c.Rooms[i].Items)
	}
	return c
}

func (d *Dungeon) room(id RoomID) *Room {
	i := slices.IndexFunc(d.Rooms, func(r Room) bool { return r.ID == id })
	if i < 0 {
		return nil
	}
	return &d.Rooms[i]
}

// Room is the one you're in.
func (d *Dungeon) Room() Room { return *d.room(d.Here) }

// HasRoom says whether a room exists, even if you haven't found it.
func (d *Dungeon) HasRoom(id RoomID) bool { return d.room(id) != nil }

// Ways lists everywhere you can see to go. A hidden door you can't see through
// is left out, so nothing gives it away.
func (r *Run) Ways() []Way {
	if r.Dungeon == nil {
		return nil
	}
	var ways []Way
	for _, d := range r.Dungeon.Doors {
		to, joins := d.other(r.Dungeon.Here)
		if !joins {
			continue
		}
		shut := !d.Open && d.Needs != "" && !r.Has(d.Needs)
		if shut && d.Hidden {
			continue
		}
		ways = append(ways, Way{*r.Dungeon.room(to), d.Hidden, shut})
	}
	return ways
}

// checkExploring says why something you do in a dungeon isn't allowed.
func (r *Run) checkExploring(c Command) error {
	if r.Dungeon == nil {
		return ErrNotExploring
	}
	way, visible := find(r.Ways(), func(w Way) bool { return w.Room.ID == c.Room })
	switch c.Kind {
	case GoTo, BashDoor:
		switch {
		case !visible:
			return ErrNoWay
		case c.Kind == GoTo && way.Locked:
			return ErrLocked
		case c.Kind == BashDoor && !way.Locked:
			return ErrNotLocked
		}
	case PickUp:
		if indexOf(r.Dungeon.Room().Items, c.Item) < 0 {
			return ErrNotHere
		}
	case PutDown:
		if r.pileWith(c.Item) == nil {
			return ErrNoItem
		}
	case Leave:
		if !r.Dungeon.Room().Exit {
			return ErrNoExit
		}
	}
	return nil
}

// exploring lists everything you might try in this room, allowed or not.
func (r *Run) exploring() []Command {
	if r.Dungeon == nil {
		return nil
	}
	var all []Command
	for _, w := range r.Ways() {
		all = append(all, Command{Kind: GoTo, Room: w.Room.ID}, Command{Kind: BashDoor, Room: w.Room.ID})
	}
	for _, card := range r.Dungeon.Room().Items {
		all = append(all, Command{Kind: PickUp, Item: card.ID})
	}
	for _, card := range slices.Concat(r.Baggage, r.Pack, r.Belt) {
		all = append(all, Command{Kind: PutDown, Item: card.ID})
	}
	return append(all, Command{Kind: Leave})
}

// explore does what checkExploring allowed.
func (r *Run) explore(c Command) {
	here := r.Dungeon.room(r.Dungeon.Here)
	switch c.Kind {
	case GoTo:
		r.open(c.Room)
		r.Dungeon.Here = c.Room
		r.arrive()
	case BashDoor:
		r.open(c.Room)
		r.emit(Event{Kind: DoorBashed})
		r.makeNoise(BashNoise)
		r.checkHunt()
	case PickUp:
		card := takeOut(&here.Items, indexOf(here.Items, c.Item))
		r.emit(cardEvent(ItemPickedUp, card))
		r.changeLoad(func() {
			if card.Kind().Play == nil { // no use in a fight
				r.Baggage = append(r.Baggage, card)
			} else {
				r.Pack = append(r.Pack, card)
			}
		})
	case PutDown:
		pile := r.pileWith(c.Item)
		r.changeLoad(func() {
			card := takeOut(pile, indexOf(*pile, c.Item))
			here.Items = append(here.Items, card)
			r.emit(cardEvent(ItemPutDown, card))
		})
	case Leave:
		r.finish(Won)
	}
}

// open leaves the door between here and another room open for good.
func (r *Run) open(to RoomID) {
	for i, d := range r.Dungeon.Doors {
		if other, joins := d.other(r.Dungeon.Here); joins && other == to {
			r.Dungeon.Doors[i].Open = true
		}
	}
}

// arrive looks around, and starts the fight if anyone's waiting.
func (r *Run) arrive() {
	r.Rested = false // so you're noticed again if you stop here too
	room := r.Dungeon.room(r.Dungeon.Here)
	room.Known, room.Seen = true, true
	r.emit(Event{Kind: RoomEntered, Name: room.Name})
	if room.Fight > 0 {
		r.beginFight(room.Fight)
	}
}

func (r *Run) pileWith(id CardID) *[]Card {
	for _, pile := range []*[]Card{&r.Baggage, &r.Pack, &r.Belt} {
		if indexOf(*pile, id) >= 0 {
			return pile
		}
	}
	return nil
}

// changeLoad changes what you carry, and says which auras came or went with it.
func (r *Run) changeLoad(change func()) {
	before := r.outsideAuras()
	change()
	after := r.outsideAuras()
	missing := func(from, in []AuraOn, kind EventKind) {
		for _, a := range from {
			if !slices.ContainsFunc(in, func(b AuraOn) bool { return b.ID == a.ID }) {
				r.emit(Event{Kind: kind, Text: a.Name})
			}
		}
	}
	missing(before, after, AuraEnded)
	missing(after, before, AuraGained)
}

// FightsLeft says whether anyone's still waiting for you.
func (r *Run) FightsLeft() bool {
	if r.Dungeon != nil {
		return slices.ContainsFunc(r.Dungeon.Rooms, func(room Room) bool { return room.Fight > 0 })
	}
	return r.Number < r.Fights()
}
