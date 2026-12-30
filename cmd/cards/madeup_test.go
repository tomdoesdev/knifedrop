package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	"knifedrop/budget"
)

// These tests are about changing the game's files, so they need some that never change. This is a
// made-up class, with its own cards, prices, fragments and starting deck. You can change the real ones
// as much as you like. They're still there, but nothing here depends on what they do.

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

// testClass has everything that makes a file hard to change without spoiling it: notes, spacing, and
// a list that's on more than one line.
const testClass = `-- Notes stay where they are.
class {
  id = "test_class", name = "Test class",
  text = "For tests",
  deck = {
    "test_jab", "test_jab", "test_dodge", "test_weave",
    -- This one's for the way it's laid out.
    "test_flurry", "test_flurry", "test_kick", "test_plain",
  },
  always = { effects = { test_spark = 1 } },
}

enchantment { id = "test_sharp", name = "Test sharp", text = "each hit does 1 more damage", signs = { "+1 damage" }, goes_on = "either", before_attack = 1 }
effect { id = "test_spark", name = "Test spark", text = "when you defeat an enemy, recover {n} exertion", on_kill = { recover(n) } }
effect {
  id = "test_locked", name = "Test locked", text = "your blows break more",
  before_break = function(game, me, blow) return 1 end, signs = { "+n break" },
}
aura { id = "test_glow", name = "Test glow", text = "recover 1 exertion each turn", on_turn = { recover(1) } }
`

// testCards is what a Test class has. Test Plain has no class, so it's only in the game because the
// class starts with it.
const testCards = `card { id = "test_jab", class = "test_class", name = "Test Jab", cost = 2, description = "Deal {damage}.", on_use = { damage(5) } }
card { id = "test_dodge", class = "test_class", name = "Test Dodge", cost = 1, description = "Gain {block}.", on_use = { block(3) } }
card { id = "test_weave", class = "test_class", name = "Test Weave", cost = 0, description = "Gain {block}.", on_use = { block(1) } }
card {
  id = "test_flurry", class = "test_class", name = "Test Flurry", cost = 1,
  description = "Deal {damage}.",
  on_use = { damage(2, 2) },
  stars = {
    { on_use = { damage(2, 3) } },
    { cost = 0, critical = "Draw {bonus}.", range = { 1, 2 }, in_range = { draw_bonus(1) } },
  },
}
card { id = "test_kick", class = "test_class", name = "Test Kick", cost = 1, description = "Deal {damage}. Push it back {push}.", on_use = { damage(2), push() } }
card { id = "test_plain", name = "Test Plain", cost = 1, description = "Deal {damage}.", on_use = { damage(3) } }
card { id = "test_uppercut", name = "Test Uppercut", cost = 0, description = "Deal {damage}.", on_use = { damage(6) } }
chain { id = "test_chain", name = "Test chain", consecutive = true, cards = { "test_jab", "test_jab" }, earns = "test_uppercut" }
`

const testFragments = `-- Three that the form can change, and one that it can't.
fragment {
  id = "test_guard", class = "test_class", name = "Test guard",
  text = "when you play this card, gain 4 block",
  on_play = { block(4) },
}
fragment {
  id = "test_rush", class = "test_class", name = "Test rush", fits = "attack",
  text = "when this card defeats an enemy, draw 1 card",
  on_kill = { draw(1) },
}
fragment { id = "test_ward", class = "test_class", name = "Test ward", text = "when you play this card, heal 1 health", on_play = { heal(1) } }
fragment {
  id = "test_fist", class = "test_class", name = "Test fist", fits = "attack",
  text = "each hit does 2 more damage", signs = { "+2 damage" },
  before_attack = function() return 2 end,
}
`

const testPerson = `adventurer {
  id = "test_person", name = "Test person", class = "test_class", recovery = 1, slots = 0,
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
	classFile     = "classes/test_class/class.lua"
	cardFile      = "classes/test_class/cards.lua"
	fragmentsFile = "classes/test_class/fragments.lua"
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

// tryOut uses CopyFS so fixtures cannot overwrite game content. The editor loads
// every class, and a real starting deck can refer to cards from unknown memories.
func tryOut(t *testing.T) *builder {
	t.Helper()
	b := aCopy(t)
	if err := os.CopyFS(b.folder, fstest.MapFS{
		"cards/test_memories.lua": {Data: []byte(testMemories)},
		"test_adventurers.lua":    {Data: []byte(testPerson)},
		classFile:                 {Data: []byte(testClass)},
		cardFile:                  {Data: []byte(testCards)},
		fragmentsFile:             {Data: []byte(testFragments)},
	}); err != nil {
		t.Fatal(err)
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
