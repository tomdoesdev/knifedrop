package sim

import (
	"math/rand/v2"
	"reflect"
	"slices"
	"strings"
	"testing"
)

// weakDungeon can be explored at random without dying straight away.
func weakDungeon(n int) RunSetup {
	s := weakRun(n)
	s.Fights, s.IdolAfter = nil, 0
	k := Dungeons()[0]
	k.Rooms = slices.Clone(k.Rooms)
	for i := range k.Rooms {
		k.Rooms[i].Enemies = slices.Clone(k.Rooms[i].Enemies)
		for j := range k.Rooms[i].Enemies {
			k.Rooms[i].Enemies[j].Health = 1 + n%5
		}
	}
	s.Dungeon = &k
	return s
}

// wander picks anything allowed, but doesn't often leave.
func wander(r *Run, choose *rand.Rand) Command {
	legal := r.Legal()
	c := legal[choose.IntN(len(legal))]
	if c.Kind == Leave && choose.IntN(20) > 0 {
		return wander(r, choose)
	}
	return c
}

func TestRandomExploring(t *testing.T) {
	saw, entered, outcomes := map[EventKind]int{}, map[string]int{}, map[Outcome]int{}
	for seed := range uint64(200) {
		choose := rand.New(rand.NewPCG(seed, 1))
		a, _ := NewRun(seed, weakDungeon(int(seed)))
		b, _ := NewRun(seed, weakDungeon(int(seed)))
		things := func() int {
			n := len(a.Pack) + len(a.Belt) + len(a.Baggage)
			for _, room := range a.Dungeon.Rooms {
				n += len(room.Items)
			}
			return n
		}
		want := things()
		for a.Outcome == Ongoing {
			c := wander(a, choose)
			events, err := a.Apply(c)
			if err != nil {
				t.Fatalf("seed %d: %+v: %v", seed, c, err)
			}
			if again, _ := b.Apply(c); !reflect.DeepEqual(events, again) {
				t.Fatalf("seed %d: %v then %v", seed, events, again)
			}
			for _, e := range events {
				saw[e.Kind]++
				if text := e.String(); strings.HasPrefix(text, "Unknown") {
					t.Fatal(text)
				}
				switch e.Kind {
				case RoomEntered:
					entered[e.Name]++
				case ItemFound:
					want++
				}
			}
			if c.Kind == EatToHeal || c.Kind == EatForFatigue {
				want--
			}
			if a.Between() {
				if a.Dungeon.Room().Fight != 0 {
					t.Fatalf("seed %d: resting in the %s, with enemies in it", seed, a.Dungeon.Room().Name)
				}
				if a.Fight.Round > 0 && c.Kind < EatToHeal { // it's just been won
					for _, card := range a.Fight.Graveyard {
						if card.Kind().Item() {
							want--
						}
					}
				}
				if got := things(); got != want {
					t.Fatalf("seed %d: after %+v there are %d things, want %d", seed, c, got, want)
				}
			}
		}
		outcomes[a.Outcome]++
	}
	for _, kind := range []EventKind{DoorBashed, ItemPickedUp, ItemPutDown, AuraGained, AuraEnded, Rested, RunEnded, Ambushed} {
		if saw[kind] == 0 {
			t.Errorf("%v never happened", kind)
		}
	}
	if len(entered) != len(Dungeons()[0].Rooms) {
		t.Errorf("only got into %v", entered)
	}
	if outcomes[Won] == 0 || outcomes[Lost] == 0 {
		t.Errorf("want some of each: %v", outcomes)
	}
}

// A room's fight is the same whichever way you got there.
func TestRoomsDealTheSameFight(t *testing.T) {
	hands := map[string][]Card{}
	for _, way := range []string{"guardroom chapel", "chapel guardroom"} {
		r, _ := NewRun(3, weakDungeon(0))
		for _, room := range append([]string{"hall"}, strings.Fields(way)...) {
			if r.Dungeon.Here != "stairs" && r.Dungeon.Here != "hall" {
				mustRun(t, r, Command{Kind: GoTo, Room: "hall"})
			}
			mustRun(t, r, Command{Kind: GoTo, Room: RoomID(room)})
			if room == "hall" {
				continue
			}
			if was, ok := hands[room]; ok && !slices.Equal(was, r.Fight.Hand) {
				t.Errorf("%s: dealt %v, then %v", room, was, r.Fight.Hand)
			}
			hands[room] = slices.Clone(r.Fight.Hand)
			r.Fight.Enemies = nil
			r.Fight.settle()
			r.catchUp()
			r.takeEvents()
		}
	}
}

// The page only shows what changed if the events say so.
func TestPickingUpAnAura(t *testing.T) {
	r, _ := NewRun(1, weakDungeon(0))
	r.Dungeon.Rooms[0].Items = r.newCards([]CardID{"seers_gem", "seers_gem", "potion"})
	for _, test := range []struct {
		c    Command
		want []string
	}{
		{Command{Kind: PickUp, Item: "seers_gem"}, []string{"You pick up the Seer's gem.", "You are true-sighted."}},
		{Command{Kind: PickUp, Item: "seers_gem"}, []string{"You pick up the Seer's gem."}},
		{Command{Kind: PickUp, Item: "potion"}, []string{"You pick up the Potion."}},
		{Command{Kind: PutDown, Item: "seers_gem"}, []string{"You put down the Seer's gem."}},
		{Command{Kind: PutDown, Item: "seers_gem"}, []string{"You put down the Seer's gem.", "You are no longer true-sighted."}},
	} {
		events, err := r.Apply(test.c)
		var got []string
		for _, e := range events {
			got = append(got, e.String())
		}
		if err != nil || !slices.Equal(got, test.want) {
			t.Errorf("%+v: %q, %v; want %q", test.c, got, err, test.want)
		}
	}
	if !r.FightsLeft() {
		t.Error("want fights left, with three rooms still full")
	}
	for i := range r.Dungeon.Rooms {
		r.Dungeon.Rooms[i].Fight = 0
	}
	if r.FightsLeft() {
		t.Error("want no fights left in an empty dungeon")
	}
}

func mustRun(t *testing.T, r *Run, c Command) {
	t.Helper()
	if _, err := r.Apply(c); err != nil {
		t.Fatalf("%+v: %v", c, err)
	}
}

func TestDungeonMistakes(t *testing.T) {
	room := func(id, at, more string) string {
		return `{ id = "` + id + `", name = "?", text = "?", hint = "?", at = "` + at + `", ` + more + ` }, `
	}
	for _, test := range []struct{ name, rooms, doors, want string }{
		{"no way out", room("a", "a1", ""), "", "there's no way out"},
		{"nowhere to start", room("b", "a1", "exit = true"), "", `no room called "a" to start in`},
		{"two of a room", room("a", "a1", "exit = true") + room("a", "a2", ""), "", `two rooms called "a"`},
		{"two in one place", room("a", "a1", "exit = true") + room("b", "a1", ""), "", "both at a1"},
		{"off the map", room("a", "d1", "exit = true"), "", `"d1" isn't a square`},
		{"a door to nowhere", room("a", "a1", "exit = true"), `{ from = "a", to = "z" }`, `door 1: there's no room called "z"`},
		{"a door too far", room("a", "a1", "exit = true") + room("b", "b2", ""), `{ from = "a", to = "b" }`, "aren't next to each other"},
		{"a door to itself", room("a", "a1", "exit = true"), `{ from = "a", to = "a" }`, "aren't next to each other"},
		{"two doors", room("a", "a1", "exit = true") + room("b", "a2", ""), `{ from = "a", to = "b" }, { from = "b", to = "a" }`, "already a door"},
		{"hidden for good", room("a", "a1", "exit = true") + room("b", "a2", ""), `{ from = "a", to = "b", hidden = true }`, "needs something to find it with"},
		{"a missing effect", room("a", "a1", "exit = true") + room("b", "a2", ""), `{ from = "a", to = "b", needs = "luck" }`, `no effect called "luck"`},
		{"a missing item", room("a", "a1", `exit = true, items = { "spoon" }`), "", `a: there's no item called "spoon"`},
		{"a missing enemy", room("a", "a1", `exit = true, enemies = { { id = "bat", at = "a1" } }`), "", `a: there's no enemy called "bat"`},
		{"two enemies in one place", room("a", "a1", `exit = true, enemies = { { id = "bat", at = "a1" }, { id = "bat", at = "a1" } }`), "", "already someone at a1"},
		{"a misspelling", room("a", "a1", `exit = true, itms = { "potion" }`), "", "itms isn't something this can have"},
	} {
		t.Run(test.name, func(t *testing.T) {
			text := `dungeon { id = "x", name = "X", start = "a", rooms = { ` + test.rooms + ` }, doors = { ` + test.doors + ` } }`
			if test.doors == "" {
				text = strings.Replace(text, ", doors = {  }", "", 1)
			}
			if _, err := loadText(text); err == nil || !strings.Contains(err.Error(), test.want) || !strings.Contains(err.Error(), "test.lua:1:") {
				t.Errorf("got %v, want it to mention %s, and where", err, test.want)
			}
		})
	}
}
