package sim

import (
	"math/rand/v2"
	"slices"
	"testing"
)

func newDelve(seed uint64, id string) *Run {
	r, _ := NewRun(seed, RunSetup{Setup: Setup{Adventurer: Adventurers()[0].ID, Health: StartingHealth, Deck: StartingDeck()}, Delve: &DelveStart{ID: id}})
	return r
}

// everyCard is the number of every card there is, wherever it's got to.
func (d *Delve) everyCard() []int {
	var all []int
	for _, c := range slices.Concat(d.Shown(), d.Deck, d.Packed) {
		all = append(all, c.Num)
		if c.Level < 1 || c.Level > TopLevel || len(c.Tools) > c.Level {
			panic("a broken card")
		}
	}
	slices.Sort(all)
	return all
}

// winFight skips the fight itself, so tests can get on with the row.
func (r *Run) winFight() {
	r.Fight.Enemies, r.Fight.Outcome = nil, Won
	r.catchUp()
	r.takeEvents()
}

// Playing at random never breaks anything: cards are never lost or copied while
// you set out the row, you're never stuck, and runs end.
func TestDelvesAtRandom(t *testing.T) {
	won, lost, levels := 0, 0, 0
	for seed := range uint64(150) {
		r := newDelve(seed, Delves()[seed%uint64(len(Delves()))].ID)
		luck := rand.New(rand.NewPCG(seed, 9))
		for turn := 0; r.Outcome == Ongoing; turn++ {
			if turn > 3000 {
				t.Fatalf("seed %d never ends: %+v", seed, r.Delve)
			}
			if !r.Between() {
				if n := len(r.Fight.Enemies); n == 0 || n > GridSize*GridSize {
					t.Fatalf("seed %d: a fight with %d enemies", seed, n)
				}
				r.winFight()
				continue
			}
			legal := r.delving()
			legal = slices.DeleteFunc(legal, func(c Command) bool { return r.Check(c) != nil })
			if len(legal) == 0 {
				t.Fatalf("seed %d is stuck in %s", seed, r.Delve.Phase)
			}
			c := legal[luck.IntN(len(legal))]
			if luck.IntN(12) == 0 && r.Check(Command{Kind: WalkOn}) == nil {
				c = Command{Kind: WalkOn}
			}
			before := r.Delve.everyCard()
			if _, err := r.Apply(c); err != nil {
				t.Fatal(err)
			}
			if after := r.Delve.everyCard(); c.Kind < WalkOn && !slices.Equal(before, after) {
				t.Fatalf("seed %d: %+v turned %v into %v", seed, c, before, after)
			}
			levels = max(levels, r.Delve.Level)
		}
		if r.Outcome == Won {
			won++
		} else {
			lost++
		}
	}
	if won == 0 || lost == 0 || levels < 3 {
		t.Errorf("not every ending came up: %d won, %d lost, reaching level %d", won, lost, levels)
	}
}

// What you're told is ahead is what happens, apart from the fights themselves.
// Looking doesn't change anything either.
func TestAheadIsRight(t *testing.T) {
	checked := 0
	for seed := range uint64(400) {
		r := newDelve(seed, Delves()[seed%uint64(len(Delves()))].ID)
		luck := rand.New(rand.NewPCG(seed, 5))
		for range 40 {
			legal := slices.DeleteFunc(r.delving(), func(c Command) bool { return c.Kind != PlaceCard || r.Check(c) != nil })
			if len(legal) == 0 {
				break
			}
			if _, err := r.Apply(legal[luck.IntN(len(legal))]); err != nil {
				t.Fatal(err)
			}
		}
		rolled := r.Delve.Rolled
		a := r.Ahead()
		if r.Delve.Rolled != rolled || r.Delve.Phase != Placing {
			t.Fatal("looking ahead changed something")
		}
		gold, health, threat, fights := r.Delve.Gold, r.Health, r.Attention, 0
		strains, items := countOf(Strain, r.Added), len(r.Pack)
		for r.Outcome == Ongoing && r.Delve.Round == 1 && r.Delve.next() < Places {
			c := Command{Kind: WalkOn}
			if r.Delve.Phase == Choosing {
				c = Command{Kind: PickCard}
			}
			if _, err := r.Apply(c); err != nil {
				t.Fatal(err)
			}
			if !r.Between() && r.Outcome == Ongoing {
				if got, want := (Clash{Enemies: r.Fight.Enemies}).Names(), a.Clashes[fights].Names(); got != want {
					t.Fatalf("seed %d: fought %s, not %s", seed, got, want)
				}
				fights++
				r.winFight()
			}
		}
		if r.Outcome != Ongoing || r.Delve.Phase == Choosing {
			continue
		}
		r.gather(r.Delve.Row)
		got := []int{r.Health - health, r.Attention - threat, countOf(Strain, r.Added) - strains, r.Delve.Gold - gold, len(r.Pack) - items, fights}
		want := []int{a.Health, a.Threat, a.Strain, a.Gold, a.Items, len(a.Clashes)}
		if !slices.Equal(got, want) {
			t.Fatalf("seed %d: health, threat, Strain, gold, items, and fights were %v, not %v", seed, got, want)
		}
		checked++
	}
	if checked < 200 {
		t.Errorf("only %d rows were checked", checked)
	}
}

// Beating the Keeper wins, however early it is.
func TestBeatingTheKeeper(t *testing.T) {
	for _, plan := range Delves() {
		r, _ := NewRun(1, RunSetup{Setup: Setup{Health: 50, Deck: StartingDeck(), Attention: 99}, Delve: &DelveStart{ID: plan.ID, Exact: true, Hand: []*DelveCard{{ID: "map", Level: 1}, {ID: "hound", Level: 1}}}})
		for r.Between() {
			if _, err := r.Apply(Command{Kind: WalkOn}); err != nil {
				t.Fatal(err)
			}
		}
		if !r.Delve.Door || len(r.Fight.Enemies) != 2 {
			t.Fatalf("%s: the Keeper should be here, with one more: %+v", plan.ID, r.Fight.Enemies)
		}
		r.winFight()
		if r.Outcome != Won {
			t.Errorf("%s: beating the Keeper gives %s", plan.ID, r.Outcome)
		}
	}
}

func TestEveryDelveCardHasText(t *testing.T) {
	for id := range loaded.delveCards {
		for level := 1; level <= TopLevel; level++ {
			if c := (&DelveCard{ID: id, Level: level}); c.Text() == "" {
				t.Errorf("%s says nothing", id)
			}
		}
	}
}
