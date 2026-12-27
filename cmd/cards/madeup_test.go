package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"knifedrop/budget"
)

// These tests are about changing the game's files, so they need some that never change. This is a
// made-up class, with its own cards, prices and starting deck. You can change the real ones as
// much as you like. Monsters, items and the board are still the real ones.

// testMemories is what an unknown memory offers.
const testMemories = `local function suits() return 2 end
card {
  id = "test_hit", name = "Test Hit", cost = 2,
  description = "Deal {damage}.",
  critical = "Draw {bonus}.",
  on_use = { damage(6) },
  range = { 1, 2 }, in_range = { draw_bonus(1) },
  suits = suits,
}
card {
  id = "test_hits", name = "Test Hits", cost = 1,
  description = "Deal {damage}.",
  on_use = { damage(1, 3) },
  suits = suits,
}
card {
  id = "test_block", name = "Test Block", cost = 1,
  description = "Gain {block}.",
  on_use = { block(4) },
  suits = suits,
}
card {
  id = "test_big_block", name = "Test Big Block", cost = 2,
  description = "Gain {block}.",
  on_use = { block(7) },
  suits = suits,
}
card {
  id = "test_code", name = "Test Code", cost = 1,
  description = "Gain {block}.", text = "gain 3 block", signs = { "3 block" },
  on_use = function(game) game:block(3) end,
  suits = suits,
}
card {
  id = "test_choice", name = "Test Choice", cost = 0,
  description = "Choose {find} from your draw pile, or heal {heal}.",
  choose = { find = 2, heal = 8 },
  suits = suits,
}
`

// testStart is what everyone starts with.
const testStart = `talent {
  id = "bare_hands", name = "Bare hands",
  cards = { "test_punch", "test_punch", "test_punch", "test_sweep", "test_brace", "test_brace", "test_shut" },
}
card { id = "test_punch", name = "Test Punch", cost = 2, description = "Deal {damage}.", on_use = { damage(6) } }
card { id = "test_sweep", name = "Test Sweep", cost = 4, description = "Deal {damage} to the target and the enemies next to it.", on_use = { sweep(7) } }
card { id = "test_brace", name = "Test Brace", cost = 1, description = "Gain {block}.", on_use = { block(4) } }
card { id = "test_shut", name = "Test Shut", cost = 3, description = "Gain {block}.", on_use = { block(11) } }
`

// testClass changes the starting deck in every way it can. Only it gives you a Test Weave.
const testClass = `talent {
  id = "test_class", name = "Test class",
  swaps = {
    test_punch = "test_jab", test_brace = "test_dodge",
    test_sweep = "test_weave",
  },
  loses = { "test_shut" },
  cards = { "test_flurry", "test_flurry", "test_kick" },
  effects = { test_spark = 1 },
  majors = { "test_boxer" },
  paths = { test_boxer = { "test_second" }, test_second = { "test_other" } },
}
talent { id = "test_boxer", name = "Test boxer", swaps = { test_flurry = "test_jab" } }
`

// testCards is what a Test class has. They're in another file, because a card can move to the unknown
// memories if nothing gives you it.
const testCards = `card { id = "test_jab", name = "Test Jab", cost = 2, description = "Deal {damage}.", on_use = { damage(5) } }
card { id = "test_dodge", name = "Test Dodge", cost = 1, description = "Gain {block}.", on_use = { block(3) } }
card { id = "test_weave", name = "Test Weave", cost = 0, description = "Gain {block}.", on_use = { block(1) } }
card { id = "test_flurry", name = "Test Flurry", cost = 1, description = "Deal {damage}.", on_use = { damage(2, 2) } }
card { id = "test_kick", name = "Test Kick", cost = 1, description = "Deal {damage}. Push it back {push}.", on_use = { damage(2), push() } }
card { id = "test_uppercut", name = "Test Uppercut", cost = 0, description = "Deal {damage}.", on_use = { damage(6) } }
chain { id = "test_chain", name = "Test chain", consecutive = true, cards = { "test_jab", "test_jab" }, earns = "test_uppercut" }
`

// testTree also has a keystone that only adds a card. It has everything that makes a file hard to
// change without spoiling it: notes, spacing, and a list that several paths share.
const testTree = `-- Notes stay where they are.
local third = { "test_third", "test_other" }

tree {
  id = "test_tree", name = "Test tree", text = "For tests",
  keystones = { "test_key", "test_class" },
  minors = { "test_minor" },
}

talent {
  id = "test_key", name = "Test key",
  cards = { "test_taught" },
  -- This one's for the way it's laid out.
  majors = { "test_first" },
  paths = {
    test_first  = { "test_second", "test_shield" },

    test_second = third,
    test_shield = third,
  },
}
talent { id = "test_first", name = "Test first", effects = { test_spark = 2 } }
talent { id = "test_second", name = "Test second", effects = { test_spark = 1 } }
talent { id = "test_shield", name = "Test shield", effects = { test_locked = true } }
talent { id = "test_third", name = "Test third", effects = { test_spark = 1 } }
talent { id = "test_other", name = "Test other", effects = { test_spark = 1 } }
talent { id = "test_minor", name = "Test minor", effects = { test_spark = 1 } }

effect { id = "test_spark", name = "Test spark", text = "when you defeat an enemy, recover {n} exertion", on_kill = { recover(n) } }
effect {
  id = "test_locked", name = "Test locked", text = "your blows break more",
  before_break = function(game, me, blow) return 1 end, signs = { "+n break" },
}
aura { id = "test_glow", name = "Test glow", text = "recover 1 exertion each turn", on_turn = { recover(1) } }

card { id = "test_taught", name = "Test Taught", cost = 1, description = "Deal {damage}.", on_use = { damage(3) } }
`

const testPerson = `adventurer {
  id = "test_person", name = "Test person", tree = "test_tree", recovery = 1, slots = 0,
  passive = "Has no passive",
  ability = { name = "Test ability", description = "Recover {recover}.", on_use = { recover(4) } },
}
`

// testPrices has a comment after the last aura, which is where a new one goes.
const testPrices = `-- What it's worth.
budget { each_exertion = 4, free_card = 4, weak_below = 80, strong_above = 120 }
effects {
  damage = 1, -- to 1 enemy
  sweep = 1.75,
  push = 1.5,
  draw_bonus = 1.75,
  block = .5,
}
auras {
  bleeding = .9,
  test_glow = 3.5 -- a guess
}
multiply { front = .5 }
keywords { retain = 1, expend = -2 }
gear { each_hit = 2 }
exception { card = "test_code", why = "it's written as code" }
exception { card = "test_choice", why = "it gives you a choice" }
`

const (
	startFile    = "talents/bare_hands.lua"
	testTreeFile = "talents/test_tree/tree.lua"
	classFile    = "talents/test_tree/class.lua"
)

// aCopy has every real file in it, but not your own decks.
func aCopy(t *testing.T) *builder {
	t.Helper()
	b := &builder{folder: t.TempDir(), home: t.TempDir()}
	if err := os.CopyFS(filepath.Join(b.home, "cmd/budget"), os.DirFS("../budget")); err != nil {
		t.Fatal(err)
	}
	if err := os.CopyFS(b.folder, os.DirFS("../../assets/content")); err != nil {
		t.Fatal(err)
	}
	decks := filepath.Join(b.home, budget.DecksFile)
	text, err := os.ReadFile(decks)
	if err != nil {
		t.Fatal(err)
	}
	rules, _, _ := strings.Cut(string(text), "\ndeck {")
	put(t, decks, rules)
	return b
}

// tryOut is a builder for the made-up class, so nothing here can touch your files or depend on them.
func tryOut(t *testing.T) *builder {
	t.Helper()
	b := aCopy(t)
	for _, folder := range []string{"talents/brawler", "talents/shaman"} {
		if err := os.RemoveAll(filepath.Join(b.folder, folder)); err != nil {
			t.Fatal(err)
		}
	}
	for name, text := range map[string]string{
		memories: testMemories, startFile: testStart, testTreeFile: testTree, classFile: testClass, "cards/test_class.lua": testCards, "adventurers.lua": testPerson,
	} {
		put(t, filepath.Join(b.folder, name), text)
	}
	put(t, filepath.Join(b.home, budget.File), testPrices)
	return b
}

func put(t *testing.T, name, text string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(name), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(name, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}
