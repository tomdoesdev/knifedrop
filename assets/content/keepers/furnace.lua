-- Don't leave it half dead, don't count on breaking the big one, and don't get hit.
delve_card {
  id = "furnace", name = "The Furnace", kind = "keeper", enemies = { { "furnace", "cinder", "cinder" } },
  on_unmet = { apply("stoked", 3), apply("stability"), apply("scorching") },
}

enemy {
  id = "furnace", name = "Furnace", health = 88, fixed_start = true,
  plan = {
    { damage = 38, type = "fire", turns = 3, breaks = 53, winds_up = "breathes in" },
  },
}

enemy {
  id = "cinder", name = "Cinder", health = 8, auras = { thorns = 1 },
  plan = { { damage = 4, front = true, type = "fire", on_hurting = { gain("burning", 2) } } },
}
