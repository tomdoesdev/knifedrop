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
	delve, _ := json.Marshal(r.Delve)
	s := fmt.Sprint(r.Number, r.Outcome, r.Between(), r.Health, r.MaxHealth(), r.Added, r.Threat, r.Weight(), r.Made, r.Worn, r.Offer, r.won, string(delve))
	for _, pile := range [][]Card{r.Pack, r.Belt, r.Baggage} {
		s += fmt.Sprintf(" %#v", pile)
	}
	for _, a := range r.Auras() {
		s += fmt.Sprint(" ", a.ID, a.Stacks, a.Left)
	}
	if !r.Between() {
		s += fmt.Sprintf(" %d %d %d %v %#v %#v %#v", f.Round, f.Block, f.Exertion, f.Enemies, f.Hand, f.Draw, f.Bag)
	}
	return s
}

// Quitting at any moment and coming back has to leave you where the design
// says: at the start of the fight, or wherever you were in the row. From there,
// the same choices have to lead to the same place.
func TestSavingAtEveryStep(t *testing.T) {
	const each = 8 // seeds, in parts that can run at once
	for part := range uint64(8) {
		t.Run(fmt.Sprint(part), func(t *testing.T) { t.Parallel(); saveAtEveryStep(t, part*each, each) })
	}
}

func saveAtEveryStep(t *testing.T, first, runs uint64) {
	saved := map[bool]int{}
	for seed := first; seed < first+runs; seed++ {
		choose, n := rand.New(rand.NewPCG(seed, 3)), int(seed)
		r, _ := NewRun(seed, anyRun(n))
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
			if s.Fighting {
				again.weaken(n)
			}
			for _, c := range since {
				if _, err := again.Apply(c); err != nil {
					t.Fatalf("seed %d: %+v worked before saving, but then: %v", seed, c, err)
				}
			}
			if got, want := stateOf(again), stateOf(r); got != want {
				t.Fatalf("seed %d, fight %d: after coming back\n%s\nwant\n%s", seed, r.Number, got, want)
			}
			c, fight := r.anything(choose), r.Fight
			since = append(since, c)
			a, err := r.applyWeakly(c, n)
			b, _ := again.applyWeakly(c, n)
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
	r, _ := NewRun(1, anyRun(0))
	s, _ := r.Save()
	was, _ := json.Marshal(s)
	again, _, err := s.Continue()
	if err != nil {
		t.Fatal(err)
	}
	for _, run := range []*Run{r, again} {
		choose := rand.New(rand.NewPCG(1, 1))
		for range 200 {
			if run.Outcome == Ongoing {
				run.applyWeakly(run.anything(choose), 0)
			}
		}
		for i := range run.Worn {
			run.Worn[i].Cards[0].ID = "daze"
		}
	}
	if now, _ := json.Marshal(s); string(now) != string(was) {
		t.Errorf("the save changed from\n%s\nto\n%s", was, now)
	}
}

func TestSavesThatCannotWork(t *testing.T) {
	for want, spoil := range map[string]func(*Save){
		"this save is version 99":          func(s *Save) { s.Version = 99 },
		`needs a card called "spoon"`:      func(s *Save) { s.You.Pack[0].ID = "spoon" },
		`needs a card called "ladle"`:      func(s *Save) { s.You.Added = []Card{{ID: "ladle"}} },
		`needs gear called "trident"`:      func(s *Save) { s.You.Worn[0].ID = "trident" },
		`needs a card called "whisk"`:      func(s *Save) { s.Offer = []CardID{"whisk"} },
		`needs a card called "fork"`:       func(s *Save) { s.You.Worn[0].Cards[0].ID = "fork" },
		`needs an adventurer called "bob"`: func(s *Save) { s.You.Adventurer = "bob" },
		`needs an aura called "smug"`:      func(s *Save) { s.You.Lasting = []Lasting{{Aura: "smug"}} },
		"isn't in a dungeon":               func(s *Save) { s.Delve = nil },
		`needs a dungeon called "attic"`:   func(s *Save) { s.Delve.ID = "attic" },
		"a broken row":                     func(s *Save) { s.Delve.Row = nil },
		`needs a card called "sofa"`:       func(s *Save) { s.Delve.Hand[0].ID = "sofa" },
		"a broken rats":                    func(s *Save) { s.Delve.Hand[0] = &DelveCard{ID: "rats", Level: 9} },
		`needs a place called "patio"`:     func(s *Save) { s.Delve.Grounds[0] = "patio" },
		`needs an aura called "bashful"`:   func(s *Save) { s.Delve.Pending = []AuraID{"bashful"} },
		"in a fight, but nobody's there":   func(s *Save) { s.Fighting = true },
	} {
		r, _ := NewRun(1, anyRun(0))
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
