-- Monsters for tests. They don't change when you tune the real ones, so a test can count on their
-- health and what they do. None of them ship with the game.

enemy { id = "debug_rat", name = "Debug Rat", health = 6, plan = { { damage = 3, front = true } } }

enemy {
  id = "debug_giant_rat", name = "Debug Giant Rat", health = 12,
  plan = { { damage = 5, front = true }, { damage = 4, front = true, on_hurting = { gain("bleeding") } } },
}

enemy {
  id = "debug_plague_rat", name = "Debug Plague Rat", health = 5,
  plan = { { damage = 2, front = true, on_hurting = { gain("vulnerability", 3, "hit") } } },
}

enemy {
  id = "debug_brood_rat", name = "Debug Brood Rat", health = 8, fixed_start = true,
  plan = {
    { prepare = "calls its young", turns = 2, breaks = 7, winds_up = "starts to squeal", on_land = { summon("debug_rat") } },
    { damage = 2 },
  },
}

enemy {
  id = "debug_hound", name = "Debug Keeper's Hound", health = 13,
  plan = { { damage = 6, front = true }, { damage = 4, front = true, on_hurting = { gain("bleeding") } } },
}

enemy { id = "debug_whelp", name = "Debug Whelp", health = 7, plan = { { damage = 3, front = true } } }

enemy {
  id = "debug_stalker", name = "Debug Stalker", health = 16,
  plan = {
    { name = "pounce", damage = 14, front = true, on_hurting = { gain("torment", 1, 2) } },
    { name = "circle", damage = 4 },
  },
  choose = function(game, me)
    if game.locked > 0 then return "pounce" end
    return "circle"
  end,
}

enemy {
  id = "debug_ghoul", name = "Debug Ghoul", health = 22, fixed_start = true, auras = { leech = 4 },
  plan = {
    { damage = 7, front = true },
    { damage = 4, front = true, on_hurting = { add_card("fumble") } },
  },
}

enemy {
  id = "debug_crawler", name = "Debug Crawling Hand", health = 6,
  plan = { { damage = 2, front = true, on_hurting = { add_card("fumble") } } },
}

enemy {
  id = "debug_skeleton", name = "Debug Skeleton", health = 18,
  plan = {
    { damage = 8, front = true },
    { damage = 14, front = true, turns = 2, breaks = 14, winds_up = "draws back its sword" },
    { damage = 5, front = true, on_hurting = { add_card("daze") } },
  },
}

enemy {
  id = "debug_skeleton_warrior", name = "Debug Skeleton Warrior", health = 10, auras = { "taunting" },
  plan = {
    { damage = 5, front = true },
    { damage = 9, front = true, turns = 2, breaks = 8, winds_up = "raises its sword" },
  },
}

enemy {
  id = "debug_skeleton_brute", name = "Debug Skeleton Brute", health = 16,
  plan = {
    { damage = 14, front = true, turns = 3, breaks = 13, winds_up = "lifts its heavy hammer" },
    { damage = 6, front = true },
  },
}

enemy {
  id = "debug_skeleton_mage", name = "Debug Skeleton Mage", health = 8,
  plan = {
    { prepare = "chants over the bones", back = true, turns = 2, breaks = 7, winds_up = "gathers a cold light", on_land = { apply_others("mending", 3, 2) } },
    { damage = 4, back = true, on_hurting = { gain("vulnerability", 3, "hit") } },
  },
}

enemy {
  id = "debug_archer", name = "Debug Skeleton Archer", health = 12,
  plan = {
    { damage = 5, back = true },
    { damage = 12, back = true, turns = 2, breaks = 9, winds_up = "takes aim" },
  },
}

enemy {
  id = "debug_drummer", name = "Debug Drummer", health = 12, fixed_start = true, on_death = { apply_others("vulnerability", 3, "hit") },
  plan = {
    { prepare = "beats a drum", on_land = { apply_others("fierce", 2, "death") } },
    { damage = 4 },
  },
}

-- It does nothing else, so there's always a drumming to break.
enemy {
  id = "debug_slow_drummer", name = "Debug Slow Drummer", health = 40,
  plan = {
    { prepare = "beats a drum", turns = 2, breaks = 6, winds_up = "raises its sticks", on_land = { apply_others("fierce", 2, "death") } },
  },
}

enemy {
  id = "debug_gravedigger", name = "Debug Gravedigger", health = 16, fixed_start = true,
  plan = {
    { prepare = "digs up a grave", turns = 2, breaks = 12, winds_up = "starts digging", on_land = { summon("debug_skeleton_warrior") } },
    { damage = 5, on_hurting = { gain("vulnerability", 1, "rest") } },
  },
}

enemy {
  id = "debug_ogre", name = "Debug Ogre", health = 46, fixed_start = true,
  plan = {
    { damage = 24, front = true, turns = 3, breaks = 30, winds_up = "raises its club" },
  },
}

enemy {
  id = "debug_goblin", name = "Debug Goblin", health = 8,
  plan = { { damage = 4, front = true }, { damage = 3, front = true, on_land = { retreat() } } },
}

enemy {
  id = "debug_goblin_slinger", name = "Debug Goblin Slinger", health = 7,
  plan = { { damage = 3, back = true }, { damage = 7, back = true, turns = 2, breaks = 6, winds_up = "swings its sling" } },
}

enemy {
  id = "debug_cutthroat", name = "Debug Cutthroat", health = 14,
  plan = { { damage = 7, front = true, on_hurting = { gain("bleeding") }, on_land = { retreat() } } },
}

enemy {
  id = "debug_bone_king", name = "Debug Bone King", health = 45, fixed_start = true,
  plan = {
    { prepare = "raises his sceptre", on_land = { summon("debug_skeleton") } },
    { damage = 20, turns = 2, breaks = 22, winds_up = "lifts his axe" },
    { damage = 8, on_hurting = { add_card("daze") } },
  },
}

enemy {
  id = "debug_abbess", name = "Debug Drowned Abbess", health = 42, fixed_start = true,
  plan = {
    { damage = 8, on_hurting = { gain("vulnerability", 1, "rest") } },
    { prepare = "lets the water rise", turns = 2, breaks = 20, winds_up = "calls to the water", on_land = { add_card("strain"), apply_others("aegis") } },
    { damage = 13 },
  },
}

enemy {
  id = "debug_drowned", name = "Debug Drowned Sister", health = 7,
  plan = { { damage = 3, front = true }, { damage = 2, front = true, on_hurting = { add_card("daze") } } },
}

enemy {
  id = "debug_furnace", name = "Debug Furnace", health = 63, fixed_start = true,
  plan = {
    { damage = 32, type = "fire", turns = 3, breaks = 38, winds_up = "breathes in" },
  },
}

enemy {
  id = "debug_cinder", name = "Debug Cinder", health = 6, auras = { thorns = 1 },
  plan = { { damage = 3, front = true, type = "fire", on_hurting = { gain("debug_cinder_burn", 2) } } },
}

-- It guards whoever's worth the most, and then gets a slow swing ready while the guard holds.
enemy {
  id = "debug_guardian", name = "Debug Guardian", health = 20,
  plan = {
    { name = "guard", prepare = "yells at you", on_land = { guard("debug_guarded") } },
    { name = "swing", damage = 9, front = true, turns = 2, breaks = 8, winds_up = "raises its sword" },
    { name = "hit", damage = 5, front = true },
  },
  choose = function(game, me)
    if me.last == "guard" then return "swing" end
    if game:can_guard(me) and not game:is_guarding(me) then return "guard" end
    return "hit"
  end,
}

enemy { id = "debug_treasure", name = "Debug Treasure", health = 30, worth = 3, plan = { { damage = 1 } } }
enemy { id = "debug_trinket", name = "Debug Trinket", health = 10, worth = 2, plan = { { damage = 1 } } }
enemy { id = "debug_worthless", name = "Debug Worthless", health = 5, worth = 0, plan = { { damage = 1 } } }
