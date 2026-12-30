package sim

import (
	"fmt"
	"math/rand/v2"
	"os"
	"slices"
	"strings"
	"sync"
	"testing"
	"testing/fstest"

	"knifedrop/internal/check"
)

// Large seeded test suites share read-only fixtures. Tests that add or edit
// definitions compile their own copy with withContent.
var testCatalog = sync.OnceValue(func() *Catalog {
	cat, err := Compile(os.DirFS("../assets/content"), os.DirFS("../scenarios/content"))
	if err != nil {
		panic(err)
	}
	return cat
})

// fightWith is an ordinary fight, with 50 health and the starting deck.
func (cat *Catalog) fightWith(enemies ...Enemy) *Fight {
	f, _ := cat.NewFight(1, Setup{Deck: testDeck(), Health: 50, MaxHealth: 50}, enemies)
	return f
}

func (cat *Catalog) skeletonFight(seed uint64) *Fight {
	f, _ := cat.NewFight(seed, Setup{Deck: testDeck(), Health: 50, MaxHealth: 50}, []Enemy{cat.NewEnemy("debug_skeleton", 0)})
	return f
}

// lineUps are all kinds of enemies together, including the ones nothing in the board
// brings.
var lineUps = [][]EnemyID{
	{"debug_skeleton", "debug_archer"},
	{"debug_skeleton", "debug_cutthroat", "debug_archer"},
	{"debug_skeleton", "debug_skeleton", "debug_cutthroat"},
	{"debug_skeleton", "debug_skeleton", "debug_archer", "debug_cutthroat"},
	{"debug_ogre", "debug_skeleton", "debug_cutthroat", "debug_archer"},
	{"debug_ghoul", "debug_skeleton", "debug_cutthroat", "debug_drummer"},
	{"debug_ghoul", "debug_stalker", "debug_skeleton", "debug_gravedigger", "debug_archer"},
	{"debug_ogre", "debug_ghoul", "debug_drummer", "debug_archer"},
}

func someEnemies(n int) []Enemy { return lineUp(testCatalog(), lineUps[n%len(lineUps)]) }

// made is some cards that aren't part of a fight yet.
func made(ids ...CardID) []Card { return (&Person{Made: 1000}).newCards(ids) }

// testDeck is a deck that nothing in the game can change.
func testDeck() []CardID { return ClassID("debug_first").Kind(testCatalog()).Deck }

// always is the auras for testing with, each of which could be true of you for a whole run.
var always = []AuraID{
	"debug_striker", "debug_never_still", "debug_untouchable", "debug_combination", "debug_keep_going", "debug_whos_next", "debug_knockout",
	"debug_monk", "debug_toe_to_toe", "debug_worked_up", "debug_second_wind", "debug_patience", "debug_bad_habits", "debug_all_in",
	"debug_pain_is_fuel", "debug_tireless", "debug_avalanche", "debug_titan", "debug_warmed_up", "debug_grudge", "debug_stubborn",
	"debug_shake_it_off", "debug_openings", "debug_follow_through", "debug_pile_up", "debug_cover_up", "debug_chain", "debug_gathering_storm",
	"debug_eye_of_the_storm", "debug_endless_storm", "debug_thunderhead", "debug_shifting_ground", "debug_rooted", "debug_grounded", "debug_circle",
}

// someAuras is 5 of those, and they're different for every number.
func someAuras(n int) []Lasting {
	var all []Lasting
	for i := range 5 {
		all = append(all, ForTheRun(always[(n+i*i*3)%len(always)]))
	}
	return all
}

// someCards is a deck with some of everything, and it's different for every number too.
func someCards(n int) []CardID {
	extra := []CardID{"debug_chain_hit", "debug_three_hits", "debug_blind", "debug_weave", "debug_stand", "debug_strike", "debug_big_block", "debug_push_hit", "debug_well_rested"}
	deck := slices.Clone(testDeck())
	for i := range 4 {
		deck = append(deck, extra[(n+i*3)%len(extra)])
	}
	return deck
}

func mustApply(t *testing.T, f *Fight, c Command) []Event {
	t.Helper()
	events, err := f.Apply(c)
	check.FatalIf(t, err != nil, "%+v: %v", c, err)
	return events
}

// pass ends your turn.
func (f *Fight) pass(t *testing.T) []Event {
	t.Helper()
	return mustApply(t, f, Command{Kind: EndTurn})
}

// mustDo is mustApply for a whole run.
func mustDo(t *testing.T, r *Run, c Command) []Event {
	t.Helper()
	events, err := r.Apply(c)
	check.FatalIf(t, err != nil, "%+v: %v", c, err)
	return events
}

// says is whether something went wrong in the way you wanted. Wanting nothing
// means that it shouldn't have.
func says(wrong any, want string) bool {
	if want == "" || wrong == nil {
		return want == "" && wrong == nil
	}
	return strings.Contains(fmt.Sprint(wrong), want)
}

var testGear = []CardID{"debug_hook", "debug_shield", "debug_boots"}

// whoTires is people who use exertion, and not dice.
var whoTires = []AdventurerID{"debug_marta", "debug_pip"}

// anyFight is a different fight for every seed.
func anyFight(seed uint64) *Fight {
	cat := testCatalog()
	n := int(seed)
	f, _ := cat.NewFight(seed, Setup{Adventurer: whoTires[n%2], Health: StartingHealth, MaxHealth: StartingHealth,
		Deck: someCards(n), Lasting: someAuras(n), Equipped: testGear}, someEnemies(n))
	return f
}

// anyRun is a different run for every number. Play it weakly, and it can be won at
// random, so every part of a run gets reached.
func anyRun(n int) RunSetup {
	cat := testCatalog()
	who := cat.adventurers[n%len(cat.adventurers)]
	health := StartingHealth
	if n%3 == 0 { // enough to get to the end
		health *= 6
	}
	return RunSetup{
		Setup: Setup{Adventurer: who.ID, Class: who.Class, Deck: someCards(n), Lasting: someAuras(n * 7)[:n%5], Memories: n % 10,
			Health: health, MaxHealth: health, Threat: n % 60, Added: slices.Repeat([]CardID{"debug_well_rested"}, n%3)},
		Delve: DelveStart{ID: cat.delves[n%len(cat.delves)].ID},
	}
}

// applyWeakly is Apply, but nobody you meet has much health.
func (r *Run) applyWeakly(c Command, n int) ([]Event, error) {
	was := r.Fight
	events, err := r.Apply(c)
	if r.Fight != was {
		r.weaken(n)
	}
	return events, err
}

func (r *Run) weaken(n int) {
	for i := range r.Fight.Enemies {
		r.Fight.Enemies[i].Health = 1 + n%5
	}
}

// anything is something you could do now. It doesn't dither over the board for long.
func (r *Run) anything(luck *rand.Rand) Command {
	if walk := (Command{Kind: WalkOn}); luck.IntN(8) == 0 && r.Check(walk) == nil {
		return walk
	}
	return pickOne(luck, r.Legal())
}

// twoFights is a run at the start of the first of two fights with Skeletons, with
// a rest between them.
func (cat *Catalog) twoFights(seed uint64, you Setup) *Run {
	skeletons := &DelveCard{ID: "debug_pack", Level: 1, Band: []EnemyID{"debug_skeleton", "debug_skeleton"}}
	r, _ := cat.NewRun(seed, RunSetup{Setup: you, Delve: DelveStart{ID: "debug_dungeon", Exact: true, Shape: Board{1, 3}, Row: []*DelveCard{skeletons, placed("debug_passage"), skeletons}, Links: [][]int{{0}, {0}}}})
	for _, cmd := range []Command{{Kind: SelectSlot, Place: 1}, {Kind: SelectSlot, Place: 2}, {Kind: SelectSlot, Place: 3}, {Kind: CommitLine}} {
		if _, err := r.Apply(cmd); err != nil {
			panic(err)
		}
	}
	return r
}

// winFight skips the rest of a fight, so tests can get on with the board.
func (r *Run) winFight() []Event {
	r.Fight.Enemies = nil
	r.Fight.settle()
	r.catchUp()
	return r.takeEvents()
}

func loadText(text string) (*Catalog, error) {
	return loadLibrary(fstest.MapFS{"test.lua": {Data: []byte(text)}})
}

// loadDebug is for a card that nothing in the text gives you.
func loadDebug(text string) (*Catalog, error) {
	return loadLibrary(fstest.MapFS{}, fstest.MapFS{"test.lua": {Data: []byte(text)}})
}

// Compile fixtures with the actual project so cross-references and Lua
// callbacks see exactly the same definitions as the fight.
func withContent(t testing.TB, text string) *Catalog {
	t.Helper()
	cat, err := Compile(os.DirFS("../assets/content"), os.DirFS("../scenarios/content"), fstest.MapFS{"test.lua": {Data: []byte(text)}})
	check.NoError(t, err)
	return cat
}

// atCamp puts you at a camp, wherever you were.
func atCamp(t *testing.T, r *Run) {
	t.Helper()
	mustDo(t, r, Command{Kind: Cheating, Cheat: &Cheat{Do: CheatMeet, ID: "debug_camp"}})
}

// sleepHere is what to do there. It's the first offer at a debug_camp.
var sleepHere = Command{Kind: TakeOffer}

// Put hypothetical cards in a real hand so fixtures exercise the public
// prediction path, including validation and all post-play reactions.
func (f *Fight) forecastLosses(card Card, target Rank) map[Rank]int {
	c := Command{Kind: PlayCard, Num: card.Num, Target: target}
	if i := slices.Index(f.Equipped, card); i >= 0 {
		c.Kind = Activate
	} else if !slices.Contains(f.Hand, card) {
		f = f.Copy(0)
		card.Num = f.Made + 1
		c.Num = card.Num
		f.Hand = append(f.Hand, card)
	}
	p, _ := f.Predict(c) // an invalid play predicts no damage
	return p.Losses
}
