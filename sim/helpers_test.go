package sim

import (
	"fmt"
	"maps"
	"math/rand/v2"
	"os"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
)

func TestMain(m *testing.M) {
	if err := Load(os.DirFS("../assets/content"), os.DirFS("../scenarios/content")); err != nil {
		panic(err)
	}
	m.Run()
}

// fightWith is an ordinary fight, with 50 health and the starting deck.
func fightWith(enemies ...Enemy) *Fight {
	f, _ := NewFight(1, Setup{Deck: StartingDeck(), Health: 50, MaxHealth: 50}, enemies)
	return f
}

func skeletonFight(seed uint64) *Fight {
	f, _ := NewFight(seed, Setup{Deck: StartingDeck(), Health: 50, MaxHealth: 50}, []Enemy{NewEnemy("debug_skeleton", 0)})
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

func someEnemies(n int) []Enemy { return lineUp(lineUps[n%len(lineUps)]) }

// made is some cards that aren't part of a fight yet.
func made(ids ...CardID) []Card { return (&Person{Made: 1000}).newCards(ids) }

// someTalents is a different way through a tree for every number, on top of what everyone
// starts with.
func someTalents(n int) []TalentID {
	p := &Person{}
	p.recall(BareHands)
	tree := take(&n, Trees())
	p.recall(take(&n, tree.Keystones))
	for range majorRoom {
		p.recall(take(&n, p.leadsTo(tree.ID)))
	}
	for i := range min(Minor.Room(), len(tree.Minors)) {
		p.recall(tree.Minors[(n+i*3)%len(tree.Minors)])
	}
	return p.Talents
}

// take uses up part of a number to choose something.
func take[T any](n *int, from []T) T {
	each := from[*n%len(from)]
	*n /= len(from)
	return each
}

func mustApply(t *testing.T, f *Fight, c Command) []Event {
	t.Helper()
	events, err := f.Apply(c)
	if err != nil {
		t.Fatalf("%+v: %v", c, err)
	}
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
	if err != nil {
		t.Fatalf("%+v: %v", c, err)
	}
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

// anyFight is a different fight for every seed.
func anyFight(seed uint64) *Fight {
	n := int(seed)
	f, _ := NewFight(seed, Setup{Adventurer: Adventurers()[n%2].ID, Health: StartingHealth, MaxHealth: StartingHealth,
		Talents: someTalents(n), Equipped: testGear}, someEnemies(n))
	return f
}

// anyRun is a different run for every number. Play it weakly, and it can be won at
// random, so every part of a run gets reached.
func anyRun(n int) RunSetup {
	who := Adventurers()[n%len(Adventurers())]
	return RunSetup{
		Setup: Setup{Adventurer: who.ID, Talents: someTalents(n * 7)[:1+n%5], Memories: n % 10, Keepsakes: n % 2,
			Health: StartingHealth, Threat: n % 60, Added: slices.Repeat([]CardID{Strain}, n%ExhaustedAt)},
		Delve: DelveStart{ID: Delves()[n%len(Delves())].ID},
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
// an empty place between them.
func twoFights(seed uint64, you Setup) *Run {
	skeletons := &DelveCard{ID: "skeletons", Level: 1}
	r, _ := NewRun(seed, RunSetup{Setup: you, Delve: DelveStart{ID: "crown", Exact: true, Row: []*DelveCard{skeletons, nil, skeletons}}})
	if _, err := r.Apply(Command{Kind: WalkOn}); err != nil {
		panic(err)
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

func loadText(text string) (*library, error) {
	return loadLibrary(fstest.MapFS{"test.lua": {Data: []byte(text)}})
}

// loadDebug is for a card that nothing in the text gives you.
func loadDebug(text string) (*library, error) {
	return loadLibrary(fstest.MapFS{}, fstest.MapFS{"test.lua": {Data: []byte(text)}})
}

// withContent adds some made-up content to the real thing, until the test ends.
func withContent(t *testing.T, text string) *library {
	t.Helper()
	lib, err := loadDebug(text)
	if err != nil {
		t.Fatal(err)
	}
	real := loaded
	t.Cleanup(func() { loaded = real })
	both := *real
	both.cards, both.enemies, both.auras, both.talents = maps.Clone(real.cards), maps.Clone(real.enemies), maps.Clone(real.auras), maps.Clone(real.talents)
	both.chains, both.trees = slices.Concat(real.chains, lib.chains), slices.Concat(real.trees, lib.trees)
	both.effects, both.adventurers = slices.Concat(real.effects, lib.effects), slices.Concat(real.adventurers, lib.adventurers)
	maps.Copy(both.cards, lib.cards)
	maps.Copy(both.enemies, lib.enemies)
	maps.Copy(both.auras, lib.auras)
	maps.Copy(both.talents, lib.talents)
	both.delveCards = maps.Clone(real.delveCards)
	maps.Copy(both.delveCards, lib.delveCards)
	loaded = &both
	return lib
}

// atCamp puts you at a camp on the map, with nowhere to go but down.
func (d *Delve) atCamp() {
	d.line([]StopID{"camp"})
	d.From, d.To, d.Phase = 1, 0, Routing
}
