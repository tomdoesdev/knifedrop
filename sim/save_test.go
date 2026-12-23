package sim

import (
	"encoding/json"
	"errors"
	"fmt"
	"math/rand/v2"
	"reflect"
	"strings"
	"testing"
)

func throughJSON(t *testing.T, s Save) Save {
	t.Helper()
	b, err := json.Marshal(s)
	if err != nil {
		t.Fatal(err)
	}
	var again Save
	if err := json.Unmarshal(b, &again); err != nil {
		t.Fatal(err)
	}
	return again
}

// stateOf is everything about a run you could see or that could matter later.
func stateOf(r *Run) string {
	f := r.Fight
	s := fmt.Sprint(r.Number, r.Outcome, r.Between(), r.Health, r.MaxHealth(), r.Added, r.Attention, r.IdolHere, r.NextAmbush(), r.Weight(), r.Made, r.Worn, r.Offer, r.won)
	for _, pile := range [][]Card{r.Pack, r.Belt, r.Baggage} {
		s += fmt.Sprintf(" %#v", pile)
	}
	for _, a := range r.Auras() {
		s += fmt.Sprint(" ", a.ID, a.Stacks, a.Left)
	}
	if r.Dungeon != nil {
		b, _ := json.Marshal(r.Dungeon)
		s += string(b)
	}
	if !r.Between() {
		s += fmt.Sprintf(" %d %d %d %v %#v %#v %#v %#v", f.Round, f.Block, f.Exertion, f.Enemies, f.Hand, f.Draw, f.Satchel, f.Bag)
	}
	return s
}

// Quitting at any moment and coming back has to leave you where the design
// says: at the start of the fight, or wherever you were resting. From there,
// the same choices have to lead to the same place.
func TestSavingAtEveryStep(t *testing.T) {
	const each = 15 // seeds, in parts that can run at once
	for part := range uint64(8) {
		t.Run(fmt.Sprint("in a row ", part), func(t *testing.T) { t.Parallel(); saveAtEveryStep(t, part*each, each, weakRun) })
	}
	for part := range uint64(4) {
		t.Run(fmt.Sprint("in a dungeon ", part), func(t *testing.T) { t.Parallel(); saveAtEveryStep(t, part*each, each, weakDungeon) })
	}
}

func saveAtEveryStep(t *testing.T, first, runs uint64, setUp func(int) RunSetup) {
	saved := map[bool]int{}
	for seed := first; seed < first+runs; seed++ {
		choose := rand.New(rand.NewPCG(seed, 3))
		setup := setUp(int(seed))
		setup.Satchel = append(setup.Satchel, "sight_draught")
		r, _ := NewRun(seed, setup)
		var since []Command // what you've done since the fight began
		for r.Outcome == Ongoing {
			s, err := r.Save()
			if err != nil {
				t.Fatal(err)
			}
			saved[s.Fighting]++
			again, _, err := throughJSON(t, s).Continue()
			if err != nil {
				t.Fatal(err)
			}
			for _, c := range since {
				if _, err := again.Apply(c); err != nil {
					t.Fatalf("seed %d: %+v worked before saving, but then: %v", seed, c, err)
				}
			}
			if got, want := stateOf(again), stateOf(r); got != want {
				t.Fatalf("seed %d, fight %d: after coming back\n%s\nwant\n%s", seed, r.Number, got, want)
			}
			c, fight := wander(r, choose, 400), r.Fight
			since = append(since, c)
			a, err := r.Apply(c)
			b, _ := again.Apply(c)
			if err != nil || !reflect.DeepEqual(a, b) {
				t.Fatalf("seed %d: %v then %v, %v", seed, a, b, err)
			}
			if r.Between() || r.Fight != fight {
				since = nil
			}
		}
		if _, err := r.Save(); !errors.Is(err, ErrNothingToSave) {
			t.Errorf("saving a finished run: %v", err)
		}
	}
	if saved[true] == 0 || saved[false] == 0 {
		t.Errorf("want saves in fights and between them: %v", saved)
	}
}

// Whatever happens next can't change a save you've already made.
func TestSavesShareNothing(t *testing.T) {
	longsword, _ := FindGear("longsword")
	savesShareNothing(t, weakRun(0))
	savesShareNothing(t, drawn(map[string]Thing{"p": {Items: []CardID{"potion", "ration"}}, "A": {Enemies: []Enemy{{ID: "ogre", Health: 1}}},
		"g": {Gear: &longsword}}, "<p.....+..gA#"))
}

func savesShareNothing(t *testing.T, setup RunSetup) {
	r, _ := NewRun(1, setup)
	if r.Dungeon != nil {
		r.Dungeon.Keeper = &Keeper{At: Point{X: 10}}
	}
	s, _ := r.Save()
	was, _ := json.Marshal(s)
	again, _, err := s.Continue()
	if err != nil {
		t.Fatal(err)
	}
	for _, run := range []*Run{r, again} {
		choose := rand.New(rand.NewPCG(1, 1))
		if run.Dungeon != nil { // picking things up changes the floor's own list
			mustRun(t, run, Command{Kind: Step, Dir: "e"})
			mustRun(t, run, Command{Kind: PickUp, Item: "potion"})
		}
		for range 60 {
			if run.Outcome == Ongoing {
				run.Apply(wander(run, choose, 400))
			}
		}
		for i := range run.Worn {
			run.Worn[i].Cards[0].ID = "daze"
		}
		if run.Dungeon != nil {
			for _, l := range run.Dungeon.Floors[0].Items {
				if l.Gear != nil {
					l.Gear.Cards[0].ID = "daze"
				}
			}
		}
	}
	if now, _ := json.Marshal(s); string(now) != string(was) {
		t.Errorf("the save changed from\n%s\nto\n%s", was, now)
	}
}

func TestSavesThatCannotWork(t *testing.T) {
	good := func() Save {
		r, _ := NewRun(1, weakRun(0))
		s, _ := r.Save()
		return throughJSON(t, s)
	}
	for want, spoil := range map[string]func(*Save){
		"this save is version 99":             func(s *Save) { s.Version = 99 },
		`needs a card called "spoon"`:         func(s *Save) { s.You.Pack[0].ID = "spoon" },
		`needs a card called "ladle"`:         func(s *Save) { s.You.Added = []Card{{ID: "ladle"}} },
		`needs gear called "trident"`:         func(s *Save) { s.You.Worn[0].ID = "trident" },
		`needs a card called "whisk"`:         func(s *Save) { s.Offer = []CardID{"whisk"} },
		`needs a card called "fork"`:          func(s *Save) { s.You.Worn[0].Cards[0].ID = "fork" },
		`needs an adventurer called "bob"`:    func(s *Save) { s.You.Adventurer = "bob" },
		`needs an enemy called "bat"`:         func(s *Save) { s.Fights[4][0].ID = "bat" },
		`needs an aura called "smug"`:         func(s *Save) { s.You.Lasting = []Lasting{{Aura: "smug"}} },
		"after fight 5 of 5":                  func(s *Save) { s.Fight = 5 },
		"after fight -1 of 5":                 func(s *Save) { s.Fight = -1 },
		"after fight 0 of 5":                  func(s *Save) { s.Fighting = false },
		"a Skeleton has steps 1 to 3, not 12": func(s *Save) { s.Fights[0][0].Step = 12 },
	} {
		s := good()
		spoil(&s)
		if _, _, err := s.Continue(); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("got %v, want it to mention %s", err, want)
		}
	}
	for want, spoil := range map[string]func(*Save){
		"on floor 9 of 3":             func(s *Save) { s.Dungeon.Depth = 8 },
		"on floor 1 of 0":             func(s *Save) { s.Dungeon.Floors = nil }, // from before floors
		"a broken map of the Wine":    func(s *Save) { s.Dungeon.Floors[0].Map[3] = "#" },
		"a broken map of the Vault":   func(s *Save) { s.Dungeon.Floors[2].Known = nil },
		"lying outside the":           func(s *Save) { s.Dungeon.Floors[0].Items[0].At.X = 99 },
		"doesn't match its fight":     func(s *Save) { s.Dungeon.Floors[0].Packs[0].Fight = 99 },
		"inside a wall of the":        func(s *Save) { s.Dungeon.At = Point{} },
		"in a fight, but nobody's":    func(s *Save) { s.Fighting = true },
		`needs a card called "spoon"`: func(s *Save) { s.Dungeon.Floors[1].Items[0].Card.ID = "spoon" },
	} {
		r, _ := NewRun(1, weakDungeon(0))
		saved, _ := r.Save()
		s := throughJSON(t, saved)
		spoil(&s)
		if _, _, err := s.Continue(); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("got %v, want it to mention %s", err, want)
		}
	}
	if _, err := SingleFight(skeletonFight(1)).Save(); !errors.Is(err, ErrSingleFight) {
		t.Errorf("saving a fight set up by hand: %v", err)
	}
}

func TestSavesKeepTheEnemiesYouSetUp(t *testing.T) {
	for step := 1; step <= 3; step++ {
		setup := weakRun(0)
		setup.Fights[0][0].Health = 7
		if err := setup.Fights[0][0].SetStep(step); err != nil {
			t.Fatal(err)
		}
		r, _ := NewRun(1, setup)
		s, _ := r.Save()
		again, _, err := throughJSON(t, s).Continue()
		if err != nil {
			t.Fatal(err)
		}
		if e := again.Fight.Enemies[0]; e.Health != 7 || e.step != step-1 {
			t.Errorf("got %+v, want 7 health, on step %d", e, step)
		}
	}
}
