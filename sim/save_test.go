package sim

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"math/rand/v2"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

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
		s += fmt.Sprint(" ", f.Dice, f.Kept, f.Borrowed, f.repaying, f.OwnDice, f.lent, f.onCards, f.passing, f.awaiting)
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
	mustDo(t, r, Command{Kind: PlayCard, Num: r.Fight.Hand[0].Num})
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
	const journey = "invalid saved stack journey"
	for _, tc := range []struct {
		want  string
		spoil func(*Save)
	}{
		{"this save is version 20", func(s *Save) { s.Version = 20 }},
		{"this save is version 99", func(s *Save) { s.Version = 99 }},
		{"recording version", func(s *Save) { s.Rules-- }},
		{"changed since recording", func(s *Save) { s.Fighting, s.Content = true, "another build" }},
		{"outside a fight", func(s *Save) { s.Actions = []Command{{Kind: EndTurn}} }},
		{"invalid saved loadout", func(s *Save) { s.You.Worn = []int{s.You.Cards[0].Num, s.You.Cards[0].Num} }},
		{"invalid saved card copy", func(s *Save) { s.You.Cards[0].Spent = 1 }},
		{`needs a card called "ladle"`, func(s *Save) { s.You.Added = []Card{{ID: "ladle"}} }},
		{`needs a card called "fork"`, func(s *Save) { s.You.Cards[0].ID = "fork" }},
		{`needs a class called "juggler"`, func(s *Save) { s.You.Class = "juggler" }},
		{`needs a card called "whisk"`, func(s *Save) { s.You.Carried = []Placed{{Card: "whisk"}} }},
		{`needs an adventurer called "bob"`, func(s *Save) { s.You.Adventurer = "bob" }},
		{`needs an aura called "smug"`, func(s *Save) { s.You.Lasting = []Lasting{{Aura: "smug"}} }},
		{"isn't in a dungeon", func(s *Save) { s.Delve = nil }},
		{`needs a dungeon called "attic"`, func(s *Save) { s.Delve.ID = "attic" }},
		{`needs a card called "sofa"`, func(s *Save) { s.Delve.Stacks.Piles[0][0].ID = "sofa" }},
		{`needs a card called "patio"`, func(s *Save) {
			s.Delve.Phase, s.Delve.Resume, s.Delve.Found = Choosing, Browsing, []Found{{Cards: []CardID{"patio"}, Picks: 1}}
		}},
		{"an invalid reward", func(s *Save) {
			s.Delve.Phase, s.Delve.Resume, s.Delve.Found = Choosing, Browsing, []Found{{Cards: []CardID{"debug_hit"}, Picks: 2}}
		}},
		{"no card in stacks", func(s *Save) { s.Delve.Stacks.Piles[0][0] = nil }},
		{"a broken debug_pack", func(s *Save) { s.Delve.Stacks.Piles[0][0].Level = 9 }},
		{journey, func(s *Save) { s.Delve.Stacks = nil }},
		{journey, func(s *Save) { s.Delve.Level = 99 }},
		{journey, func(s *Save) { s.Delve.Phase = Choosing }}, // with nothing to choose from
		{journey, func(s *Save) { s.Delve.Phase = "stairs" }},
		{journey, func(s *Save) { s.Delve.Resume = Browsing }},
		{journey, func(s *Save) { s.Delve.Door = true }},
		{journey, func(s *Save) { s.Fighting = true }}, // without the fight
		{journey, func(s *Save) { s.You.Threat = 101 }},
		{journey, func(s *Save) { s.Delve.Stacks.Piles[0][0].ID = "debug_boss" }},
		{journey, func(s *Save) { s.Delve.Notices = []*DelveCard{{ID: "debug_market", Num: 1, Level: 1}} }},
	} {
		setup := anyRun(0)
		setup.Delve = DelveStart{ID: "debug_dungeon", Piles: [3][]*DelveCard{{placed("debug_pack"), placed("debug_market")}}}
		r, _ := cat.NewRun(1, setup)
		s := throughJSON(t, mustSave(t, r))
		tc.spoil(&s)
		if _, _, err := s.Continue(cat); err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("got %v, want it to mention %s", err, tc.want)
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
		{Kind: PlayCard, Discard: []int{1}}, {Kind: PlayCard, Find: []int{1}},
		{Kind: Activate, Cheat: &Cheat{}}, {Kind: Shift, Give: []CardID{"debug_tap"}},
		{Kind: UseAbility, Offer: 1}, {Kind: EndTurn, Dice: []int{1}}, {Kind: Borrow, Num: 1}, {Kind: Cheating, Num: 1},
	} {
		_, err := r.Apply(c)
		check.FatalIf(t, err != errArguments, "malformed command %+v returned %v", c, err)
	}
	check.FatalIf(t, before != stateOf(r) || len(mustSave(t, r).Actions) != 0, "invalid command changed play")
}

// A prototype is something you play for a while, so a fight can't carry on once its rules are different. A draft in the
// builder can, because it's only being tried out.
func TestPrototypeRulesCountTowardsTheVersion(t *testing.T) {
	version := func(compile func(fs.FS, fs.FS) (*Catalog, error), block int) string {
		text := fmt.Sprintf(`enchantment { id = "debug_local", name = "Local", text = "Block", on_die_rolled = { block(%d) } }`, block)
		cat, err := compile(os.DirFS("../assets/content"), fstest.MapFS{"local.lua": {Data: []byte(text)}})
		check.NoError(t, err)
		return cat.Version()
	}
	draft := func(files, extra fs.FS) (*Catalog, error) { return Compile(files, extra) }
	first, again := version(CompilePrototype, 1), version(CompilePrototype, 1)
	check.ErrorIf(t, first != again, "the same prototype has two versions")
	check.ErrorIf(t, first == version(CompilePrototype, 2), "a prototype changed, and its version didn't")
	check.ErrorIf(t, version(draft, 1) != version(draft, 2), "a draft changed the game's version")
}
