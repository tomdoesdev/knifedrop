-- A dungeon for tests, with its own stops. The real ones change all the time, and none of this ships
-- with the game.
--
-- Winning here only gives you memories. Use debug_rewards for a dungeon that offers you cards too.

-- One of the pieces you choose from is always one you have, so a scenario can count on it.
local equipment = {
  finds = { "debug_gauntlet", "debug_hook", "debug_shield", "debug_sword", "debug_boots", "debug_bell", "debug_knuckles", "debug_axe" },
  choices = 3, owned = 100, copies = 3, salvage = 4,
}

local function notice(row)
  row:shuffle_in("hound", 1)
  row:shuffle_in("skeletons", 2)
end

local function map(elites)
  return {
    steps = 5, wide = 3, paths = 3, fights = 1, elites = elites, camps = 1, mix = 20,
    loud = { debug_vault = 1, debug_crypt = 1 }, quiet = { debug_market = 1, debug_surprise = 1 },
    camp = "debug_camp", elite = "debug_den", down = "debug_stairs",
    led_by = { "debug_first_elite", "debug_second_elite", "debug_third_elite" },
  }
end

local first = { "rats", "rats", "skeletons", "skeletons", "ghouls", "ogre",
                "unknown_memory", "unknown_memory", "unknown_memory", "chest", "chest", "quiet_corner" }
local second = { "rats", "skeletons", "skeletons", "ghouls", "ogre", "ogre",
                 "unknown_memory", "unknown_memory", "unknown_memory", "chest", "chest", "quiet_corner" }

delve {
  id = "debug_dungeon", name = "Debug Dungeon", text = "For tests",
  keeper = "bone_king", equipment = equipment, on_notice = notice,
  on_win = function(row, fight) row:gain_memories(fight.danger) end,
  levels = { { deck = first, map = map(1) }, { deck = second, map = map(2) } },
}

delve {
  id = "debug_rewards", name = "Debug Rewards", text = "For testing what you get for a fight",
  keeper = "bone_king", equipment = equipment, on_notice = notice,
  on_win = function(row, fight)
    row:gain_memories(fight.danger)
    row:offer_cards(3, 4)
  end,
  levels = { { deck = first, map = map(1) }, { deck = second, map = map(2) } },
}

delve {
  id = "debug_chapel", name = "Debug Chapel", text = "The same, with another Keeper",
  keeper = "abbess", equipment = equipment,
  on_notice = function(row)
    row:shuffle_in("hound", 1)
  end,
  on_win = function(row, fight) row:gain_memories(fight.danger) end,
  levels = { { deck = first, map = map(1) }, { deck = second, map = map(2) } },
}

delve {
  id = "debug_forge", name = "Debug Forge", text = "The same, with another Keeper",
  keeper = "furnace", equipment = equipment,
  on_notice = function(row)
    row:shuffle_in("hound", 1)
  end,
  on_win = function(row, fight) row:gain_memories(fight.danger) end,
  levels = { { deck = first, map = map(1) }, { deck = second, map = map(2) } },
}

-- Small fights, big ones and the Keeper are each a different kind of tough. A fight of 2 danger isn't
-- any of them.
delve_card {
  id = "debug_boss", name = "Debug Boss", kind = "keeper",
  enemies = { { "debug_ogre", "debug_rat", "debug_rat" } },
}
delve {
  id = "debug_uneven", name = "Debug Uneven", text = "For testing how tough fights are",
  keeper = "debug_boss", equipment = equipment, on_notice = notice,
  on_win = function(row, fight) row:gain_memories(fight.danger) end,
  fights = {
    { name = "Debug small fight", up_to = 1, gives = { apply("debug_small") } },
    { name = "Debug big fight", from = 3, gives = { apply("debug_big") } },
    { name = "Debug Keeper", keeper = true, gives = { apply("debug_boss") } },
  },
  levels = { { deck = first, map = map(1) }, { deck = second, map = map(2) } },
}

-- Stops with a stair on the way.

delve_stop {
  id = "debug_vault", name = "Debug Vault",
  on_open = { items { 2, 3, 3 }, threat { 10, 14, 18 } },
}

delve_stop {
  id = "debug_crypt", name = "Debug Crypt", guard = "ogre", on_arrive = { items { 2, 3, 3 } },
}

delve_stop {
  id = "debug_stairs", name = "Debug Stairs",
  on_arrive = { go_down() },
}

delve_stop { id = "debug_den", name = "Debug Den", on_arrive = { imbue_slot(1), offer_fragments(3) } }

-- A camp with a stair before it.
delve_stop {
  id = "debug_camp", name = "Debug Camp", picks = 1,
  offers = {
    { name = "Debug Sleep", does = { rest(), heal_part(50), clear_strain(2) } },
    { name = "Debug Star", price = function(offer) return 5 * offer.stars end, does = { add_star() } },
    { name = "Debug Forget", does = { forget_card() } },
  },
}

-- Quiet stops. You're there at once.

delve_stop {
  id = "debug_market", name = "Debug Market", quiet = true, on_arrive = { threat(1) },
  offers = {
    { name = "Debug Cards", price = 4, stock = "cards", count = 2 },
    { name = "Debug Items", price = 6, stock = "items", count = 2, owned = 100, swap = 2 },
    { name = "Debug Star", price = 5, most = 2, does = { add_star() } },
    { name = "Debug Equipment Slot", price = 7, does = { equipment_slot(1) } },
    { name = "Debug Imbue Slot", most = 5, limit = 2, price = function(offer) return 3 + 2 * offer.bought end, does = { imbue_slot(1) } },
  },
}

delve_stop { id = "debug_surprise", name = "Debug Surprise", quiet = true, on_arrive = { threat(1) }, one_of = { "debug_echo", "debug_shrine" } }

delve_stop {
  id = "debug_echo", name = "Debug Echo", quiet = true, picks = 1, text = "Something repeats itself",
  offers = {
    { name = "Debug Copy", does = { copy_fragment() } },
    { name = "Debug Listen", does = { memories(3) } },
  },
}

delve_stop { id = "debug_shrine", name = "Debug Shrine", quiet = true, on_arrive = { offer_fragments(3) } }

-- Something you pass that heals you, clears Strain and lets you catch your breath.
delve_card {
  id = "debug_corner", name = "Debug Corner", kind = "event",
  on_descend = { grow() },
  on_reach = { clear_strain { 2, 3, 4 }, heal { 6, 9, 12 }, catch_breath() },
}

-- And one that only gives back some of what this stair has cost you.
delve_card { id = "debug_refuge", name = "Debug Refuge", kind = "event", on_reach = { heal_lost(50) } }

-- Who leads a fight at the Debug Den.
delve_card {
  id = "debug_first_elite", name = "Debug First Elite", kind = "monster", classes = { "debug_first" },
  teams = { { "debug_giant_rat", "debug_rat" }, { "debug_giant_rat", "debug_rat" }, { "debug_giant_rat", "debug_rat" } },
  gains = { { apply("fierce") }, { apply("fierce") } },
}
delve_card {
  id = "debug_second_elite", name = "Debug Second Elite", kind = "monster", classes = { "debug_second" },
  teams = { { "debug_giant_rat", "debug_rat" }, { "debug_giant_rat", "debug_rat" }, { "debug_giant_rat", "debug_rat" } },
  gains = { { apply("fierce") }, { apply("fierce") } },
}
delve_card {
  id = "debug_third_elite", name = "Debug Third Elite", kind = "monster", classes = { "debug_third" },
  teams = { { "debug_giant_rat", "debug_rat" }, { "debug_giant_rat", "debug_rat" }, { "debug_giant_rat", "debug_rat" } },
  gains = { { apply("fierce") }, { apply("fierce") } },
}

-- Short test routes can separate encounters without changing health or loot.
delve_card { id = "debug_passage", name = "Debug Passage", kind = "event", on_reach = { catch_breath() } }

-- A fight with no item drop isolates the state carried between battles.
delve_card {
  id = "debug_pack", name = "Debug Pack", kind = "monster",
  teams = { { "debug_rat", "debug_rat" } },
  gains = { { apply("harrying") }, { apply("harrying") } },
}
