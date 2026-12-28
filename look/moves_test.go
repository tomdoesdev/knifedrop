package look_test

import (
	"strings"
	"testing"
	"testing/fstest"

	"knifedrop/look"
	"knifedrop/sim"
)

func TestMovesAreForCardsThatExist(t *testing.T) {
	for _, id := range load(t).MovingCards() {
		if !sim.CardID(id).Known() {
			t.Errorf("there's no card called %q", id)
		}
	}
}

// Whoever's first in a Keeper's fight is the Keeper.
func TestEveryKeeperGetsAnUberFinisher(t *testing.T) {
	l := load(t)
	for _, card := range sim.DelveCards() {
		if card.Kind != sim.KeeperCard {
			continue
		}
		if keeper := string(card.KeeperTeam[0]); !worthy(l, keeper) {
			t.Errorf("%s isn't in assets/look/moves/ubers.lua", keeper)
		}
	}
}

func worthy(l *look.Look, enemy string) bool {
	_, ok := l.Uber(enemy)
	return ok
}

func TestSwingsTakeTurns(t *testing.T) {
	l, err := loadMoves(jab + strings.ReplaceAll(jab, `"jab"`, `"cross"`) + strings.ReplaceAll(jab, `"jab"`, `"hook"`) +
		`moves { cards = { "a" }, swings = { "jab", "cross", "hook" } }`)
	if err != nil {
		t.Fatal(err)
	}
	m, ok := l.Moves("a")
	if !ok || len(m.Swings) != 3 {
		t.Fatalf("it should have three swings, and not %q", m.Swings)
	}
	if m.Swing(0) == m.Swing(1) || m.Swing(3) != m.Swing(0) {
		t.Errorf("they should be different, and then start again: %q", m.Swings)
	}
}

const jab = `clip { id = "jab", steps = { { "out", 50, "hit" } } }
`

func loadMoves(text string) (*look.Look, error) {
	file := func(s string) *fstest.MapFile { return &fstest.MapFile{Data: []byte(s)} }
	return look.Load(fstest.MapFS{"look.json": file("{}"), "people/foe.json": file("{}"), "moves/new.lua": file(text)})
}

// The last kill in a fight only says what's different about it.
func TestTheLastShotStartsFromTheOthers(t *testing.T) {
	l, err := loadMoves(jab + `finisher { id = "end", zoom = 1.2, speed = .5, last = { zoom = 1.5 } }
moves { cards = { "a" }, swings = { "jab" }, finisher = "end" }`)
	if err != nil {
		t.Fatal(err)
	}
	f, ok := l.Finisher("a", "jab")
	if !ok || f.Each.Zoom != 1.2 || f.Last.Zoom != 1.5 || f.Last.Speed != .5 {
		t.Errorf("got %+v, %v", f, ok)
	}
	if _, ok := l.Finisher("b", "jab"); ok {
		t.Error("nothing gave the other card a finisher")
	}
}

func TestAnEscapeNeedsEveryPart(t *testing.T) {
	if _, err := loadMoves(`escape { arrives = 1, unlocks = 1, opens = 1, waits = 1, lingers = 1 }`); err == nil {
		t.Error("you'd never get to the gate without a speed")
	}
}

func TestMistakesInMovesSayWhere(t *testing.T) {
	for text, want := range map[string]string{
		`clip { id = "jab", stesp = {} }`: "new.lua:1",
		jab + jab:                         `two of "jab"`,
		`clip { id = "jab" }`:             "needs some steps",
		`moves { cards = { "a" }, swings = { "jab" } }`:             `a clip called "jab"`,
		jab + `moves { cards = { "a" } }`:                           "needs some swings",
		`clip { id = "a", finisher = "b", steps = { { "c", 1 } } }`: `a finisher called "b"`,
		`finisher { id = "a", speed = 0 }`:                          "speed has to be more than 0",
		`finisher { id = "a", last = { zoom = .5 } }`:               "zoom has to be at least 1",
	} {
		if _, err := loadMoves(text); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s\nshould say %q, and not %v", text, want, err)
		}
	}
}
