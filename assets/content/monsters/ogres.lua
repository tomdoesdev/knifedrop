-- The Ogre card, and who's in it.

-- "appears" is whether you could meet them yet.
delve_card {
  id = "ogre", name = "Ogre", kind = "monster", becomes = "hoard", on_held = { grow() },
  appears = function(threat_level) return threat_level >= 1 end,
  -- Stair teams at low, rising and high alert. The first two also form a mixed side.
  teams = {
    { "ogre", "goblin_slinger", "goblin" },
    { "ogre", "cutthroat", "goblin_slinger" },
    { "ogre", "cutthroat", "archer" },
  },
  enemies = {
    { "ogre", "goblin", "goblin_slinger", "goblin", "cutthroat" },
    { "ogre", "cutthroat", "goblin_slinger", "goblin", "goblin" },
    { "ogre", "goblin", "cutthroat", "goblin_slinger", "goblin_slinger" },
  },
  gains = { { apply("crushing") }, { apply("stability") } },
  merged = { "Ogre Brothers", "Ogre Clan" },
}

-- What fighting them beside another kind does to them.
delve_pair {
  id = "rats_ogre", name = "The Ogre throws rats at you",
  cards = { "rats", "ogre" },
  on = "ogre",
  gives = { apply("fierce", 3) },
}

delve_pair {
  id = "hound_ogre", name = "The Hound leads the pack",
  cards = { "hound", "ogre" },
  on = "ogre",
  gives = { apply("fierce", 2) },
}

enemy {
  id = "ogre", name = "Ogre", health = 66, fixed_start = true,
  plan = {
    { damage = 28, front = true, turns = 3, breaks = 42, winds_up = "raises its club" },
  },
}

-- The ones who follow an Ogre about, for what it drops.

enemy {
  id = "goblin", name = "Goblin", health = 10,
  plan = { { damage = 5, front = true }, { damage = 4, front = true, on_land = { retreat() } } },
}

enemy {
  id = "goblin_slinger", name = "Goblin Slinger", health = 9,
  plan = { { damage = 4, back = true }, { damage = 9, back = true, turns = 2, breaks = 8, winds_up = "swings its sling" } },
}

enemy {
  id = "cutthroat", name = "Cutthroat", health = 20,
  plan = { { damage = 8, front = true, on_hurting = { gain("bleeding") }, on_land = { retreat() } } },
}
