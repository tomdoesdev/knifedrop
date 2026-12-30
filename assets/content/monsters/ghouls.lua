-- The Ghouls card, and who's in it.

delve_card {
  id = "ghouls", name = "Ghouls", kind = "monster", becomes = "trinket",
  -- Teams at low, rising and high threat. The first two also form a mixed side.
  teams = {
    { "ghoul", "crawler", "crawler" },
    { "ghoul", "gravedigger", "crawler" },
    { "ghoul", "archer", "gravedigger" },
  },
  gains = { { apply("harrying") }, { apply("crushing") } },
}

-- Block it, or it undoes your work.
enemy {
  id = "ghoul", name = "Ghoul", health = 32, fixed_start = true, auras = { leech = 4 },
  plan = {
    { damage = 9, front = true },
    { damage = 5, front = true, on_hurting = { add_card("fumble") } },
  },
}

-- Only a hand, but it won't let go.
enemy {
  id = "crawler", name = "Crawling Hand", health = 6,
  plan = { { damage = 3, front = true, on_hurting = { add_card("fumble") } } },
}
