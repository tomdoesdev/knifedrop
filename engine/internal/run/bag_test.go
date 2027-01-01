package run

import (
	"reflect"
	"slices"
	"strings"
	"testing"

	"knifedrop/internal/check"
)

// One slot for hooks and a small grid. A hook is too long to lie across it.
const bags = `containers={
    hand={name="Hand",slot=true,accepts={"hook"}},
    sack={name="Sack",rows={"##","##","#."}}},
  recipes={{left="hook",right="hook",result="chain"},{left="hook",right="bead",result="block"}},
  gear={
    hook={name="Hook",kind="hook",shape={"#","#","#"},effects={{when="turn",op="block",amount=3}}},
    bead={name="Bead",kind="charm",effects={{when="turn",op="block",amount=1}}},
    chain={name="Chain",kind="charm",shape={"##","#."},effects={{when="turn",op="block",amount=9}}},
    block={name="Block",kind="charm",shape={"##","##"},effects={{when="turn",op="block",amount=20}}},`

func bagged(t *testing.T, finds ...string) *Run {
	t.Helper()
	return baggedWith(t, func(s string) string { return s }, finds...)
}

func baggedWith(t *testing.T, change func(string) string, finds ...string) *Run {
	t.Helper()
	r := begin(t, edited(t, func(s string) string {
		s = strings.Replace(s, `recipes={{left="glove",right="ring",result="gauntlet"}},`, "", 1)
		s = strings.ReplaceAll(s, `ability="turn"}`, `ability="turn",containers={"hand","sack"},inventory="bag"}`)
		return change(strings.Replace(s, "gear = {", bags, 1))
	}))
	tr := r.begin(false)
	for _, key := range finds {
		tr.state.gain(tr.pack, tr.start.Class, key)
	}
	r.live = *tr.state
	return r
}

func put(t *testing.T, r *Run, id ID, at place) {
	t.Helper()
	play(t, r, Command{Number: r.live.Number, Action: "stow", Source: id, Place: at})
}

func blocked(t *testing.T, r *Run) int {
	t.Helper()
	r = restore(t, r)
	enter(t, r, "fight")
	return r.View().Combat.Block
}

func TestFindsArePlaced(t *testing.T) {
	r := bagged(t, "hook", "hook", "bead", "bead", "bead")
	g := r.live.Hero.Gear
	want := map[ID]place{g[0].ID: {Container: "hand"}, g[1].ID: {Container: "sack"}, g[2].ID: {Container: "sack", X: 1}, g[3].ID: {Container: "sack", X: 1, Y: 1}}
	check.ErrorIf(t, !reflect.DeepEqual(r.live.Hero.Places, want), "places %v", r.live.Hero.Places)
	check.ErrorIf(t, blocked(t, r) != 3+3+1+1, "an item in the backpack worked: %d", blocked(t, r))
}

func TestStowSwapsAndUnequips(t *testing.T) {
	r := bagged(t, "hook", "hook")
	first, second := r.live.Hero.Gear[0].ID, r.live.Hero.Gear[1].ID
	put(t, r, second, place{Container: "hand"})
	check.ErrorIf(t, r.live.Hero.Places[first] != place{Container: "sack"}, "the first hook should move over")
	play(t, r, Command{Number: r.live.Number, Action: "unequip", Source: first})
	check.ErrorIf(t, blocked(t, r) != 3, "block %d", blocked(t, r))
	for _, at := range []place{{Container: "sack", X: 1}, {Container: "sack", Turn: 1}, {Container: "sack", Turn: 2}, {Container: "hand", X: 1}, {Container: "hall"}} {
		reject(t, r, Command{Number: r.live.Number, Action: "stow", Source: first, Place: at})
	}
	enter(t, r, "fight")
	reject(t, r, Command{Number: r.live.Number, Action: "stow", Source: first, Place: place{Container: "sack"}})
}

func TestMergeWithoutRoom(t *testing.T) {
	r := bagged(t, "hook", "bead", "bead", "bead", "bead")
	tr := r.begin(false)
	g := tr.Hero.Gear
	check.NoError(t, combine{g[0].ID, g[1].ID}.apply(tr))
	last := tr.Hero.Gear[len(tr.Hero.Gear)-1]
	_, placed := tr.Hero.Places[last.ID]
	check.ErrorIf(t, last.Key != "block" || placed || len(tr.Hero.Places) != 3, "places %v", tr.Hero.Places)
}

// The player is warned before paying, and the ingredients count as free space.
func TestNoRoomWarnings(t *testing.T) {
	r := bagged(t, "hook", "bead", "bead", "bead", "bead")
	g := r.live.Hero.Gear
	b := r.bag()
	check.ErrorIf(t, !b.noRoom("chain") || !b.noRoom("block", g[0].ID, g[1].ID), "no warning")
	check.ErrorIf(t, b.noRoom("block", g[1].ID, g[2].ID, g[3].ID, g[4].ID) || b.noRoom(""), "needless warning")
	for _, m := range merges(&r.live, r.content.p, r.start.Class) {
		check.ErrorIf(t, !m.NoRoom, "no warning for %s", m.Name)
	}
}

func TestBagView(t *testing.T) {
	v := bagged(t, "hook", "hook", "bead", "bead", "bead", "bead").View()
	sack := v.Containers[1]
	check.ErrorIf(t, !v.Containers[0].Slot || sack.Slot || sack.Name != "Sack" || sack.Columns != 2 || sack.Rows != 3 || len(sack.Cells) != 5, "containers %+v", v.Containers)
	check.ErrorIf(t, v.Inventory != "bag" || len(v.Gear[1].Cells()) != 3 || len(v.Gear[1].Turns) != 2, "gear %+v", v.Gear)
	first, second := v.Gear[0].ID, v.Gear[1].ID
	for want, c := range map[ID]Command{
		second: {Source: first, Place: place{Container: "sack"}},
		first:  {Source: second, Place: place{Container: "hand"}},
		0:      {Source: first, Action: "unequip"},
	} {
		other, _ := v.Displaced(c)
		check.ErrorIf(t, other.ID != want, "%v would swap out %d", c, other.ID)
	}
	_, none := v.Displaced(Command{})
	check.ErrorIf(t, none, "nothing swapped with something")
	last := v.Gear[5].Place
	check.ErrorIf(t, last != place{}, "expected a bead in the backpack, got %v", last)
}

// The first container has the first claim, in the order the class lists its gear.
func TestStartingGear(t *testing.T) {
	r := begin(t, edited(t, func(s string) string {
		s = strings.Replace(s, `recipes={{left="glove",right="ring",result="gauntlet"}},`, "", 1)
		s = strings.ReplaceAll(s, `ability="turn"}`, `ability="turn",gear={"bead","hook"},containers={"hand","sack"},inventory="bag"}`)
		return strings.Replace(s, "gear = {", bags, 1)
	}))
	g := r.View().Gear
	check.ErrorIf(t, len(g) != 2 || g[0].Place.Container != "sack" || g[1].Place.Container != "hand", "gear %+v", g)
	replay(t, r)
}

func TestDamagedPlaces(t *testing.T) {
	for name, spoil := range map[string]func(*state, ID, ID){
		"missing":  func(s *state, _, _ ID) { s.Hero.Places = nil },
		"shared":   func(s *state, a, b ID) { s.Hero.Places[b] = s.Hero.Places[a] },
		"outside":  func(s *state, a, _ ID) { s.Hero.Places[a] = place{Container: "sack", X: 9} },
		"stranger": func(s *state, a, _ ID) { s.Hero.Places[999] = place{Container: "sack"} },
	} {
		r := bagged(t, "hook", "hook")
		spoil(&r.live, r.live.Hero.Gear[0].ID, r.live.Hero.Gear[1].ID)
		data, err := r.Save()
		check.NoError(t, err)
		_, err = r.content.Restore(data)
		check.ErrorIf(t, err == nil, "accepted %s", name)
	}
}

// A card on the table says so before the player chooses it, and stops when
// there's room again.
func TestTableWarnsAboutRoom(t *testing.T) {
	c := edited(t, func(s string) string {
		s = strings.Replace(s, `recipes={{left="glove",right="ring",result="gauntlet"}},`, "", 1)
		s = strings.Replace(s, `reward="gloves"}`, `reward="find"}`, 1)
		s = strings.Replace(s, `rewards = {`, `rewards = {find={name="Block",gear="block"},`, 1)
		s = strings.Replace(s, `ability="turn"}`, `ability="turn",gear={"bead"},containers={"hand","sack"},inventory="bag"}`, 1)
		s = strings.ReplaceAll(s, `ability="rotate"}`, `ability="rotate",containers={"hand","sack"},inventory="bag"}`)
		return strings.Replace(s, "gear = {", bags, 1)
	})
	r := begin(t, c)
	chest := func() Room {
		v := r.View()
		return v.Stacks[slices.IndexFunc(v.Stacks[:], func(x Room) bool { return x.Kind == "chest" })]
	}
	check.ErrorIf(t, !chest().NoRoom, "no warning %+v", chest())
	play(t, r, Command{Number: r.live.Number, Action: "unequip", Source: r.View().Gear[0].ID})
	check.ErrorIf(t, chest().NoRoom, "needless warning")
}
