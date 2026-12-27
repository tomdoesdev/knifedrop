-- Each alert tier has a team. Levels 2 and 3 add the listed bonuses.

delve_card {
  id = "rats", name = "Rats", kind = "monster", becomes = "trinket", on_held = { grow() },
  -- Stair teams at low, rising and high alert. The first two also form a mixed side.
  teams = {
    { "rat", "giant_rat", "rat" },
    { "rat", "plague_rat", "giant_rat" },
    { "giant_rat", "plague_rat", "brood_rat" },
  },
  gains = { { apply("gnawing") }, { apply("grasping") } },
}

-- What fighting them beside another kind does to them.
delve_pair {
  id = "hound_rats", name = "The Hound leads the pack",
  cards = { "hound", "rats" },
  on = "rats",
  gives = { apply("fierce", 2) },
}

enemy { id = "rat", name = "Rat", health = 6, plan = { { damage = 4, front = true } } }

enemy {
  id = "giant_rat", name = "Giant Rat", health = 17,
  plan = { { damage = 6, front = true }, { damage = 5, front = true, on_hurting = { gain("bleeding") } } },
}

enemy {
  id = "plague_rat", name = "Plague Rat", health = 6,
  plan = { { damage = 3, front = true, on_hurting = { gain("vulnerability", 3, "hit") } } },
}

-- It stays at the back, and there are always more on the way.
enemy {
  id = "brood_rat", name = "Brood Rat", health = 11, fixed_start = true,
  plan = {
    { prepare = "calls its young", turns = 2, breaks = 10, winds_up = "starts to squeal", on_land = { summon("rat") } },
    { damage = 3 },
  },
}
