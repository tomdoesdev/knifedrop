package sim

import (
	"encoding/json"
	"errors"
	"fmt"
	"math/rand/v2"
	"reflect"
	"slices"
	"strings"
	"testing"

	"knifedrop/internal/check"
)

func throughJSON(t *testing.T, s Save) Save {
	t.Helper()
	b, err := json.Marshal(s)
	check.NoError(t, err)
	var again Save
	check.NoError(t, json.Unmarshal(b, &again))
	return again
}

// stateOf is everything about a run you could see or that could matter later.
func stateOf(r *Run) string {
	f := r.Fight
	delve, _ := json.Marshal(r.Delve)
	s := fmt.Sprint(r.Number, r.Outcome, r.Between(), r.Health, r.MaxHealth(), r.Added, r.Threat, r.Made, r.Class, r.Fragments, r.ImbueSlots, r.Memories, r.Cards, r.Spares, r.Worn, r.Carried, string(delve))
	for _, a := range r.Auras() {
		s += fmt.Sprint(" ", a.ID, a.Stacks, a.Left)
	}
	if !r.Between() {
		s += fmt.Sprintf(" %d %d %d %v %#v %#v %#v", f.Round, f.Block, f.Exertion, f.Enemies, f.Hand, f.Draw, f.Equipped)
		s += fmt.Sprintf(" %d %t %t %t %d %#v %#v %#v", f.KeptBlock, f.UsedItem, f.UsedAbility, f.AbilityUsed, f.AbilityLeft(), f.moved, f.Discard, f.Graveyard)
	}
	return s
}

// A save has no active Lua state. Replaying the same command against two
// debug drafts must run each draft's own hook, even if their IDs match.
func TestSaveRebindsContent(t *testing.T) {
	draft := func(heal int) *Catalog {
		return withContent(t, fmt.Sprintf(`aura { id = "debug_local", name = "Local", text = "Heal", ends = "run",
			on_play = function(game) game:heal(%d) end }`, heal))
	}
	first := draft(2)
	r := first.twoFights(1, Setup{
		Health: 20, MaxHealth: 50, Deck: slices.Repeat([]CardID{"debug_tap"}, 5),
		Lasting: []Lasting{ForTheRun("debug_local")},
	})
	mustDo(t, r, Command{Kind: PlayCard})
	s := mustSave(t, r)
	check.FatalIf(t, s.You.Catalog != nil || s.Delve.Catalog != nil, "save retained its source catalog")
	for heal, cat := range map[int]*Catalog{2: first, 7: draft(7)} {
		t.Run(fmt.Sprint(heal), func(t *testing.T) {
			t.Parallel()
			again, _, err := s.Continue(cat)
			check.NoError(t, err)
			check.FatalIf(t, again.Catalog != cat || again.Delve.Catalog != cat || again.Fight.Catalog != cat, "inconsistent catalog after resume")
			check.FatalIf(t, again.Health != 20+heal, "resumed with %d health, want %d", again.Health, 20+heal)
		})
	}
}

// Both sides of the save boundary own their commands, including edits
// entered through the builder's playtest controls.
func TestCombatReplayOwnsCommands(t *testing.T) {
	r := testCatalog().twoFights(1, Setup{Health: 50, MaxHealth: 50, Deck: testDeck()})
	change := &Cheat{Do: CheatHealth, To: 20}
	mustDo(t, r, Command{Kind: Cheating, Cheat: change})
	change.To = 9
	s := mustSave(t, r)
	check.FatalIf(t, comeBack(t, s).Health != 20, "client changed a recorded command")
	s.Actions[0].Cheat.To = 3
	check.FatalIf(t, comeBack(t, mustSave(t, r)).Health != 20, "save changed the live replay")
}

// Quitting at any moment and coming back has to leave you where the design
// says: in the same turn, or wherever you were in the board. From there,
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
	check.ErrorIf(t, saved[true] == 0 || saved[false] == 0, "want saves in fights and between them: %v", saved)
}

// saveThroughout plays a whole run, coming back to it before every command. It
// counts the saves in fights, and between them.
func saveThroughout(t *testing.T, seed uint64, saved map[bool]int) {
	t.Helper()
	choose, n := rand.New(rand.NewPCG(seed, 3)), int(seed)
	r, _ := testCatalog().NewRun(seed, anyRun(n))
	for r.Outcome == Ongoing {
		s := mustSave(t, r)
		saved[s.Fighting]++
		again := comeBack(t, s)
		if got, want := stateOf(again), stateOf(r); got != want {
			t.Fatalf("seed %d, fight %d: after coming back\n%s\nwant\n%s", seed, r.Number, got, want)
		}
		doBoth(t, seed, r, again, r.anything(choose))
	}
	if _, err := r.Save(); !errors.Is(err, ErrNothingToSave) {
		t.Errorf("saving a finished run: %v", err)
	}
}

func mustSave(t *testing.T, r *Run) Save {
	t.Helper()
	s, err := r.Save()
	check.NoError(t, err)
	return s
}

// comeBack uses only the saved data, including any combat moves.
func comeBack(t *testing.T, s Save) *Run {
	t.Helper()
	again, _, err := throughJSON(t, s).Continue(testCatalog())
	check.NoError(t, err)
	return again
}

// doBoth makes sure a command does the same thing to two runs.
func doBoth(t *testing.T, seed uint64, r, again *Run, c Command) {
	t.Helper()
	a, err := r.Apply(c)
	b, _ := again.Apply(c)
	check.FatalIf(t, err != nil || !reflect.DeepEqual(a, b), "seed %d: %v then %v, %v", seed, a, b, err)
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
	r.Cards[0].ID = "daze"
}

// Whatever happens next can't change a save you've already made.
func TestSavesShareNothing(t *testing.T) {
	cat := testCatalog()
	r, _ := cat.NewRun(1, anyRun(1))
	s, _ := r.Save()
	was, _ := json.Marshal(s)
	again, _, err := s.Continue(cat)
	check.NoError(t, err)
	for _, run := range []*Run{r, again} {
		changeEverything(t, run)
	}
	if now, _ := json.Marshal(s); string(now) != string(was) {
		t.Errorf("the save changed from\n%s\nto\n%s", was, now)
	}
}

func TestSavesThatCannotWork(t *testing.T) {
	cat := testCatalog()
	for want, spoil := range map[string]func(*Save){
		"no card in your hand":             func(s *Save) { s.Delve.Hand[0] = nil },
		"no card in your deck":             func(s *Save) { s.Delve.Deck[0] = nil },
		"invalid stair deck":               func(s *Save) { s.Delve.Deck[0].ID = "bone_king" },
		"retired placement board":          func(s *Save) { s.Delve.Stair = nil },
		"this save is version 20":          func(s *Save) { s.Version = 20 },
		"invalid saved loadout":            func(s *Save) { s.You.Worn = []int{s.You.Cards[0].Num, s.You.Cards[0].Num} },
		"invalid saved card copy":          func(s *Save) { s.You.Cards[0].Spent = 1 },
		"this save is version 99":          func(s *Save) { s.Version = 99 },
		`needs a card called "ladle"`:      func(s *Save) { s.You.Added = []Card{{ID: "ladle"}} },
		`needs a card called "fork"`:       func(s *Save) { s.You.Cards[0].ID = "fork" },
		`needs a class called "juggler"`:   func(s *Save) { s.You.Class = "juggler" },
		`needs a card called "whisk"`:      func(s *Save) { s.You.Carried = []Placed{{Card: "whisk"}} },
		`needs an adventurer called "bob"`: func(s *Save) { s.You.Adventurer = "bob" },
		`needs an aura called "smug"`:      func(s *Save) { s.You.Lasting = []Lasting{{Aura: "smug"}} },
		"isn't in a dungeon":               func(s *Save) { s.Delve = nil },
		`needs a dungeon called "attic"`:   func(s *Save) { s.Delve.ID = "attic" },
		"a broken map":                     func(s *Save) { s.Delve.From = 99 },
		"broken map":                       func(s *Save) { s.Delve.Stops[0].Paths = []int{99} },
		"empty stair fork":                 func(s *Save) { s.Delve.Stair.Links[0] = nil },
		"wrong number of stair cards":      func(s *Save) { s.Delve.Row = nil },
		`needs a card called "sofa"`:       func(s *Save) { s.Delve.Hand[0].ID = "sofa" },
		"a broken rats":                    func(s *Save) { s.Delve.Hand[0] = &DelveCard{ID: "rats", Level: 9} },
		"unreachable stair slot": func(s *Save) {
			for i := range s.Delve.Stair.Shape.Wide {
				s.Delve.Stair.Links[i] = []int{0}
				s.Delve.Row[i].ID = "rats"
			}
		},
		"invalid saved stair journey": func(s *Save) { s.Delve.Stair.Picks = []SlotPick{{Kind: SelectSlot, Place: 999}} },
		"nothing to choose from":      func(s *Save) { s.Delve.Phase = Choosing },
		`needs a card called "patio"`: func(s *Save) { s.Delve.Found = []Found{{Cards: []CardID{"patio"}, Picks: 1}} },
		"an invalid reward":           func(s *Save) { s.Delve.Found = []Found{{Cards: []CardID{"debug_hit"}, Picks: 2}} },
		"invalid saved stair":         func(s *Save) { s.Fighting = true },
	} {
		r, _ := cat.NewRun(1, anyRun(0))
		mustDo(t, r, Command{Kind: TakePath, Num: 1})
		saved, _ := r.Save()
		s := throughJSON(t, saved)
		spoil(&s)
		if _, _, err := s.Continue(cat); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("got %v, want it to mention %s", err, want)
		}
	}
	if _, err := SingleFight(cat.skeletonFight(1)).Save(); !errors.Is(err, ErrSingleFight) {
		t.Errorf("saving a fight set up by hand: %v", err)
	}
}

// A permanent and a temporary copy may share a name. Only the temporary
// copy belongs in the carryover pile, even if keep runs twice.
func TestKeepPreservesDistinctCopies(t *testing.T) {
	cat := testCatalog()
	f, _ := cat.NewFight(12, Setup{Health: 50, MaxHealth: 50, Deck: []CardID{"debug_well_rested"}, Added: []CardID{"debug_well_rested"}}, []Enemy{cat.NewEnemy("debug_target", 0)})
	f.finish(Won)
	if len(f.Added) != 1 || f.Added[0].Num == f.Cards[0].Num {
		t.Fatal(f.Added)
	}
	f.keep(f.Added[0].Num)
	check.NoError(t, f.Person.checkCopies())
}

// Old saves contain full commands for stair selections. The narrower
// format keeps their identity and replays only known, equivalent rules.
func TestSaveUpgrade(t *testing.T) {
	cat := testCatalog()
	r := cat.twoFights(1, Setup{Health: 50, Deck: testDeck()})
	mustDo(t, r, Command{Kind: EndTurn})
	old := mustSave(t, r)
	old.Version, old.Rules = 25, 0
	again, _, err := throughJSON(t, old).Continue(cat)
	check.NoError(t, err)
	check.FatalIf(t, stateOf(again) != stateOf(r), "old save replay changed the fight")
	current := mustSave(t, again)
	check.FatalIf(t, current.Version != SaveVersion || current.Rules != RulesVersion, "resaving did not update both revisions")
	shipped := &Catalog{version: "b3987e0b988f"}
	check.FatalIf(t, !shipped.Replays("41fd0d07d5e2") || shipped.Replays("other"), "wrong compiled-modifier migration")
	current.Rules++
	_, _, err = current.Continue(cat)
	check.FatalIf(t, err == nil || !strings.Contains(err.Error(), "rules"), "accepted incompatible rules")
}

// The recorder sees only accepted moves. Giving control back to the
// caller must not let an edited draft change an already validated action.
func TestRecordBeforeCommit(t *testing.T) {
	r := testCatalog().twoFights(1, Setup{Health: 50, Deck: testDeck()})
	bad := errors.New("write failed")
	record := func() error { return bad }
	_, err := r.ApplyRecording(Command{Kind: EndTurn, Num: 42}, record)
	check.FatalIf(t, err == nil || err == bad, "recorded an invalid command")
	c := Command{Kind: Cheating, Cheat: &Cheat{Do: CheatHealth, To: 20}}
	_, err = r.ApplyRecording(c, record)
	check.FatalIf(t, err != bad || r.Health != 50 || len(r.actions) != 0, "committed a move after recording failed")
	_, err = r.ApplyRecording(c, func() error { c.Cheat.To = 9; return nil })
	check.NoError(t, err)
	check.FatalIf(t, r.Health != 20 || comeBack(t, mustSave(t, r)).Health != 20, "applied a mutated command")
}

// Invalid modifiers must fail before any state, hook or recording changes.
func TestCommandsRejectStrayFields(t *testing.T) {
	r := testCatalog().twoFights(1, Setup{Health: 50, Deck: testDeck()})
	before := stateOf(r)
	for _, c := range []Command{
		{Kind: EndTurn, Target: 1}, {Kind: EndTurn, Fragment: "extra"},
		{Kind: PlayCard, Discard: []int{1}}, {Kind: PlayCard, Find: []CardID{"debug_tap"}},
		{Kind: Activate, Cheat: &Cheat{}}, {Kind: Shift, Give: []CardID{"debug_tap"}},
		{Kind: UseAbility, Index: 1}, {Kind: Cheating, Num: 1},
	} {
		_, err := r.Apply(c)
		check.FatalIf(t, err != errArguments, "malformed command %+v returned %v", c, err)
	}
	check.FatalIf(t, before != stateOf(r) || len(mustSave(t, r).Actions) != 0, "invalid command changed play")
}
