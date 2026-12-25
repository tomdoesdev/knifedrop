package sim

import (
	"fmt"
	"math/rand/v2"
	"slices"

	lua "github.com/yuin/gopher-lua"
)

// Every board is a room, and what you came for is on its last floor. Each floor asks for
// something about how you set it out. Where you're going says what comes of that: it either
// helps you, or stops helping whoever's on the last floor.

const (
	fairAsks    = 2   // how many you can always meet at once
	setsTried   = 30  // before nothing's asked at all
	boardsTried = 150 // for each set, to see whether it's fair
)

type AskID string

// AskKind is something a floor can ask for. docs/content.md explains each field.
type AskKind struct {
	ID   AskID
	Name string   // what it asks, as something to do
	met  callback // told about the floor
}

// Ask is what one floor of this board is asking for.
type Ask struct {
	ID  AskID `json:"id"`
	Met bool  `json:"met,omitempty"` // from when you set off, because the board changes as you walk it
}

// Room is what comes of meeting what's asked, with something for each floor. It only ever
// has one of these.
type Room struct {
	onMet   []rowDeed // what you get, once you've walked the board
	onUnmet []rowDeed // what everyone on the last floor starts with
}

func (r Room) asks() bool { return r.onMet != nil || r.onUnmet != nil }

func (id AskID) Kind() AskKind {
	k, ok := find(loaded.asks, func(k AskKind) bool { return k.ID == id })
	if !ok {
		panic(fmt.Sprintf("no such delve ask: %s", id))
	}
	return k
}

func (id AskID) Known() bool {
	return slices.ContainsFunc(loaded.asks, func(k AskKind) bool { return k.ID == id })
}

// Asks is everything a floor could ask for.
func Asks() []AskKind { return loaded.asks }

// floorCards is one floor of the board, as a script gets to see it.
type floorCards []*DelveCard

func (k AskKind) metBy(row []*DelveCard, floor int) bool {
	places := board.onFloor(floor)
	return lua.LVAsBool(k.met(floorCards(row[places[0] : places[len(places)-1]+1])))
}

// room is where you are now. The Keeper brings his own.
func (d *Delve) room() Room {
	if d.Door {
		return d.Plan().Keeper.Kind().room
	}
	return d.Heading().Room
}

// meets is whether a floor has what it's asking for. Once you've set off, that's settled.
func (d *Delve) meets(floor int) bool {
	a := d.Asks[floor]
	if d.Phase == Placing {
		return a.ID.Kind().metBy(d.Row, floor)
	}
	return a.Met
}

// asWalked is a copy to walk, without setting off for real.
func (d *Delve) asWalked() *Delve {
	c := d.clone()
	if d.Phase == Placing {
		c.settleAsks()
		c.Owed = c.Holding()
	}
	c.Phase = Walking
	return c
}

// settleAsks is for setting off.
func (d *Delve) settleAsks() {
	for floor, a := range d.Asks {
		d.Asks[floor].Met = a.ID.Kind().metBy(d.Row, floor)
	}
}

// tellAsks says how you did.
func (v *delver) tellAsks() {
	for floor, a := range v.Delve.Asks {
		kind := AskMissed
		if a.Met {
			kind = AskMet
		}
		v.emit(Event{Kind: kind, Name: a.ID.Kind().Name, Amount: floor + 1})
	}
}

// ask picks something for each floor to ask for. You already have your hand, so it can make
// sure that you could meet any of them, and at least two at once. If it can't find anything
// fair, nobody asks for anything.
func (v *delver) ask() {
	d := v.Delve
	d.Asks = nil
	if !d.room().asks() || len(loaded.asks) < board.Floors {
		return
	}
	luck := v.luck()
	for range setsTried {
		if asks := anyAsks(luck); d.fair(luck, asks) {
			d.Asks = asks
			return
		}
	}
}

// anyAsks is a different one for each floor.
func anyAsks(luck *rand.Rand) []Ask {
	var asks []Ask
	for _, i := range luck.Perm(len(loaded.asks))[:board.Floors] {
		asks = append(asks, Ask{ID: loaded.asks[i].ID})
	}
	return asks
}

// fair looks for boards you could set out that meet them. It never says yes without having
// found some.
func (d *Delve) fair(luck *rand.Rand, asks []Ask) bool {
	var ever []int
	most := 0
	for range boardsTried {
		met := floorsMet(d.anyBoard(luck), asks)
		ever, most = union(ever, met), max(most, len(met))
		if len(ever) == len(asks) && most >= fairAsks {
			return true
		}
	}
	return false
}

func floorsMet(row []*DelveCard, asks []Ask) []int {
	var met []int
	for floor, a := range asks {
		if a.ID.Kind().metBy(row, floor) {
			met = append(met, floor)
		}
	}
	return met
}

// anyBoard is one way you could set out everything you have now, holding some of it back.
// The dungeon's own cards go first, so there's always room for them.
func (d *Delve) anyBoard(luck *rand.Rand) []*DelveCard {
	row, loose := d.pickedUp()
	for _, c := range append(loose, d.Hand...) {
		free := c.freeIn(row)
		if len(free) == 0 || !c.Forced && luck.IntN(4) == 0 {
			continue
		}
		row[pickOne(luck, free)] = c
	}
	return row
}

// pickedUp is a copy of the board with only what's fixed there, and everything that isn't.
func (d *Delve) pickedUp() (row, loose []*DelveCard) {
	row = make([]*DelveCard, len(d.Row))
	for i, c := range d.Row {
		switch {
		case c == nil:
		case c.Fixed:
			row[i] = c
		default:
			loose = append(loose, c)
		}
	}
	return row, loose
}

// freeIn is every empty place a card could have to itself.
func (c *DelveCard) freeIn(row []*DelveCard) []int {
	var free []int
	for i, there := range row {
		if there == nil && c.Kind().Kind != Tool && c.belongs(i) {
			free = append(free, i)
		}
	}
	return free
}

// payRoom gives you what you've earned by meeting what the floors asked for.
func (v *delver) payRoom() {
	d := v.Delve
	if len(d.Asks) == 0 {
		return
	}
	for floor, r := range d.room().onMet {
		if d.meets(floor) {
			v.happen([]rowDeed{r}, d.Level, passing{from: d.Heading().Name})
		}
	}
}

// faceRoom is what everyone on the last floor gets for whatever you didn't meet. It adds no
// danger, or you'd be paid for leaving it.
func (m *muster) faceRoom() {
	d := m.d
	if len(d.Asks) == 0 || board.floorOf(m.From) != board.Floors-1 {
		return
	}
	for floor, r := range d.room().onUnmet {
		n := r.n.At(d.Level)
		if n == 0 || d.meets(floor) {
			continue
		}
		m.AllEnemies = append(m.AllEnemies, AuraStack{r.aura, n})
		m.because("Everyone here is %s, because floor %d doesn't have what it asks for", r.aura.stacked(n), floor+1)
	}
}

// Asked is what one floor is asking for, for the player.
type Asked struct {
	Floor int // from 1
	ID    AskID
	Text  string
	Met   bool
	Then  string // what comes of it
	Signs Signs  // the same, without words
}

// Asked is every floor's, from the top.
func (d *Delve) Asked() []Asked {
	var all []Asked
	for floor, a := range d.Asks {
		all = append(all, Asked{floor + 1, a.ID, a.ID.Kind().Name, d.meets(floor), d.room().comes(floor, d.Level), d.room().comesSigns(floor, d.Level)})
	}
	return all
}

// comes is what meeting one floor's does, or not meeting it.
func (r Room) comes(floor, level int) string {
	if r.onMet != nil {
		return "If you do, " + r.onMet[floor].say(r.onMet[floor].n.At(level))
	}
	given := r.onUnmet[floor]
	n := given.n.At(level)
	return fmt.Sprintf("If not, everyone on floor %d is %s: %s", board.Floors, given.aura.stacked(n), given.aura.Kind().scaledText(n))
}
