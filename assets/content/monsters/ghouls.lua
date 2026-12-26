-- The Ghouls card, and who's in it.

delve_card {
  id = "ghouls", name = "Ghouls", kind = "monster", tags = { "undead" }, becomes = "trinket", on_held = { grow() },
  -- Stair teams at low, rising and high alert. The first two also form a mixed side.
  teams = {
    { "ghoul", "crawler", "crawler" },
    { "ghoul", "gravedigger", "crawler" },
    { "ghoul", "archer", "gravedigger" },
  },
  enemies = {
    { "ghoul", "crawler", "crawler", "ghoul", "gravedigger" },
    { "ghoul", "crawler", "gravedigger", "crawler", "ghoul" },
    { "ghoul", "skeleton_warrior", "crawler", "crawler", "archer" },
  },
  gains = { { apply("harrying") }, { apply("crushing") } },
  merged = { "Ghoul Pack", "Ghoul Feast" },
}

-- What fighting them beside another kind does to them.
delve_pair {
  id = "hound_ghouls", name = "The Hound leads the pack",
  cards = { "hound", "ghouls" },
  on = "ghouls",
  gives = { apply("fierce", 2) },
}

delve_pair {
  id = "ghouls_bones", name = "The ghouls gnaw on the bones",
  cards = { "ghouls", "skeletons" },
  on = "ghouls",
  gives = { apply("mending", 2) },
}

-- Block it, or it undoes your work.
enemy {
  id = "ghoul", name = "Ghoul", health = 22, fixed_start = true, auras = { leech = 4 },
  plan = {
    { damage = 7, front = true },
    { damage = 4, front = true, on_hurting = { add_card("fumble") } },
  },
}

-- Only a hand, but it won't let go.
enemy {
  id = "crawler", name = "Crawling Hand", health = 6,
  plan = { { damage = 2, front = true, on_hurting = { add_card("fumble") } } },
}
