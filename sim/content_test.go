package sim

import (
	"strings"
	"testing"
	"testing/fstest"
)

const onGear = `gear { id = "g", name = "G", slot = "weapon", cards = { "x" } } `

func loadText(text string) (*library, error) {
	return loadLibrary(fstest.MapFS{"test.lua": {Data: []byte(text)}})
}

func TestContentMistakes(t *testing.T) {
	card := func(fields string) string { return onGear + "\ncard { id = \"x\", name = \"X\", " + fields + " }" }
	item := func(fields string) string { return "\nitem { id = \"x\", name = \"X\", " + fields + " }" }
	for _, test := range []struct{ name, text, want string }{
		{"spelling", card(`cost = 1, damge = 6`), `test.lua:2: card "x": damge isn't something this can have`},
		{"broken Lua", "card {", "test.lua"},
		{"no id", `card { name = "X", cost = 1, damage = 1 }`, "needs id"},
		{"no name", `card { id = "x", cost = 1, damage = 1 }`, "needs name"},
		{"no cost", card(`damage = 6`), "needs cost"},
		{"words for a number", card(`cost = 1, damage = "6"`), "damage should be a number, not a string"},
		{"part of a number", card(`cost = 1, damage = 1.5`), "damage should be a whole number"},
		{"less than nothing", card(`cost = 1, damage = -1`), "damage should be a whole number, 1 or more"},
		{"spelling something it needs", card(`cots = 1, damage = 1`), "cots isn't something this can have"},
		{"no effect", card(`cost = 1`), "does nothing"},
		{"a row of nothing", card(`cost = 1, block = 1, row = true`), "row needs damage"},
		{"reaching for nothing", card(`cost = 1, block = 1, long_reach = true`), "long_reach needs something to aim at"},
		{"text that could be wrong", card(`cost = 1, damage = 6, text = "7 damage"`), "doesn't need text"},
		{"a script without text", card(`cost = 1, play = function() end`), "needs text"},
		{"negative without text", card(`negative = true`), "needs text"},
		{"playing a negative card", card(`negative = true, text = "bad", damage = 1`), "damage isn't something"},
		{"two of a card", card(`cost = 1, damage = 1`) + item(`heal = 1`), "there are two of these"},
		{"two of a piece of gear", onGear + onGear, "there are two of these"},
		{"a card on no gear", `card { id = "x", name = "X", cost = 1, damage = 1 }`, `card "x" isn't on any gear`},
		{"gear with a missing card", onGear, `test.lua:1: gear "g": there's no card called "x"`},
		{"gear with an item", onGear + item(`heal = 1`), `"x" is an item, not a card`},
		{"gear with no cards", `gear { id = "g", name = "G", slot = "weapon", cards = {} }`, "cards is empty"},
		{"a missing slot", `gear { id = "g", name = "G", slot = "hat", cards = { "x" } }`, `there's no slot called "hat"`},
		{"one card in two slots", card(`cost = 1, damage = 1`) + ` gear { id = "h", name = "H", slot = "charm", cards = { "x" } }`, "already a card for the weapon slot"},
		{"a weightless item", item(`heal = 1, weight = 0`), "weight should be a whole number, 1 or more"},
		{"applying nothing", item(`applies_to = { "weapon" }, text = "?"`), "needs attack_bonus or on_block"},
		{"a missing variable", card(`cost = 1, damage = lots`), `there's nothing called "lots"`},
		{"a global", "lots = 1", `"lots" needs to be local`},
		{"files", `io.open("x")`, `there's nothing called "io"`},
		{"random numbers", `math.random()`, `there's nothing called "math"`},
		{"counting", "local n = 0" + item(`text = "?", play = function(game) n = n + 1 end`), "can't change a variable from outside it"},
		{"counting in a helper", "local n = 0 local function count() n = n + 1 end" + item(`text = "?", play = function(game) count() end`), "can't change a variable"},
		{"counting in a function inside", "local n = 0" + item(`text = "?", play = function(game) local function count() n = n + 1 end count() end`), "can't change a variable"},
		{"counting in a table", "local t = {}" + item(`text = "?", play = function(game) t.n = 1 end`), `can't use the table "t"`},
	} {
		t.Run(test.name, func(t *testing.T) {
			if _, err := loadText(test.text); err == nil || !strings.Contains(err.Error(), test.want) {
				t.Errorf("got %v, want it to mention %s", err, test.want)
			}
		})
	}
}

func TestTextComesFromTheNumbers(t *testing.T) {
	for fields, want := range map[string]string{
		`damage = 6`:                                 "6 damage to any enemy",
		`damage = 6, row = true, push = true`:        "6 damage to a row, push back a row",
		`block = 2, heal = 3, recover = 4, draw = 1`: "2 block, heal 3, lower your exertion by 4, draw a card",
		`draw = 2, reusable = true`:                  "draw 2 cards, reusable",
	} {
		lib, err := loadText(`item { id = "x", name = "X", ` + fields + ` }`)
		if err != nil {
			t.Error(err)
		} else if got := lib.cards["x"].Text; got != want {
			t.Errorf("%s: got %q, want %q", fields, got, want)
		}
	}
}

// useScript runs a script on a hurt adventurer facing a Skeleton with an Archer
// behind it, and gives back anything it panicked with.
func useScript(t *testing.T, script string) (f *Fight, failed any) {
	t.Helper()
	lib, err := loadText(`local three = 3 item { id = "x", name = "X", text = "?", play = function(game, target) ` + script + ` end }`)
	if err != nil {
		t.Fatal(err)
	}
	f, _ = NewFight(1, Setup{Deck: StartingDeck, Health: 20, MaxHealth: 50,
		Enemies: []Enemy{NewEnemy("skeleton", Square{0, 0}), NewEnemy("archer", Square{0, 1})}})
	f.Exertion = 6
	defer func() { failed = recover() }()
	lib.cards["x"].Play(f, Square{0, 0})
	return f, nil
}

func TestScriptActions(t *testing.T) {
	skeleton := func(f *Fight) Enemy { return f.Enemies[0] }
	for script, works := range map[string]func(f *Fight) bool{
		`game:damage(target, three)`:         func(f *Fight) bool { return skeleton(f).Health == 15 },
		`game:damage_row(target, 3)`:         func(f *Fight) bool { return skeleton(f).Health == 15 && f.Enemies[1].Health == 12 },
		`game:push(target)`:                  func(f *Fight) bool { return skeleton(f).At.Row == 1 },
		`game:push(target)game:drag(target)`: func(f *Fight) bool { return skeleton(f).At.Row == 1 }, // the Archer is there now
		`game:blind(target)`:                 func(f *Fight) bool { return skeleton(f).blinded },
		`game:block(3)`:                      func(f *Fight) bool { return f.Block == 3 },
		`game:heal(3)`:                       func(f *Fight) bool { return f.Health == 23 },
		`game:recover(3)`:                    func(f *Fight) bool { return f.Exertion == 3 },
		`game:draw(3)`:                       func(f *Fight) bool { return len(f.Hand) == 8 },
	} {
		if f, failed := useScript(t, script); failed != nil || !works(f) {
			t.Errorf("%s didn't work: %v", script, failed)
		}
	}
}

func TestScriptMistakesStopTheGame(t *testing.T) {
	for script, want := range map[string]string{
		`game:damage(3)`:      "bad argument",
		`game:damage(target)`: "bad argument",
		`game:heal(-3)`:       "whole number, 0 or more",
		`game:heal(0.5)`:      "whole number, 0 or more",
		`game:heal(thre)`:     `there's nothing called "thre"`,
		`game.heal(3)`:        "bad argument",
		`game:win()`:          `game has nothing called "win"`,
		`game.health = 100`:   "index",
		`item { id = "y" }`:   "a script can't define a new item",
		`total = 1`:           "needs to be local",
	} {
		if _, failed := useScript(t, script); failed == nil || !strings.Contains(failed.(string), want) || !strings.HasPrefix(failed.(string), "x.play: ") {
			t.Errorf("%s: got %v, want it to mention %s", script, failed, want)
		}
	}
}

// A script can lead to another one, such as a card that blocks setting off a
// bandage. Each needs its own interpreter.
func TestScriptsInsideScripts(t *testing.T) {
	lib, err := loadText(`item { id = "x", name = "X", text = "?", play = function(game) game:block(5) game:draw(1) end }`)
	if err != nil {
		t.Fatal(err)
	}
	f, _ := NewFight(1, Setup{Deck: StartingDeck, Health: 20, MaxHealth: 50, Enemies: []Enemy{NewEnemy("ogre", Square{0, 0})}})
	f.Applied = map[Slot]CardID{Offhand: "bandage"}
	f.acting = Offhand
	lib.cards["x"].Play(f, Square{})
	if f.Block != 5 || f.Health != 21 || len(f.Hand) != 6 {
		t.Errorf("block %d, health %d, %d cards; want 5, 21, and 6", f.Block, f.Health, len(f.Hand))
	}
}
