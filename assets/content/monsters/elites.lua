-- Elites are people you could have been. "led_by" in dungeons.lua supplies
-- the pool for a hidden elite. That slot grants its own reward in hidden.lua.
-- A pile naming a particular elite directly gets the same reward here.
--
-- An elite is always a level above the dungeon, so it always has the first list in "gains", and the second
-- on the last level. All names and numbers are examples.
local reward = { imbue_slot(1), offer_fragments(3) }

delve_card {
  id = "champion", name = "Fallen Champion", kind = "monster", classes = { "pugilist" }, on_past = reward,
  teams = { { "champion", "cutthroat" }, { "champion", "cutthroat" }, { "champion", "cutthroat", "goblin_slinger" } },
  gains = { { apply_one("fierce", 2) }, { apply_one("stability") } },
}

-- Quick hits that open you up, and then the one that counts.
enemy {
  id = "champion", name = "Fallen Champion", health = 52, fixed_start = true,
  plan = {
    { damage = 8, front = true, on_hurting = { gain("vulnerability", 3, "hit") } },
    { damage = 7, front = true, on_hurting = { add_card("daze") } },
    { damage = 24, front = true, turns = 2, breaks = 26, winds_up = "draws back a fist" },
  },
}

delve_card {
  id = "stormcaller", name = "Stormcaller", kind = "monster", classes = { "shaman" }, on_past = reward,
  teams = { { "skeleton_warrior", "stormcaller" }, { "skeleton_warrior", "stormcaller" }, { "skeleton_brute", "stormcaller", "drummer" } },
  gains = { { apply("mending", 2) }, { apply("protection", 1) } },
}

-- Safe behind a guard, and worse every turn you leave it there.
enemy {
  id = "stormcaller", name = "Stormcaller", health = 38,
  plan = {
    { damage = 7 },
    { prepare = "calls the rain", on_land = { apply_others("fierce", 2) } },
    { damage = 20, turns = 2, breaks = 18, winds_up = "raises both hands to the storm" },
  },
}

delve_card {
  id = "butcher", name = "Red Butcher", kind = "monster", classes = { "berserker" }, on_past = reward,
  teams = { { "butcher", "whelp" }, { "butcher", "whelp" }, { "butcher", "whelp", "whelp" } },
  gains = { { apply_one("fierce", 3) }, { apply("gnawing") } },
}

-- Every hit you don't block heals it, so don't let this one go on for long.
enemy {
  id = "butcher", name = "Red Butcher", health = 60, fixed_start = true, auras = { leech = 4 },
  plan = {
    { damage = 9, front = true, on_hurting = { gain("bleeding", 2) } },
    { damage = 12, front = true },
    { damage = 18, front = true, turns = 2, breaks = 28, winds_up = "lifts the cleaver" },
  },
}

delve_card {
  id = "poacher", name = "Poacher", kind = "monster", classes = { "trapper" }, on_past = reward,
  teams = { { "hound", "poacher" }, { "hound", "poacher" }, { "hound", "stalker", "poacher" } },
  gains = { { apply_one("fierce", 2) }, { apply("harrying") } },
}

-- Fumbles and wounds from the back of the line, while the hound keeps you busy.
enemy {
  id = "poacher", name = "Poacher", health = 36,
  plan = {
    { damage = 6, back = true, on_hurting = { gain("bleeding", 2) } },
    { prepare = "lays a snare", on_land = { add_card("fumble") } },
    { damage = 19, back = true, turns = 2, breaks = 16, winds_up = "takes careful aim" },
  },
}
