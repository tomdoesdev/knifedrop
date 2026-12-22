package sim

import (
	"maps"
	"os"
	"runtime/debug"
	"slices"
	"testing"
	"testing/fstest"
)

// Exploring makes lots of short-lived lists. Collecting them less often is many
// times faster, and still only takes about a hundred megabytes.
func TestMain(m *testing.M) {
	debug.SetGCPercent(2000)
	os.Exit(m.Run())
}

// fightWith is an ordinary fight, with 50 health and the starting deck.
func fightWith(enemies ...Enemy) *Fight {
	f, _ := NewFight(1, Setup{Deck: StartingDeck(), Health: 50, MaxHealth: 50}, enemies)
	return f
}

func skeletonFight(seed uint64) *Fight {
	f, _ := NewFight(seed, Setup{Deck: StartingDeck(), Health: 50, MaxHealth: 50}, []Enemy{NewEnemy("skeleton", Square{})})
	return f
}

// made is some cards that aren't part of a fight yet.
func made(ids ...CardID) []Card { return (&Person{Made: 1000}).newCards(ids) }

func mustApply(t *testing.T, f *Fight, c Command) []Event {
	t.Helper()
	events, err := f.Apply(c)
	if err != nil {
		t.Fatalf("%+v: %v", c, err)
	}
	return events
}

func loadText(text string) (*library, error) {
	return loadLibrary(fstest.MapFS{"test.lua": {Data: []byte(text)}})
}

// withContent adds some made-up content to the real thing, until the test ends.
func withContent(t *testing.T, text string) *library {
	t.Helper()
	lib, err := loadText(text)
	if err != nil {
		t.Fatal(err)
	}
	real := loaded
	t.Cleanup(func() { loaded = real })
	both := content{
		cards: maps.Clone(real.cards), enemies: maps.Clone(real.enemies), auras: maps.Clone(real.auras), gear: slices.Clone(real.gear),
		effects: slices.Concat(real.effects, lib.effects), adventurers: slices.Concat(real.adventurers, lib.adventurers),
		dungeons: slices.Concat(real.dungeons, lib.dungeons),
	}
	maps.Copy(both.cards, lib.cards)
	maps.Copy(both.enemies, lib.enemies)
	maps.Copy(both.auras, lib.auras)
	loaded = &both
	return lib
}
