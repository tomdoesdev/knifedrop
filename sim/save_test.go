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
	s := fmt.Sprint(r.Number, r.Outcome, r.Between(), r.Health, r.MaxHealth(), r.Added, r.Threat, r.Made, r.Trees, r.Talents, r.Memories, r.Experience, r.Keepsakes, r.Cards, r.Carried, string(delve))
	for _, a := range r.Auras() {
		s += fmt.Sprint(" ", a.ID, a.Stacks, a.Left)
	}
	if !r.Between() {
		s += fmt.Sprintf(" %d %d %d %v %#v %#v %#v", f.Round, f.Block, f.Exertion, f.Enemies, f.Hand, f.Draw, f.Belt)
	}
	return s
}

// Quitting at any moment and coming back has to leave you where the design
// says: at the start of the fight, or wherever you were in the board. From there,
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
		saveThroughout(t, seed, saved)
	}
	if saved[true] == 0 || saved[false] == 0 {
		t.Errorf("want saves in fights and between them: %v", saved)
	}
}

// saveThroughout plays a whole run, coming back to it before every command. It
// counts the saves in fights, and between them.
func saveThroughout(t *testing.T, seed uint64, saved map[bool]int) {
	t.Helper()
	choose, n := rand.New(rand.NewPCG(seed, 3)), int(seed)
	r, _ := NewRun(seed, anyRun(n))
	var since []Command // what you've done since the fight began
	for r.Outcome == Ongoing {
		s := mustSave(t, r)
		saved[s.Fighting]++
		again := comeBack(t, seed, s, since)
		if got, want := stateOf(again), stateOf(r); got != want {
			t.Fatalf("seed %d, fight %d: after coming back\n%s\nwant\n%s", seed, r.Number, got, want)
		}
		c, fight := r.anything(choose), r.Fight
		since = append(since, c)
		doBoth(t, seed, r, again, c)
		if r.Between() || r.Fight != fight {
			since = nil
		}
	}
	if _, err := r.Save(); !errors.Is(err, ErrNothingToSave) {
		t.Errorf("saving a finished run: %v", err)
	}
}

func mustSave(t *testing.T, r *Run) Save {
	t.Helper()
	s, err := r.Save()
	if err != nil {
		t.Fatal(err)
	}
	return s
}

// comeBack carries on from a save, and does everything since then again.
func comeBack(t *testing.T, seed uint64, s Save, since []Command) *Run {
	t.Helper()
	again, _, err := throughJSON(t, s).Continue()
	if err != nil {
		t.Fatal(err)
	}
	if s.Fighting {
		again.weaken(int(seed))
	}
	for _, c := range since {
		if _, err := again.Apply(c); err != nil {
			t.Fatalf("seed %d: %+v worked before saving, but then: %v", seed, c, err)
		}
	}
	return again
}

// doBoth makes sure a command does the same thing to two runs.
func doBoth(t *testing.T, seed uint64, r, again *Run, c Command) {
	t.Helper()
	a, err := r.applyWeakly(c, int(seed))
	b, _ := again.applyWeakly(c, int(seed))
	if err != nil || !reflect.DeepEqual(a, b) {
		t.Fatalf("seed %d: %v then %v, %v", seed, a, b, err)
	}
}

// changeEverything plays on, and then swaps what you know.
func changeEverything(t *testing.T, r *Run) {
	t.Helper()
	choose := rand.New(rand.NewPCG(1, 1))
	for n := 0; n < 200 && r.Outcome == Ongoing; n++ {
		if _, err := r.applyWeakly(r.anything(choose), 0); err != nil {
			t.Fatal(err)
		}
	}
	r.Trees[0], r.Talents[0], r.Cards[0].ID = "x", "x", "daze"
}

// Whatever happens next can't change a save you've already made.
func TestSavesShareNothing(t *testing.T) {
	r, _ := NewRun(1, anyRun(1))
	s, _ := r.Save()
	was, _ := json.Marshal(s)
	again, _, err := s.Continue()
	if err != nil {
		t.Fatal(err)
	}
	for _, run := range []*Run{r, again} {
		changeEverything(t, run)
	}
	if now, _ := json.Marshal(s); string(now) != string(was) {
		t.Errorf("the save changed from\n%s\nto\n%s", was, now)
	}
}

func TestSavesThatCannotWork(t *testing.T) {
	for want, spoil := range map[string]func(*Save){
		"no card in your hand":                    func(s *Save) { s.Delve.Hand[0] = nil },
		"no card in your deck":                    func(s *Save) { s.Delve.Deck[0] = nil },
		"no card on top of rats":                  func(s *Save) { s.Delve.Hand[0] = &DelveCard{ID: "rats", Level: 1, Tools: []*DelveCard{nil}} },
		"no card on top of skeletons":             func(s *Save) { s.Delve.Hand[0] = &DelveCard{ID: "skeletons", Level: 1, Pile: []*DelveCard{nil}} },
		"this save is version 99":                 func(s *Save) { s.Version = 99 },
		`needs a card called "ladle"`:             func(s *Save) { s.You.Added = []Card{{ID: "ladle"}} },
		`needs a card called "fork"`:              func(s *Save) { s.You.Cards[0].ID = "fork" },
		`needs a talent called "juggling"`:        func(s *Save) { s.You.Talents[0] = "juggling" },
		`needs a tree called "oak"`:               func(s *Save) { s.You.Trees = []TreeID{"oak"} },
		`needs a card called "whisk"`:             func(s *Save) { s.You.Carried = []Placed{{Card: "whisk"}} },
		`needs an adventurer called "bob"`:        func(s *Save) { s.You.Adventurer = "bob" },
		`needs an aura called "smug"`:             func(s *Save) { s.You.Lasting = []Lasting{{Aura: "smug"}} },
		"isn't in a dungeon":                      func(s *Save) { s.Delve = nil },
		`needs a dungeon called "attic"`:          func(s *Save) { s.Delve.ID = "attic" },
		"a broken map":                            func(s *Save) { s.Delve.From = 99 },
		"broken map":                              func(s *Save) { s.Delve.Stops[0].Paths = []int{99} },
		"can't put its board back":                func(s *Save) { s.Delve.Start.Row = nil },
		"a broken board":                          func(s *Save) { s.Delve.Row = nil },
		`needs a card called "sofa"`:              func(s *Save) { s.Delve.Hand[0].ID = "sofa" },
		"a broken rats":                           func(s *Save) { s.Delve.Hand[0] = &DelveCard{ID: "rats", Level: 9} },
		`needs something to ask for called "tea"`: func(s *Save) { s.Delve.Asks[0].ID = "tea" },
		"a floor that isn't asking":               func(s *Save) { s.Delve.Asks = s.Delve.Asks[:1] },
		"nothing to choose from":                  func(s *Save) { s.Delve.Phase = Choosing },
		`needs a card called "patio"`:             func(s *Save) { s.Delve.Found = []Found{{Cards: []CardID{"patio"}, Picks: 1}} },
		"a broken unknown memory":                 func(s *Save) { s.Delve.Found = []Found{{Cards: []CardID{"punch"}, Picks: 2}} },
		"in a fight, but nobody's there":          func(s *Save) { s.Fighting = true },
	} {
		r, _ := NewRun(1, anyRun(0))
		mustDo(t, r, Command{Kind: TakePath, Num: 1})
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
