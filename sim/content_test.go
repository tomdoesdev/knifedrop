package sim

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
)

const (
	hurts    = `aura { id = "a", name = "A", text = "?", on_turn = "damage" } `
	helpless = `effect { id = "helpless", name = "Helpless", text = "?", loses_turn = true } `
	stunned  = `aura { id = "a", name = "A", effects = { helpless = true } } `
)

// taught puts a card called x in your deck.
const taught = `talent { id = "bare_hands", name = "B", cards = { "x" } } `

// aTree is the least an adventurer could start with.
const aTree = `card { id = "t", name = "T", cost = 1, damage = 1 } talent { id = "t", name = "T", cards = { "t" } } tree { id = "t", name = "T", text = "?", keystones = { "t" } } `

func TestContentMistakes(t *testing.T) {
	card := func(fields string) string { return taught + "\ncard { id = \"x\", name = \"X\", " + fields + " }" }
	item := func(fields string) string { return "\nitem { id = \"x\", name = \"X\", " + fields + " }" }
	enemy := func(fields string) string { return "\nenemy { id = \"x\", name = \"X\", health = 5, " + fields + " }" }
	who := func(fields string) string {
		return aTree + `item { id = "p", name = "P", heal = 1 } delve_card { id = "p", name = "P", kind = "tool", on = { "monster" }, in_fight = { "p" } } adventurer { id = "x", name = "X", tree = "t", recovery = 1, passive = "?", ` + fields + ` }`
	}
	tree := func(fields string) string {
		return card(`cost = 1, damage = 1`) + ` talent { id = "a", name = "A", cards = { "x" } } talent { id = "b", name = "B", cards = { "x" } }
			tree { id = "t", name = "T", text = "?", ` + fields + ` }`
	}
	// keystone is one that leads to a, b, c, and d, unless you change how.
	keystone := func(fields string) string {
		text := card(`cost = 1, damage = 1`) + ` tree { id = "t", name = "T", text = "?", keystones = { "k" } } talent { id = "k", name = "K", cards = { "x" }, ` + fields + ` }`
		for _, id := range []string{"a", "b", "c", "d"} {
			text += ` talent { id = "` + id + `", name = "?", cards = { "x" } }`
		}
		return text
	}
	for _, test := range []struct{ name, text, want string }{
		{"a tree with a missing talent", tree(`keystones = { "a", "z" }`), `tree "t": there's no talent called "z"`},
		{"a talent in two places", tree(`keystones = { "a", "b" }, minors = { "a" }`), `"a" is somewhere else already`},
		{"a talent everyone has, in a tree", tree(`keystones = { "a", "b", "bare_hands" }`), `everyone starts with "bare_hands"`},
		{"a talent in no tree", tree(`keystones = { "a" }`), `talent "b": it isn't in a tree`},
		{"a major that leads nowhere", keystone(`majors = { "a", "b" }, paths = { a = { "c" } }`), `tree "t": "k": "b" has to lead somewhere`},
		{"a major that comes up twice", keystone(`majors = { "a" }, paths = { a = { "b" }, b = { "a" } }`), `"a" comes up twice on the same path`},
		{"a major that nothing leads to", keystone(`majors = { "a" }, paths = { a = { "b" }, b = { "c" }, d = { "c" } }`), `nothing leads to "d"`},
		{"paths without names", keystone(`paths = { { "a" } }`), "paths should be lists, each with a name"},
		{"swapping a card nobody has", keystone(`swaps = { rock = "x" }, majors = { "a" }, paths = { a = { "b", "d" }, b = { "c" }, d = { "c" } }`), `nobody starts with a card called "rock"`},
		{"swapping for nothing", keystone(`swaps = { x = 1 }`), "swaps should be names that each stand for another"},
		{"a minor with majors", tree(`keystones = { "a" }, minors = { "b", "c" }`) + ` talent { id = "c", name = "C", cards = { "x" }, majors = { "a" } }`, `"c" isn't a keystone`},
		{"hitting nobody several times", card(`cost = 1, block = 1, hits = 2`), "hits needs damage"},
		{"slipping while you hit", card(`cost = 1, damage = 1, slip = true`), "can't be part of an attack"},
		{"a talent with a missing card", taught, `test.lua:1: talent "bare_hands": there's no card called "x" that could be yours`},
		{"a talent with an item", taught + item(`heal = 1`), `there's no card called "x" that could be yours`},
		{"a talent that does nothing", `talent { id = "a", name = "A" }`, "needs cards or effects"},
		{"a talent with an aura's name", hurts + helpless + `talent { id = "a", name = "A", effects = { helpless = true } }`, "already an aura with this ID"},
		{"two of a talent", taught + taught, "there are two of these"},
		{"an adventurer with no such tree", strings.Replace(who(`belt = { "p" }, ability = { name = "A", recover = 1 }`), `tree = "t"`, `tree = "oak"`, 1), `no tree called "oak"`},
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
		{"a sweep of nothing", card(`cost = 1, block = 1, sweeps = true`), "sweeps needs damage"},
		{"reaching for nothing", card(`cost = 1, block = 1, long_reach = true`), "long_reach needs something to aim at"},
		{"text that could be wrong", card(`cost = 1, damage = 6, text = "7 damage"`), "doesn't need text"},
		{"a script without text", card(`cost = 1, play = function() end`), "needs text"},
		{"negative without text", card(`clear = { cards = 1 }`), "needs text"},
		{"playing a negative card", card(`clear = { cards = 1 }, text = "bad", damage = 1`), "damage isn't something"},
		{"clearing for free", card(`clear = {}, text = "bad"`), "clear needs one of cards, attacks, or unplayed"},
		{"two ways to clear", card(`clear = { cards = 1, attacks = 1 }, text = "bad"`), "clear needs one of cards, attacks, or unplayed"},
		{"spelling in clear", card(`clear = { card = 1 }, text = "bad"`), "card isn't something this can have"},
		{"stuck but playable", card(`cost = 1, damage = 1, stuck = true`), "stuck isn't something"},
		{"outlasting nothing", hurts + `aura { id = "b", name = "B", ends = "dawn", text = "?", on_turn = "damage" }`, "ends should be"},
		{"outlasting a fight for a turn", `aura { id = "b", name = "B", ends = "rest", lasts = 1, text = "?", on_turn = "damage" }`, "can't also use lasts or held"},
		{"outlasting a fight while held", `aura { id = "b", name = "B", ends = "run", held = true, text = "?", on_turn = "damage" }`, "can't also use lasts or held"},
		{"reacting outside a fight", `aura { id = "b", name = "B", ends = "rest", text = "?", after_removed = "damage" }`, "can end outside a fight"},
		{"two of a card", card(`cost = 1, damage = 1`) + item(`heal = 1`), "there are two of these"},
		{"a card nobody teaches", `card { id = "x", name = "X", cost = 1, damage = 1 }`, "no talent gives it to you"},
		{"a missing variable", card(`cost = 1, damage = lots`), `there's nothing called "lots"`},
		{"a global", "lots = 1", `"lots" needs to be local`},
		{"files", `io.open("x")`, `there's nothing called "io"`},
		{"random numbers", `math.random()`, `math has nothing called "random" here`},
		{"an enemy with no plan", enemy(``), "needs plan"},
		{"a step that does nothing", enemy(`plan = { { damage = 1 }, { front = true } }`), "enemy \"x\", step 2: needs either damage or prepare"},
		{"a slow step you can't break", enemy(`plan = { { damage = 1, turns = 2, winds_up = "waits" } }`), "breaks"},
		{"a step that takes too long", enemy(`plan = { { damage = 1, turns = 5, breaks = 1, winds_up = "waits" } }`), "turns can't be more than 4"},
		{"breaking a quick step", enemy(`plan = { { damage = 1, breaks = 1 } }`), "so they need turns"},
		{"breaking it by killing it", enemy(`plan = { { damage = 1, turns = 2, breaks = 999, winds_up = "waits" } }`), "it would be dead before you broke it"},
		{"a step that does both", enemy(`plan = { { damage = 1, prepare = "waits" } }`), "needs either damage or prepare"},
		{"a harmless daze", enemy(`plan = { { prepare = "waits", card = "x" } }`), "card and retreat need damage"},
		{"giving you a missing card", enemy(`plan = { { damage = 1 }, { damage = 1, card = "rock" } }`), `enemy "x", step 2: there's no negative card called "rock"`},
		{"giving you a useful card", item(`heal = 1`) + ` enemy { id = "y", name = "Y", health = 1, plan = { { damage = 1, card = "x" } } }`, `no negative card called "x"`},
		{"a move's script without text", enemy(`plan = { { damage = 1, act = function() end } }`), "step 1: needs text"},
		{"a move's text without a script", enemy(`plan = { { damage = 1, text = "?" } }`), "doesn't need text"},
		{"stacks of nothing in a step", enemy(`plan = { { damage = 1, stacks = 2 } }`), "stacks needs an aura"},
		{"a move that remembers", "local n = 0" + enemy(`plan = { { damage = 1 }, { damage = 1, text = "?", act = function() n = n + 1 end } }`), "can't change a variable"},
		{"spelling in a step", enemy(`plan = { { damage = 1, frnt = true } }`), "step 1: frnt isn't something this can have"},
		{"steps without tables", enemy(`plan = { 5 }`), "plan should be a list of tables"},
		{"choosing without names", enemy(`plan = { { damage = 1 } }, choose = function() end`), "needs a name, so choose can pick it"},
		{"two steps with one name", enemy(`plan = { { name = "a", damage = 1 }, { name = "a", damage = 2 } }`), `there are two steps called "a"`},
		{"choosing from a fixed start", enemy(`fixed_start = true, plan = { { name = "a", damage = 1 } }, choose = function() end`), "doesn't need fixed_start"},
		{"two of an enemy", enemy(`plan = { { damage = 1 } }`) + enemy(`plan = { { damage = 1 } }`), "there are two of these"},
		{"a belt of nothing", who(`belt = { "sword" }, ability = { name = "A", recover = 1 }`), `adventurer "x": "sword" can't go on a belt`},
		{"a useless ability", who(`belt = { "p" }, ability = { name = "A" }`), `adventurer "x", ability: does nothing`},
		{"an ability you aim", who(`belt = { "p" }, ability = { name = "A", damage = 1 }`), "abilities can't be aimed"},
		{"an ability without a name", who(`belt = { "p" }, ability = { recover = 1 }`), "ability: needs name"},
		{"an aura with a missing card", `aura { id = "a", name = "A", ends = "run", text = "?", card = "rock" }`, `aura "a": there's no negative card called "rock"`},
		{"an aura with a useful card", item(`heal = 1`) + ` aura { id = "a", name = "A", ends = "run", text = "?", card = "x" }`, `no negative card called "x"`},
		{"an aura's card that never reaches your deck", `aura { id = "a", name = "A", lasts = 2, text = "?", card = "rock" }`, "card needs ends"},
		{"an aura's card without text", `aura { id = "a", name = "A", card = "rock" }`, "needs text"},
		{"an aura that does nothing", `aura { id = "a", name = "A", lasts = 2 }`, "does nothing"},
		{"two of an aura", hurts + hurts, "there are two of these"},
		{"a delve card of no kind", `delve_card { id = "a", name = "A", kind = "hat" }`, `there's no kind called "hat"`},
		{"a delve monster with nobody in it", `delve_card { id = "a", name = "A", kind = "monster" }`, "enemies needs 5 lists"},
		{"a delve monster whose levels do nothing", `enemy { id = "e", name = "E", health = 1, plan = { { damage = 1 } } } delve_card { id = "a", name = "A", kind = "monster", enemies = { { "e" }, { "e" }, { "e" }, { "e" }, { "e" } } }`, "gains needs 2 auras"},
		{"a delve card with two levels", `delve_card { id = "a", name = "A", kind = "obstacle", hurts = { 1, 2 } }`, "needs a number for each of 3 levels"},
		{"a tool for nothing", `delve_card { id = "a", name = "A", kind = "tool" }`, "on is for tools"},
		{"a delve card becoming nothing", `delve_card { id = "a", name = "A", kind = "obstacle", becomes = "b" }`, `there's no delve card called "b"`},
		{"rust that wears off", hurts + `delve_card { id = "b", name = "B", kind = "obstacle", aura = "a" }`, "has to outlast a fight"},
		{"a trap that catches nobody", `card { id = "a", name = "A", ground = true, cost = 1, catches = {} }`, "catches needs damage"},
		{"a trap that springs on nobody", `card { id = "a", name = "A", ground = true, cost = 1, block = 1, springs = { damage = 1 } }`, "springs is for a card you can aim"},
		{"a catch on a card of yours", card(`cost = 1, catches = { damage = 1 }`), "catches isn't something"},
		{"a trap from a talent", card(`cost = 1, block = 1, springs = { damage = 1 }`), "springs isn't something"},
		{"a strike that does nothing", card(`cost = 1, strikes = {}`), "strikes needs damage"},
		{"an aura with the wrong cards", card(`cost = 1, damage = 1`) + ` aura { id = "a", name = "A", cards = { "x" } }`, `no card from the ground called "x"`},
		{"an aura that puts cards in too late", `aura { id = "a", name = "A", lasts = 2, cards = { "x" } }`, "cards is all it can do"},
		{"ground you can't fight on", hurts + `delve_ground { id = "g", name = "G", kind = "bane", fight = "a" }`, "fight needs an aura with cards"},
		{"ground that's neither", `delve_ground { id = "a", name = "A", kind = "meh" }`, `kind should be "bane" or "boon"`},
		{"two of an effect", `effect { id = "e", name = "E", text = "?", marker = true } effect { id = "e", name = "E", text = "?", marker = true }`, "there are two of these"},
		{"an effect that does nothing", `effect { id = "e", name = "E", text = "?" }`, "make it a marker"},
		{"a marker that does something", `effect { id = "e", name = "E", text = "?", marker = true, on_turn = "damage" }`, "isn't only a marker"},
		{"an effect without text", `effect { id = "e", name = "E", on_turn = "damage" }`, "needs text"},
		{"adding to nothing", `effect { id = "e", name = "E", text = "?", adds = "luck" }`, `there's nothing called "luck" to add to`},
		{"a deed nobody can do", `effect { id = "e", name = "E", text = "?", on_turn = "dance" }`, `on_turn: there's nothing called "dance" to do`},
		{"a hook that's a number", `effect { id = "e", name = "E", text = "?", on_turn = 2 }`, "on_turn should be a function"},
		{"a misspelt hook", `effect { id = "e", name = "E", text = "?", on_trun = "damage" }`, "on_trun isn't something"},
		{"a missing effect", `aura { id = "a", name = "A", effects = { luck = 1 } }`, `there's no effect called "luck"`},
		{"an effect with no strength", helpless + `aura { id = "a", name = "A", effects = { helpless = 0 } }`, "helpless should be a whole number, 1 or more, or true"},
		{"half an effect", helpless + `aura { id = "a", name = "A", effects = { helpless = "1" } }`, "helpless should be a whole number"},
		{"an aura's hook without text", `aura { id = "a", name = "A", on_turn = "damage" }`, "needs text"},
		{"aura text that could be wrong", helpless + `aura { id = "a", name = "A", text = "?", effects = { helpless = true } }`, "doesn't need text"},
		{"used up by nothing", helpless + `aura { id = "a", name = "A", spent_by = "magic", effects = { helpless = true } }`, "spent_by should be"},
		{"never losing a turn", hurts + `aura { id = "b", name = "B", spent_by = "lost_turn", text = "?", on_turn = "damage" }`, "never loses a turn"},
		{"a missing aura", item(`heal = 1, aura = "a"`), `there's no aura called "a"`},
		{"a missing aura in a step", enemy(`plan = { { damage = 1, aura = "a" } }`), `there's no aura called "a"`},
		{"stacks of nothing", item(`heal = 1, stacks = 2`), "stacks needs an aura"},
		{"costing you a turn", helpless + stunned + item(`aura = "a"`), "a only works on enemies"},
		{"an enemy costing you a turn", helpless + stunned + enemy(`plan = { { damage = 1, aura = "a" } }`), "a only works on enemies"},
		{"a file that never ends", "while true do end", "this script never ends"},
		{"changing math", "math.floor = 1", "a script can't set math.floor"},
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
		`damage = 6, sweeps = true, push = true`:     "6 damage to it and the ranks either side, push back 2 ranks",
		`block = 2, heal = 3, recover = 4, draw = 1`: "2 block, heal 3, lower your exertion by 4, draw a card",
		`draw = 2`: "draw 2 cards",
	} {
		lib, err := loadText(`item { id = "x", name = "X", ` + fields + ` }`)
		if err != nil {
			t.Error(err)
		} else if got := lib.cards["x"].Text; got != want {
			t.Errorf("%s: got %q, want %q", fields, got, want)
		}
	}
}

// useScript runs a script on a hurt adventurer facing a Skeleton, with an Archer
// two ranks behind it, and gives back anything it panicked with.
func useScript(t *testing.T, script string) (f *Fight, failed any) {
	t.Helper()
	lib, err := loadText(`local three = 3 item { id = "x", name = "X", text = "?", play = function(game, target) ` + script + ` end }`)
	if err != nil {
		t.Fatal(err)
	}
	f = fightWith(NewEnemy("skeleton", 0), NewEnemy("archer", 2))
	f.Health = 20
	f.Exertion = 6
	defer func() { failed = recover() }()
	lib.cards["x"].Play(f, 0)
	return f, nil
}

// scriptActions is what has to be true after each script.
var scriptActions = map[string]func(f *Fight) bool{
	`game:damage(target, three)`:         func(f *Fight) bool { return f.Enemies[0].Health == 15 },
	`game:sweep(target, 3)`:              func(f *Fight) bool { return f.Enemies[0].Health == 15 && f.Enemies[1].Health == 12 },
	`game:push(target)`:                  func(f *Fight) bool { return f.Enemies[0].At == 2 },
	`game:push(target)game:drag(target)`: func(f *Fight) bool { return f.Enemies[0].At == 2 }, // the Archer is there now
	`game:grant(target, "blinded")`:      func(f *Fight) bool { return f.PlannedDamage(f.Enemies[0]) == 0 },
	`game:gain_block(3)`:                 func(f *Fight) bool { return f.Block == 3 },
	`game:heal(3)`:                       func(f *Fight) bool { return f.Health == 23 },
	`game:recover(3)`:                    func(f *Fight) bool { return f.Exertion == 3 },
	`game:grant(target, "burning", 2) game:heal(game:stacks(target, "burning"))`:                                                                                                 func(f *Fight) bool { return f.Health == 21 },
	`game:grant(game.you, "bleeding")`:                                                                                                                                           func(f *Fight) bool { return f.Stacks(You, "bleeding") == 1 },
	`game:grant(target, "burning") game:heal(game:spend(target, "burning", 5))`:                                                                                                  func(f *Fight) bool { return f.Health == 21 && len(f.grants) == 0 },
	`game:damage(target, 99) game:grant(target, "burning") game:heal(game:stacks(target, "burning") + game:spend(target, "burning"))`:                                            func(f *Fight) bool { return f.Health == 20 && len(f.grants) == 0 },
	`game:grant(target, "immolated") if game:has(target, "burning") then game:heal(1) end game:cure(target, "burning") if not game:has(target, "burning") then game:heal(1) end`: func(f *Fight) bool { return f.Health == 22 && len(f.grants) == 0 },
	`game:mend(game.you, 3)`:                       func(f *Fight) bool { return f.Health == 23 },
	`game:damage(target, 5) game:mend(target, 3)`:  func(f *Fight) bool { return f.Enemies[0].Health == 16 },
	`game:damage(target, 5) game:mend(target, 30)`: func(f *Fight) bool { return f.Enemies[0].Health == 18 },
	`game:add_card("fumble")`:                      func(f *Fight) bool { return len(f.Discard) == 1 && f.Discard[0].ID == "fumble" },
	`game:draw(3)`:                                 func(f *Fight) bool { return len(f.Hand) == 8 },
}

func TestScriptActions(t *testing.T) {
	for script, works := range scriptActions {
		if f, failed := useScript(t, script); failed != nil || !works(f) {
			t.Errorf("%s didn't work: %v", script, failed)
		}
	}
}

func TestScriptMistakesStopTheGame(t *testing.T) {
	for script, want := range map[string]string{
		`game:damage(3)`:                 "bad argument",
		`game:damage(target)`:            "bad argument",
		`game:heal(-3)`:                  "whole number, 0 or more",
		`game:heal(0.5)`:                 "whole number, 0 or more",
		`game:heal(thre)`:                `there's nothing called "thre"`,
		`game.heal(3)`:                   "bad argument",
		`game:grant(target, "brning")`:   `there's no aura called "brning"`,
		`game:grant(3, "burning")`:       "bad argument",
		`game:has(target, "immolated")`:  `there's no effect called "immolated"`,
		`game:hurt(target, 3)`:           "only an aura can use hurt",
		`game:add_card("punch")`:         `there's no negative card called "punch"`,
		`game:summon("bat")`:             `there's no enemy called "bat"`,
		`game:summon("skeleton")`:        "only an enemy's act can summon anyone",
		`game:win()`:                     `game has nothing called "win" here`,
		`game.health = 100`:              "a script can't set game.health",
		`item { id = "y" }`:              "a script can't define anything new",
		`total = 1`:                      "needs to be local",
		`while true do end`:              "this script never ends",
		`while true do game:draw(0) end`: "this script never ends",
	} {
		if _, failed := useScript(t, script); failed == nil || !strings.Contains(failed.(string), want) || !strings.HasPrefix(failed.(string), "item x.play: ") {
			t.Errorf("%s: got %v, want it to mention %s", script, failed, want)
		}
	}
}

// The limit is for one script, not for all of them together.
func TestLongScripts(t *testing.T) {
	lib, err := loadText(`item { id = "x", name = "X", text = "?", play = function(game) for i = 1, 20000 do game:heal(0) end game:heal(1) end }`)
	if err != nil {
		t.Fatal(err)
	}
	f := fightWith(NewEnemy("ogre", 0))
	f.Health = 20
	for range 5 {
		lib.cards["x"].Play(f, 0)
	}
	if f.Health != 25 {
		t.Errorf("health %d, want 25", f.Health)
	}
}

// A script can lead to another one, such as a card that hurts someone whose aura does
// something about it. Each needs its own interpreter.
func TestScriptsInsideScripts(t *testing.T) {
	lib := withContent(t, `aura { id = "z", name = "Z", text = "?", on_applied = function(game) game:heal(1) end }
		item { id = "x", name = "X", text = "?", play = function(game) game:gain_block(5) game:grant(game.you, "z") game:draw(1) end }`)
	f := fightWith(NewEnemy("ogre", 0))
	f.Health = 20
	lib.cards["x"].Play(f, 0)
	if f.Block != 5 || f.Health != 21 || len(f.Hand) != 6 {
		t.Errorf("block %d, health %d, %d cards; want 5, 21, and 6", f.Block, f.Health, len(f.Hand))
	}
}

// These scripts run whenever anyone looks at a card or an enemy, so they can't
// be allowed to change the fight.
func TestQuestionsCannotChangeAnything(t *testing.T) {
	if n, failed := askForBonus(t, `return math.floor(game.health / 3)`); n != 6 || failed != nil {
		t.Errorf("got %d and %v, want 6", n, failed)
	}
	for script, want := range map[string]string{
		`game:heal(1) return 1`: "because this script can only look",
		`return 1.5`:            "isn't a whole number",
		`return -1`:             "isn't a whole number",
		``:                      "isn't a whole number",
	} {
		if _, failed := askForBonus(t, script); !says(failed, want) {
			t.Errorf("%q: got %v, want it to mention %s", script, failed, want)
		}
	}
}

// askForBonus uses a script as an adventurer's attack bonus.
func askForBonus(t *testing.T, script string) (answer int, failed any) {
	t.Helper()
	lib, err := loadText(aTree + `item { id = "p", name = "P", heal = 1 } delve_card { id = "p", name = "P", kind = "tool", on = { "monster" }, in_fight = { "p" } } adventurer { id = "x", name = "X", tree = "t", recovery = 1, passive = "?", belt = { "p" },
		ability = { name = "A", recover = 1 }, attack_bonus = function(game) ` + script + ` end }`)
	if err != nil {
		t.Fatal(err)
	}
	f := fightWith(NewEnemy("ogre", 0))
	f.Health = 20
	defer func() { failed = recover() }()
	return lib.adventurers[0].attackBonus(f), nil
}

func TestEnemiesThatThink(t *testing.T) {

	hurt := NewEnemy("stalker", 3)
	hurt.Health = 5
	second := hurt
	second.At, second.step, second.acted = 1, 0, true
	for _, test := range []struct {
		script string
		e      Enemy
		want   int
	}{
		{`return "a"`, hurt, 0},
		{`return "b"`, hurt, 1},
		{`if me.health == 5 and me.max_health == 16 and not me.in_front and me.last == nil then return "b" end return "a"`, hurt, 1},
		{`if me.in_front and me.last == "pounce" then return "b" end return "a"`, second, 1},
		{`if game.round == 1 and game.health == 20 and game.max_health == 50 and game.block == 1 and game.exertion == 2
			and game.strains == 3 and game.winded then return "b" end return "a"`, hurt, 1},
	} {
		if got, failed := chooseStep(t, test.script, test.e); got != test.want || failed != nil {
			t.Errorf("%s: got %d and %v, want %d", test.script, got, failed, test.want)
		}
	}
	for script, want := range map[string]string{
		`return "c"`:                    "c isn't one of its steps",
		`return 1`:                      "1 isn't one of its steps",
		``:                              "nil isn't one of its steps",
		`game:gain_block(1) return "a"`: "because this script can only look",
		`me.health = 9 return "a"`:      "a script can't set me.health",
		`return game.draw_pile`:         `game has nothing called "draw_pile"`,
	} {
		if _, failed := chooseStep(t, script, hurt); !says(failed, want) {
			t.Errorf("%q: got %v, want it to mention %s", script, failed, want)
		}
	}
}

// chooseStep uses a script to pick an enemy's next step.
func chooseStep(t *testing.T, script string, e Enemy) (step int, failed any) {
	t.Helper()
	lib, err := loadText(`enemy { id = "x", name = "X", health = 9, plan = { { name = "a", damage = 1 }, { name = "b", damage = 2 } },
		choose = function(game, me) ` + script + ` end }`)
	if err != nil {
		t.Fatal(err)
	}
	f := fightWith(NewEnemy("ogre", 0))
	f.Health = 20
	f.Block, f.Exertion, f.Winded = 1, 2, true
	f.Draw = append(f.Draw, made(Strain, Strain, Strain)...)
	defer func() { failed = recover() }()
	return lib.enemies["x"].choose(f, e), nil
}

// A script couldn't use an action with the same name as something it can read.
func TestNoNameMeansTwoThings(t *testing.T) {
	for name := range gameFields {
		if actions[name] != nil {
			t.Errorf("game.%s and game:%s() have the same name", name, name)
		}
	}
}

func TestEnemiesRememberWhatTheyDid(t *testing.T) {
	withContent(t, `enemy { id = "swinger", name = "Swinger", health = 9, plan = { { name = "low", damage = 1 }, { name = "high", damage = 2 } },
		choose = function(game, me) if me.last == "high" then return "low" end return "high" end }`)
	f := fightWith(NewEnemy("swinger", 0))
	for turn, want := range []int{2, 1, 2, 1} {
		if got := f.PlannedDamage(f.Enemies[0]); got != want {
			t.Errorf("turn %d: it plans %d damage, want %d", turn+1, got, want)
		}
		f.pass(t)
	}
}

func TestAuraText(t *testing.T) {
	lib, err := loadText(`effect { id = "hot", name = "Hot", text = "{n} damage a turn", on_turn = "damage" }
		effect { id = "raw", name = "Raw", text = "+{n} from hits", adds = "damage_taken" }
		aura { id = "a", name = "Ablaze", lasts = 3, max_stacks = 5, effects = { raw = 1, hot = 4 } }
		aura { id = "b", name = "Bold", held = true, spent_by = "hit", effects = { raw = 2 } }
		aura { id = "c", name = "Cold", lasts = 1, effects = { raw = 1 }, text = "shivers", on_turn = "damage" }
		item { id = "x", name = "X", damage = 6, aura = "a", stacks = 2 }
		item { id = "y", name = "Y", heal = 1, aura = "b" }
		item { id = "z", name = "Z", heal = 1, aura = "c" }`)
	if err != nil {
		t.Fatal(err)
	}
	for id, want := range map[CardID]string{
		"x": "6 damage to any enemy, 2 ablaze for 3 turns (4 damage a turn, +1 from hits)", // in the order the effects are written
		"y": "heal 1, bold (+2 from hits, for one hit, while whoever gave it lives)",
		"z": "heal 1, cold for a turn (+1 from hits, shivers)",
	} {
		if got := lib.cards[id].Text; got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	}
}

// Each step's script has to be its own, and know how much damage got through.
func TestMovesWithScripts(t *testing.T) {
	withContent(t, `enemy { id = "x", name = "X", health = 50, fixed_start = true, plan = {
		{ damage = 10, text = "one", act = function(game, me, through) game:mend(me, through) end },
		{ prepare = "waits", text = "two", act = function(game, me, through) game:mend(me, 20 + through) end },
		{ damage = 1, retreat = true, text = "three", act = function(game, me) if me.in_front then game:mend(me, 1) end end } } }`)
	f := fightWith(NewEnemy("x", 0))
	f.Enemies[0].Health = 1
	for turn, want := range []struct {
		plan   string
		block  int
		health int
	}{{"hits for 10, one", 4, 7}, {"waits: two", 0, 27}, {"hits for 1, three, then slips back", 0, 28}} {
		if got := f.Plan(f.Enemies[0]); got != want.plan {
			t.Errorf("turn %d: the plan is %q, want %q", turn+1, got, want.plan)
		}
		f.Block = want.block
		f.pass(t)
		if got := f.Enemies[0].Health; got != want.health {
			t.Errorf("turn %d: it has %d health, want %d", turn+1, got, want.health)
		}
	}
	if f.Enemies[0].At != 2 {
		t.Error("it should slip back after its script")
	}
}

// When a fight is set up by hand, its enemies have to judge what you set up.
func TestRethinking(t *testing.T) {
	withContent(t, `enemy { id = "x", name = "X", health = 9, plan = { { name = "calm", damage = 1 }, { name = "cruel", damage = 2 } },
		choose = function(game) if game.strains > 0 then return "cruel" end return "calm" end }`)
	first, fixed := NewEnemy("x", 0), NewEnemy("x", 1)
	if err := fixed.SetStep(1); err != nil {
		t.Fatal(err)
	}
	f := fightWith(first, fixed)
	f.Draw = append(f.Draw, made(Strain)...)
	if f.Rethink(); f.Enemies[0].step != 1 || f.Enemies[1].step != 0 {
		t.Errorf("they chose steps %d and %d, want the first to think again and the other to do as it was told", f.Enemies[0].step+1, f.Enemies[1].step+1)
	}
}

func TestMovesWithStacks(t *testing.T) {
	withContent(t, `aura { id = "sore", name = "Sore", max_stacks = 5, text = "?", on_applied = function() end }
		enemy { id = "x", name = "X", health = 50, fixed_start = true, plan = { { damage = 1, aura = "sore", stacks = 3 }, { prepare = "yells", aura = "sore", stacks = 2 } } }`)
	f := fightWith(NewEnemy("x", 0), NewEnemy("ogre", 1))
	for _, want := range []string{"hits for 1 + 3 Sore", "yells: others are 2 sore"} {
		if got := f.Plan(f.Enemies[0]); got != want {
			t.Errorf("the plan is %q, want %q", got, want)
		}
		f.pass(t)
	}
	if yours, others := f.Stacks(You, "sore"), f.Stacks(f.Enemies[1].num, "sore"); yours != 3 || others != 2 {
		t.Errorf("you have %d and the other enemy has %d, want 3 and 2", yours, others)
	}
}

// Numbers are never used twice, even once someone has died.
func TestNewcomersGetNewNumbers(t *testing.T) {
	f := fightWith(NewEnemy("ogre", 0), NewEnemy("ogre", 1))
	f.kill(0)
	if f.summon("skeleton"); f.Enemies[0].num != 2 || f.Enemies[1].num != 3 {
		t.Errorf("they're numbers %d and %d, want 2 and 3", f.Enemies[0].num, f.Enemies[1].num)
	}
}

// summonerFight is against someone who calls a Stalker every turn, and heals if
// there's no room for one.
func summonerFight(t *testing.T) *Fight {
	t.Helper()
	withContent(t, `enemy { id = "x", name = "X", health = 50, fixed_start = true, plan = {
		{ prepare = "calls", text = "?", act = function(game, me) if not game:summon("stalker") then game:mend(me, 5) end end } } }`)
	f := fightWith(NewEnemy("x", 0))
	f.Enemies[0].Health = 1
	return f
}

func TestSummoning(t *testing.T) {
	f := summonerFight(t)
	seen := map[Subject]bool{1: true}
	for turn := range Ranks - 1 {
		f.Health = 50
		checkNewcomers(t, f.pass(t), seen)
		if len(f.Enemies) != turn+2 {
			t.Fatalf("turn %d: %d enemies, want one more each turn", turn+1, len(f.Enemies))
		}
		if n := countWhere(f.Enemies, func(e Enemy) bool { return e.unsure }); n > 0 {
			t.Errorf("turn %d: %d of them haven't chosen what to do", turn+1, n)
		}
	}
}

// checkNewcomers makes sure nobody joins with a number that's been seen before.
func checkNewcomers(t *testing.T, events []Event, seen map[Subject]bool) {
	t.Helper()
	for _, e := range events {
		if e.Kind != EnemyJoined {
			continue
		}
		if seen[e.Who] {
			t.Errorf("two enemies are number %d", e.Who)
		}
		seen[e.Who] = true
	}
}

func TestNewcomersWaitATurn(t *testing.T) {
	f := summonerFight(t)
	if f.pass(t); len(f.Enemies) != 2 || f.Health != 50 {
		t.Errorf("%d enemies, and you have %d health, want the newcomer to act after you've seen its plan", len(f.Enemies), f.Health)
	}
}

func TestSummoningWithNoRoom(t *testing.T) {
	f := summonerFight(t)
	for range Ranks {
		f.Health = 50
		f.pass(t)
	}
	if len(f.Enemies) != Ranks {
		t.Errorf("%d enemies, want it to stop when the line is full", len(f.Enemies))
	}
	i := f.enemyNumbered(1)
	if f.Enemies[i].Health != 6 {
		t.Errorf("it has %d health, want it to have been told there was no room", f.Enemies[i].Health)
	}
}

// The files are next to the program, so any of them could be missing.
func TestEveryFileIsNeeded(t *testing.T) {
	paths, err := filepath.Glob("../assets/content/*.lua")
	if err != nil || len(paths) == 0 {
		t.Fatalf("no content found: %v", err)
	}
	was := loaded
	for _, missing := range paths {
		if err := Load(allBut(t, paths, missing)); err == nil {
			t.Errorf("it loaded without %s", missing)
		}
	}
	if loaded != was {
		t.Error("content that didn't load replaced what was there")
	}
}

func TestOnlyLuaFilesChangeTheVersion(t *testing.T) {
	files := fstest.MapFS{"a.lua": {Data: []byte("-- a")}}
	version := func() string {
		v, err := contentVersion(files)
		if err != nil {
			t.Fatal(err)
		}
		return v
	}
	was := version()
	files[".DS_Store"] = &fstest.MapFile{Data: []byte("?")}
	if version() != was {
		t.Error("a file that isn't content changed the version")
	}
	files["a.lua"] = &fstest.MapFile{Data: []byte("-- b")}
	if version() == was {
		t.Error("changing the content didn't change the version")
	}
}

func allBut(t *testing.T, paths []string, missing string) fstest.MapFS {
	t.Helper()
	files := fstest.MapFS{}
	for _, path := range paths {
		text, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if path != missing {
			files[filepath.Base(path)] = &fstest.MapFile{Data: text}
		}
	}
	return files
}
