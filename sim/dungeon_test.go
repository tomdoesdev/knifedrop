package sim

import (
	"fmt"
	"math/rand/v2"
	"reflect"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
)

// weakDungeon is a generated one that can be explored at random without dying
// straight away.
func weakDungeon(n int) RunSetup {
	k := Dungeons()[0].Draw(uint64(n))
	for _, f := range k.Floors {
		for _, thing := range f.Legend {
			for i := range thing.Enemies {
				thing.Enemies[i].Health = 1 + n%5
			}
		}
	}
	s := inside(n, k)
	if n%4 == 3 {
		s.Attention = 70 // so the Keeper often comes
	}
	return s
}

// drawn is a run on one floor, drawn by hand.
func drawn(legend map[string]Thing, rows ...string) RunSetup {
	return inside(0, DungeonKind{Floors: []FloorKind{{Name: "Test", Map: rows, Legend: legend}}})
}

func inside(n int, k DungeonKind) RunSetup {
	s := weakRun(n)
	s.Fights, s.IdolAfter, s.Dungeon = nil, 0, &k
	return s
}

// wander mostly explores, but often does something else that's allowed. It heads
// home after enough turns, or once it's hunted.
func wander(r *Run, choose *rand.Rand, longEnough int) Command {
	legal := r.Legal()
	c := legal[choose.IntN(len(legal))]
	if !r.Between() || r.Dungeon == nil {
		return c
	}
	d := r.Dungeon
	home, stairs := d.Turn > longEnough || d.Keeper != nil, byte(StairsDown)
	if home {
		stairs = StairsUp
	}
	for _, rare := range legal {
		if (rare.Kind == BashDoor || rare.Kind == Pray) && choose.IntN(3) == 0 {
			return rare
		}
	}
	if here := d.Here(); len(here) > 0 && choose.IntN(2) == 0 {
		return Command{Kind: PickUp, Item: here[0].ID}
	}
	if here := d.GearHere(); len(here) > 0 && choose.IntN(3) == 0 {
		return Command{Kind: Wear, Gear: here[0].ID}
	}
	for _, p := range d.Floor().Packs {
		if p.Seen && p.Mood == Asleep && choose.IntN(4) == 0 {
			if way, err := r.Toward(p.At[0]); err == nil {
				return Command{Kind: Step, Dir: way}
			}
		}
	}
	if choose.IntN(5) > 0 {
		if way, err := r.Explore(); err == nil && !home {
			return Command{Kind: Step, Dir: way}
		}
		if at, ok := d.Floor().Known.Find(stairs); ok {
			if at == d.At {
				return Command{Kind: UseStairs}
			}
			if way, err := r.Toward(at); err == nil {
				return Command{Kind: Step, Dir: way}
			}
		}
	}
	if c.Kind == UseStairs && !home && d.Depth == 0 && d.Floor().Map.At(d.At) == StairsUp {
		return Command{Kind: Wait}
	}
	return c
}

func mustRun(t *testing.T, r *Run, c Command) []string {
	t.Helper()
	events, err := r.Apply(c)
	if err != nil {
		t.Fatalf("%+v: %v", c, err)
	}
	var said []string
	for _, e := range events {
		said = append(said, e.String())
	}
	return said
}

func TestRandomExploring(t *testing.T) {
	var saw [KeeperFollowed + 1]atomic.Int64
	var won, lost, deepest atomic.Int64
	t.Run("seeds", func(t *testing.T) {
		for seed := range uint64(120) {
			t.Run(fmt.Sprint(seed), func(t *testing.T) {
				t.Parallel()
				r := exploreAtRandom(t, seed, func(e Event) { saw[e.Kind].Add(1) })
				if r.Outcome == Won {
					won.Add(1)
				} else {
					lost.Add(1)
				}
				if r.Dungeon.Floors[2].Known.contains(Point{}) && strings.TrimSpace(strings.Join(r.Dungeon.Floors[2].Known, "")) != "" {
					deepest.Add(1)
				}
			})
		}
	})
	for _, kind := range []EventKind{FloorEntered, DoorBashed, DoorUnlocked, ItemPickedUp, ItemPutDown, ItemSeen, ItemsHere, PackSeen, PackAlerted,
		PackLost, CaughtAsleep, GearWorn, TechniquesOffered, TechniqueLearned, Prayed, HuntBegan, KeeperFollowed, Hunted, AuraGained, AuraEnded, Rested, RunEnded, Ambushed} {
		if saw[kind].Load() == 0 {
			t.Errorf("event %d never happened", kind)
		}
	}
	if won.Load() == 0 || lost.Load() == 0 || deepest.Load() == 0 {
		t.Errorf("%d won, %d lost, and %d got to the last floor", won.Load(), lost.Load(), deepest.Load())
	}
}

// exploreAtRandom plays one run twice over, and makes sure both go the same way
// and nothing you could carry ever vanishes.
func exploreAtRandom(t *testing.T, seed uint64, saw func(Event)) *Run {
	choose, longEnough := rand.New(rand.NewPCG(seed, 1)), 300+300*int(seed%3)
	a, _ := NewRun(seed, weakDungeon(int(seed)))
	b, _ := NewRun(seed, weakDungeon(int(seed)))
	things := func() int {
		n := len(a.Pack) + len(a.Belt) + len(a.Baggage)
		for _, f := range a.Dungeon.Floors {
			n += len(f.Items)
		}
		return n
	}
	want := things()
	for a.Outcome == Ongoing {
		c, fight := wander(a, choose, longEnough), a.Fight
		events, err := a.Apply(c)
		if err != nil {
			t.Fatalf("%+v: %v", c, err)
		}
		if again, _ := b.Apply(c); !reflect.DeepEqual(events, again) {
			t.Fatalf("%v then %v", events, again)
		}
		for _, e := range events {
			saw(e)
			if text := e.String(); strings.HasPrefix(text, "Unknown") || strings.Contains(text, "%!") {
				t.Fatal(text)
			}
			if e.Kind == ItemFound {
				want++
			}
		}
		if c.Kind == Eat {
			want--
		}
		if !a.Between() {
			continue
		}
		if c.Kind < Rest && fight == a.Fight { // it's just been won
			for _, card := range fight.Graveyard {
				if card.Kind().Item() {
					want--
				}
			}
		}
		if got := things(); got != want {
			t.Fatalf("after %+v there are %d things, want %d", c, got, want)
		}
		checkFloor(t, a)
	}
	return a
}

// checkFloor makes sure nobody's somewhere they can't be.
func checkFloor(t *testing.T, r *Run) {
	t.Helper()
	d, f := r.Dungeon, r.Dungeon.Floor()
	taken := map[Point]bool{d.At: true}
	if !walkable(f.Map.At(d.At)) {
		t.Fatalf("you're in %s", TileName(f.Map.At(d.At)))
	}
	for _, p := range f.Packs {
		for i, at := range p.At {
			if !walkable(f.Map.At(at)) || taken[at] {
				t.Fatalf("turn %d: someone's at %v, in a wall or on top of someone else", d.Turn, at)
			}
			taken[at] = true
			if i > 0 && at.steps(p.At[i-1]) > 6 {
				t.Fatalf("turn %d: a pack has come apart: %v", d.Turn, p.At)
			}
		}
	}
	for y, row := range f.Known {
		for x := range row {
			if known, real := row[x], f.Map[y][x]; known != Unknown && known != real && !(known == Wall && real == FakeWall) {
				t.Fatalf("you remember %q at %d,%d, but it's %q", known, x, y, real)
			}
		}
	}
}

// Whatever the seed, you can get to everything, and there's more than one way
// round.
func TestEveryDungeonCanBeExplored(t *testing.T) {
	var loops atomic.Int64
	t.Run("seeds", func(t *testing.T) {
		for part := range uint64(5) {
			t.Run(fmt.Sprint(part), func(t *testing.T) {
				t.Parallel()
				for seed := part * 50; seed < (part+1)*50; seed++ {
					loops.Add(int64(checkDrawing(t, seed)))
				}
			})
		}
	})
	if average := float64(loops.Load()) / 750; average < 1.5 {
		t.Errorf("only %.1f loops on a floor", average)
	}
}

// checkDrawing makes sure you can get everywhere, and counts the loops.
func checkDrawing(t *testing.T, seed uint64) int {
	loops := 0
	k := Dungeons()[0].Draw(seed)
	if err := k.Check(); err != nil {
		t.Fatalf("seed %d: %v", seed, err)
	}
	if !reflect.DeepEqual(k, Dungeons()[0].Draw(seed)) {
		t.Fatalf("seed %d isn't the same every time", seed)
	}
	has := map[EffectID]bool{}
	for again := true; again; { // you might have to come back up with something
		again = false
		for i, f := range k.Floors {
			up, _ := f.Map.Find(StairsUp)
			tile := func(p Point) byte {
				if _, letter := f.Legend[string(f.Map.At(p))]; letter {
					return Ground
				}
				return f.Map.At(p)
			}
			far := f.Map.distances(up, func(p Point) bool { return walkable(tile(p)) || has[needs[tile(p)]] })
			for _, p := range f.Map.points() {
				reached := far[f.Map.index(p)] >= 0
				if thing := f.Legend[string(f.Map.At(p))]; reached {
					for _, id := range thing.Items {
						if aura := id.Kind().whileCarried; aura != "" {
							for _, part := range aura.Kind().parts {
								if !has[part.ID] {
									has[part.ID], again = true, true
								}
							}
						}
					}
				} else if !again && walkable(tile(p)) && i == len(k.Floors)-1 {
					t.Fatalf("seed %d, floor %d: there's no way to %v\n%s", seed, i+1, p, strings.Join(f.Map, "\n"))
				}
			}
		}
	}
	for _, f := range k.Floors {
		loops += countLoops(f)
	}
	return loops
}

// countLoops is how many doors you could brick up without cutting anything off.
func countLoops(f FloorKind) int {
	n := 0
	up, _ := f.Map.Find(StairsUp)
	reach := func(without Point) int {
		far := f.Map.distances(up, func(p Point) bool { return f.Map.At(p) != Wall && p != without })
		return len(slices.DeleteFunc(far, func(steps int) bool { return steps < 0 }))
	}
	all := reach(Point{-1, -1})
	for _, p := range f.Map.points() {
		if f.Map.At(p) == Door && reach(p) == all-1 {
			n++
		}
	}
	return n
}

func TestSightWorksBothWays(t *testing.T) {
	for seed := range uint64(6) {
		m := Dungeons()[0].Draw(seed).Floors[0].Map
		open := slices.DeleteFunc(m.points(), func(p Point) bool { return m.At(p) == Wall || !clearOf(m)(p) })
		seen := map[Point][]bool{}
		for _, p := range open {
			seen[p] = m.sight(p, clearOf(m))
		}
		for _, p := range open {
			for _, q := range open {
				if seen[p][m.index(q)] != seen[q][m.index(p)] {
					t.Fatalf("seed %d: only one of %v and %v can see the other", seed, p, q)
				}
			}
			for _, q := range around(p) {
				if m.contains(q) && !seen[p][m.index(q)] {
					t.Fatalf("seed %d: from %v, you can't see %v right beside you", seed, p, q)
				}
			}
		}
	}
}

func clearOf(m Map) func(Point) bool {
	return func(p Point) bool {
		return m.At(p) != Wall && m.At(p) != Door && m.At(p) != IronDoor && m.At(p) != FakeWall
	}
}

// What you can see from a few places, drawn out.
func TestWhatYouSee(t *testing.T) {
	for _, test := range []struct {
		name       string
		rows, want []string
	}{
		{"a pillar hides what's behind it",
			[]string{"#########", "#.......#", "#.......#", "#..#....#", "#<......#", "#########"},
			[]string{"#######  ", "#.....   ", "#...    #", "#..# ...#", "#@......#", "#########"}},
		{"a door hides the next room, until you're in it",
			[]string{"#######", "#<+...#", "#######"},
			[]string{"###    ", "#@+    ", "###    "}},
		{"you only see as far as your light",
			[]string{"#############", "#<..........#", "#############"},
			[]string{"#########    ", "#@.......    ", "#########    "}},
		{"a brazier shows you more, but not what's in between",
			[]string{"########################", "#<...................*.#", "########################"},
			[]string{"#########       ########", "#@.......       .....*.#", "#########       ########"}},
		{"a fake wall looks like any other",
			[]string{"#####", "#<%.#", "#####"},
			[]string{"###  ", "#@#  ", "###  "}},
	} {
		r, _ := NewRun(1, drawn(nil, test.rows...))
		if got := r.Drawn(); !slices.Equal(got, test.want) {
			t.Errorf("%s: got\n%s\nwant\n%s", test.name, strings.Join(got, "\n"), strings.Join(test.want, "\n"))
		}
	}
}

// Each pack's fight is dealt the same, whichever you meet first.
func TestPacksDealTheSameFight(t *testing.T) {
	hands := map[int][]Card{}
	legend := map[string]Thing{"A": {Enemies: []Enemy{{ID: "skeleton"}}, Asleep: true}, "B": {Enemies: []Enemy{{ID: "archer"}}, Asleep: true}}
	for _, ways := range [][]Direction{{"w", "e"}, {"e", "w"}} {
		r, _ := NewRun(3, drawn(legend, "A<B"))
		for _, way := range ways {
			mustRun(t, r, Command{Kind: Step, Dir: way})
			n := r.Number
			if was, ok := hands[n]; ok && !slices.Equal(was, r.Fight.Hand) {
				t.Errorf("fight %d: dealt %v, then %v", n, was, r.Fight.Hand)
			}
			hands[n] = slices.Clone(r.Fight.Hand)
			r.Fight.Enemies = nil
			r.Fight.settle()
			r.catchUp()
			r.takeEvents()
			r.look()
		}
		if r.FightsLeft() {
			t.Error("want nobody left")
		}
	}
}

// The page only shows what changed if the events say so.
func TestPickingUpAnAura(t *testing.T) {
	r, _ := NewRun(1, drawn(map[string]Thing{"g": {Items: []CardID{"seers_gem", "seers_gem", "potion"}}}, "<g"))
	if got, want := mustRun(t, r, Command{Kind: Step, Dir: "e"}), []string{"Here: 2 Seer's gems and a Potion."}; !slices.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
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
		if got := mustRun(t, r, test.c); !slices.Equal(got, test.want) {
			t.Errorf("%+v: %q, want %q", test.c, got, test.want)
		}
	}
}

// A pack turning round in a corridor has to get past itself.
func TestPacksFollowTheirLeader(t *testing.T) {
	for _, test := range []struct {
		to   int
		want []int
	}{{4, []int{4, 3, 2, 1}}, {2, []int{2, 3, 1, 0}}, {1, []int{1, 3, 2, 0}}} {
		p := Pack{}
		for _, x := range []int{3, 2, 1, 0} {
			p.At = append(p.At, Point{X: x})
		}
		p.follow(Point{X: test.to})
		var got []int
		for _, at := range p.At {
			got = append(got, at.X)
		}
		if !slices.Equal(got, test.want) {
			t.Errorf("to %d: got %v, want %v", test.to, got, test.want)
		}
	}
}

// Someone wandering is in no hurry, so you can keep away from them.
func TestWanderersAreSlow(t *testing.T) {
	r, _ := NewRun(1, drawn(map[string]Thing{"A": {Enemies: []Enemy{{ID: "ogre"}}}}, "#<+...................A#"))
	p, moved := &r.Dungeon.Floors[0].Packs[0], 0
	for range 20 {
		was := p.At[0]
		mustRun(t, r, Command{Kind: Wait})
		if p.At[0] != was {
			moved++
		}
	}
	if p.Mood != Wandering || moved < 3 || moved > 10 {
		t.Errorf("%s, and moved %d times in 20 turns", p.Mood, moved)
	}
}

// For a few turns, a pack knows where you've gone without seeing you.
func TestPacksLoseTheTrail(t *testing.T) {
	r, _ := NewRun(1, drawn(map[string]Thing{"A": {Enemies: []Enemy{{ID: "ogre"}}}}, "#<+...................A#"))
	p := &r.Dungeon.Floors[0].Packs[0]
	last := Point{X: 10}
	p.Mood, p.Goal, p.Cold = Hunting, &last, scent-2
	r.pass(1)
	if *p.Goal != r.Dungeon.At {
		t.Errorf("it's still going to %v", *p.Goal)
	}
	p.Goal = &last
	r.pass(1)
	if *p.Goal != last || p.Mood != Hunting {
		t.Errorf("%s, going to %v", p.Mood, *p.Goal)
	}
}

func TestYouNoticeWhenASleeperHasGone(t *testing.T) {
	r, _ := NewRun(1, drawn(map[string]Thing{"A": {Enemies: []Enemy{{ID: "ogre"}}, Asleep: true}}, "#<....A......+..#"))
	p := &r.Dungeon.Floors[0].Packs[0]
	if len(p.Last) != 1 {
		t.Fatalf("want to remember it: %+v", p)
	}
	p.At[0], p.Mood = Point{X: 14}, Wandering
	if r.look(); p.Last != nil {
		t.Errorf("you still remember it at %v, but you can see it's gone", p.Last)
	}
}

// Stone is the only thing the Keeper has to go round.
func TestTheKeepersWay(t *testing.T) {
	for _, test := range []struct {
		want int
		rows []string
	}{
		{4, []string{"#####", "#.#<#", "#.#.#", "#...#", "#####"}},
		{2, []string{"#####", "#.%<#", "#.#.#", "#...#", "#####"}},
		{2, []string{"#####", "#.=<#", "#.#.#", "#...#", "#####"}},
	} {
		r, _ := NewRun(1, drawn(nil, test.rows...))
		r.Dungeon.Keeper = &Keeper{At: Point{1, 1}}
		if got := r.KeeperSteps(); got != test.want {
			t.Errorf("he's %d steps away, want %d, in\n%s", got, test.want, strings.Join(test.rows, "\n"))
		}
	}
}

func TestFormation(t *testing.T) {
	var got []Square
	for _, e := range formation([]EnemyID{"archer", "skeleton", "skeleton", "skeleton", "skeleton"}) {
		got = append(got, e.At)
	}
	if want := []Square{{0, 2}, {0, 0}, {1, 0}, {2, 0}, {0, 1}}; !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestDrawingMistakes(t *testing.T) {
	one := map[string]Thing{"a": {Items: []CardID{"potion"}}}
	for _, test := range []struct {
		want   string
		legend map[string]Thing
		floors [][]string
	}{
		{"there are no floors", nil, nil},
		{"floor 1: the map is empty", nil, [][]string{{}}},
		{"row 2 of the map is 1 wide, but the first is 2", nil, [][]string{{"<.", "."}}},
		{`'x' in row 1 of the map isn't a tile`, nil, [][]string{{"<x"}}},
		{"floor 1: it needs 1 stairs up and 0 down, not 0 and 0", nil, [][]string{{".."}}},
		{"it needs 1 stairs up and 0 down, not 1 and 1", nil, [][]string{{"<>"}}},
		{"floor 1: it needs 1 stairs up and 1 down, not 1 and 0", nil, [][]string{{"<"}, {"<"}}},
		{`"a" is in the legend, but not on the map`, one, [][]string{{"<"}}},
		{`"#" can't be in the legend`, map[string]Thing{"#": one["a"]}, [][]string{{"<#"}}},
		{`"a" should be either items, gear, or enemies`, map[string]Thing{"a": {}}, [][]string{{"<a"}}},
		{`"a" has 1 enemies, but is on the map 2 times`, map[string]Thing{"a": {Enemies: []Enemy{{ID: "ogre"}}}}, [][]string{{"<aa"}}},
	} {
		k := DungeonKind{}
		for _, rows := range test.floors {
			k.Floors = append(k.Floors, FloorKind{Map: rows, Legend: test.legend})
		}
		if err := k.Check(); err == nil || !strings.Contains(err.Error(), test.want) {
			t.Errorf("got %v, want %s", err, test.want)
		}
	}
}

func TestDungeonPlanMistakes(t *testing.T) {
	for floor, want := range map[string]string{
		``:                               "needs name",
		`name = "?", packs = 1`:          "packs is how many to choose from enemies",
		`name = "?", loot = 1`:           "loot is how many to choose from items",
		`name = "?", always = {"spoon"}`: `floor 1: there's no item called "spoon"`,
		`name = "?", packs = 1, enemies = { { "bat" } }`:                                    `there's no enemy called "bat"`,
		`name = "?", packs = 1, enemies = { "bat" }`:                                        "enemies should be a list of lists",
		`name = "?", packs = 1, enemies = { {} }`:                                           "enemies has an empty list in it",
		`name = "?", packs = 1, enemies = { { "bat", "bat", "bat", "bat", "bat", "bat" } }`: `there's no enemy called "bat"`,
		`name = "?", itms = {"potion"}`:                                                     "itms isn't something this can have",
	} {
		_, err := loadText(`dungeon { id = "x", name = "X", floors = { { ` + floor + ` } } }`)
		if err == nil || !strings.Contains(err.Error(), want) || !strings.Contains(err.Error(), "test.lua:1:") {
			t.Errorf("%s: got %v, want it to mention %s, and where", floor, err, want)
		}
	}
	for want, f := range map[string]FloorPlan{
		"guards are for what's locked": {Guards: []EnemyID{"ogre"}},
		"a floor can have up to 8":     {Packs: 9, Enemies: [][]EnemyID{{"ogre"}}},
		"up to 5 enemies, not 6":       {Packs: 1, Enemies: [][]EnemyID{slices.Repeat([]EnemyID{"ogre"}, 6)}},
	} {
		if err := loaded.checkFloor(f); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("got %v, want %s", err, want)
		}
	}
}

// Someone asleep in the way used to make you turn back when you saw them, and turn
// round again when you didn't, for ever.
func TestJourneysEnd(t *testing.T) {
	for seed := range uint64(6) {
		seed += 110 // 113 is one that used to go wrong
		t.Run(fmt.Sprint(seed), func(t *testing.T) {
			t.Parallel()
			k := Dungeons()[0].Draw(seed)
			r, _ := NewRun(seed, RunSetup{Setup: Setup{Deck: StartingDeck(), Health: 50, MaxHealth: 50}, Dungeon: &k})
			f := r.Dungeon.Floor() // where you know the way, and nobody's awake
			f.Packs = slices.DeleteFunc(f.Packs, func(p Pack) bool { return p.Mood != Asleep })
			f.Known = slices.Clone(f.Map)
			r.look()
			for i, to := range f.Map.points() {
				if i%31 != 0 || !walkable(f.Map.At(to)) {
					continue
				}
				stood := map[Point]int{}
				for r.Dungeon.At != to {
					way, err := r.Toward(to)
					if err != nil {
						break
					}
					mustRun(t, r, Command{Kind: Step, Dir: way})
					if !r.Between() {
						return // someone was in the only way there
					}
					if stood[r.Dungeon.At]++; stood[r.Dungeon.At] > 3 {
						t.Fatalf("going to %v, you've stood on %v %d times", to, r.Dungeon.At, stood[r.Dungeon.At])
					}
				}
			}
		})
	}
}
