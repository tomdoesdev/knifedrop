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

local first = { "rats", "rats", "skeletons", "skeletons", "ghouls", "ogre",
                "unknown_memory", "unknown_memory", "unknown_memory", "chest", "chest", "quiet_corner",
                "debug_elite", "debug_market", "debug_surprise", "debug_vault" }
local second = { "rats", "skeletons", "skeletons", "ghouls", "ogre", "ogre",
                 "unknown_memory", "unknown_memory", "unknown_memory", "chest", "chest", "quiet_corner",
                 "debug_elite", "debug_market", "debug_surprise", "debug_vault" }

-- What each level is made of. Most dungeons here share these.
local levels = {
  {
    deck = first,
    grids = { count = 2, starts = 3, paths = 5, ends = "debug_camp",
              led_by = { "debug_first_elite", "debug_second_elite", "debug_third_elite" } },
  },
  {
    deck = second,
    grids = { count = 3, starts = 3, paths = 5, ends = "debug_camp",
              led_by = { "debug_first_elite", "debug_second_elite", "debug_third_elite" } },
  },
}

delve {
  id = "debug_dungeon", name = "Debug Dungeon", text = "For tests",
  keeper = "bone_king", equipment = equipment, on_notice = notice,
  on_win = function(row, fight) row:gain_memories(fight.danger) end,
  levels = levels,
}

delve {
  id = "debug_rewards", name = "Debug Rewards", text = "For testing what you get for a fight",
  keeper = "bone_king", equipment = equipment, on_notice = notice,
  on_win = function(row, fight)
    row:gain_memories(fight.danger)
    row:offer_cards(3, 4)
  end,
  levels = levels,
}

delve {
  id = "debug_chapel", name = "Debug Chapel", text = "The same, with another Keeper",
  keeper = "abbess", equipment = equipment,
  on_notice = function(row)
    row:shuffle_in("hound", 1)
  end,
  on_win = function(row, fight) row:gain_memories(fight.danger) end,
  levels = levels,
}

delve {
  id = "debug_forge", name = "Debug Forge", text = "The same, with another Keeper",
  keeper = "furnace", equipment = equipment,
  on_notice = function(row)
    row:shuffle_in("hound", 1)
  end,
  on_win = function(row, fight) row:gain_memories(fight.danger) end,
  levels = levels,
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
  levels = levels,
}

-- Hidden fights, and grids where rests and elites only start on the third row. The first 2 fights are always Debug Packs, and small ones only get tough after those.
delve_card {
  id = "debug_fight", name = "Debug Fight", kind = "monster", hidden = true, on_held = { grow() },
}
delve {
  id = "debug_hidden", name = "Debug Hidden", text = "For testing fights that hide who's there",
  keeper = "debug_boss", equipment = equipment, on_notice = function(row) row:shuffle_in("debug_fight", 1) end,
  on_win = function(row, fight) row:gain_memories(fight.danger) end,
  early = { fights = 2, meets = { "debug_pack" } },
  fights = { { name = "Debug small fight", up_to = 1, after = 2, gives = { apply("debug_small") } } },
  levels = {
    {
      deck = { "debug_fight", "debug_fight", "debug_fight", "unknown_memory", "unknown_memory", "chest", "debug_corner", "debug_market", "debug_elite" },
      meets = { "debug_crowd" },
      grids = { count = 2, starts = 3, paths = 5, led_by = { "debug_second_elite" }, ends = "debug_camp" },
    },
  },
}

-- Stops.

delve_stop {
  id = "debug_vault", name = "Debug Vault", picks = 1,
  offers = { { name = "Debug Open", does = { items { 2, 3, 3 }, threat { 10, 14, 18 } } } },
}

delve_stop {
  id = "debug_camp", name = "Debug Camp", picks = 1,
  offers = {
    { name = "Debug Sleep", does = { rest(), heal_part(50) } },
    { name = "Debug Star", price = function(offer) return 5 * offer.stars end, does = { add_star() } },
    { name = "Debug Forget", does = { forget_card() } },
  },
}

delve_stop {
  id = "debug_market", name = "Debug Market", on_arrive = { threat(1) },
  offers = {
    { name = "Debug Cards", price = 4, stock = "cards", count = 2 },
    { name = "Debug Items", price = 6, stock = "items", count = 2, owned = 100, swap = 2 },
    { name = "Debug Star", price = 5, most = 2, does = { add_star() } },
    { name = "Debug Equipment Slot", price = 7, does = { equipment_slot(1) } },
    { name = "Debug Imbue Slot", most = 5, limit = 2, price = function(offer) return 3 + 2 * offer.bought end, does = { imbue_slot(1) } },
  },
}

delve_stop { id = "debug_surprise", name = "Debug Surprise", on_arrive = { threat(1) }, one_of = { "debug_echo", "debug_shrine" } }

delve_stop {
  id = "debug_echo", name = "Debug Echo", picks = 1, text = "Something repeats itself",
  offers = {
    { name = "Debug Copy", does = { copy_fragment() } },
    { name = "Debug Listen", does = { memories(3) } },
  },
}

delve_stop { id = "debug_shrine", name = "Debug Shrine", on_arrive = { offer_fragments(3) } }

-- Something you pass that heals you and lets you catch your breath.
delve_card {
  id = "debug_corner", name = "Debug Corner", kind = "event", from_row = 3,
  on_descend = { grow() },
  on_reach = { heal { 6, 9, 12 }, catch_breath() },
}

-- And one that only gives back some of what this stair has cost you.
delve_card { id = "debug_refuge", name = "Debug Refuge", kind = "event", on_reach = { heal_lost(50) } }

-- Elites. A Debug Elite turns out to be one of the others, and then you get what it promised, instead of
-- what theirs would be.
delve_card { id = "debug_elite", name = "Debug Elite", kind = "monster", hidden = true, elite = true, from_row = 3, on_past = { imbue_slot(1), offer_fragments(3) } }
delve_card {
  id = "debug_first_elite", name = "Debug First Elite", kind = "monster", classes = { "debug_first" },
  teams = { { "debug_giant_rat", "debug_rat" }, { "debug_giant_rat", "debug_rat" }, { "debug_giant_rat", "debug_rat" } },
  gains = { { apply("fierce") }, { apply("fierce") } },
  on_past = { imbue_slot(1), offer_fragments(3) },
  on_past = { imbue_slot(1), offer_fragments(3) },
}
delve_card {
  id = "debug_second_elite", name = "Debug Second Elite", kind = "monster", classes = { "debug_second" },
  teams = { { "debug_giant_rat", "debug_rat" }, { "debug_giant_rat", "debug_rat" }, { "debug_giant_rat", "debug_rat" } },
  gains = { { apply("fierce") }, { apply("fierce") } },
  on_past = { imbue_slot(1), offer_fragments(3) },
  on_past = { imbue_slot(1), offer_fragments(3) },
}
delve_card {
  id = "debug_third_elite", name = "Debug Third Elite", kind = "monster", classes = { "debug_third" },
  teams = { { "debug_giant_rat", "debug_rat" }, { "debug_giant_rat", "debug_rat" }, { "debug_giant_rat", "debug_rat" } },
  gains = { { apply("fierce") }, { apply("fierce") } },
  on_past = { imbue_slot(1), offer_fragments(3) },
  on_past = { imbue_slot(1), offer_fragments(3) },
}

-- Short test routes can separate encounters without changing health or loot.
delve_card { id = "debug_passage", name = "Debug Passage", kind = "event", on_reach = { catch_breath() } }

-- A fight with no item drop isolates the state carried between battles.
delve_card {
  id = "debug_pack", name = "Debug Pack", kind = "monster",
  teams = { { "debug_rat", "debug_rat" } },
  gains = { { apply("debug_harrying") }, { apply("debug_harrying") } },
}

-- Who you meet at a Debug Fight later on, so you can tell them from a Debug Pack.
delve_card {
  id = "debug_crowd", name = "Debug Crowd", kind = "monster",
  teams = { { "debug_giant_rat", "debug_giant_rat" } },
  gains = { { apply("debug_harrying") }, { apply("debug_harrying") } },
}
