-- Don't leave it half dead, don't count on breaking the big one, and don't get hit.
delve_card {
  id = "furnace", name = "The Furnace", kind = "keeper", enemies = { { "furnace", "cinder", "cinder" } },
  on_unmet = { apply("stoked", 3), apply("stability"), apply("scorching") },
}

enemy {
  id = "furnace", name = "Furnace", health = 63, fixed_start = true,
  plan = {
    { damage = 32, type = "fire", turns = 3, breaks = 38, winds_up = "draws a breath" },
  },
}

enemy {
  id = "cinder", name = "Cinder", health = 6, auras = { thorns = 1 },
  plan = { { damage = 3, front = true, type = "fire", on_hurting = { gain("burning", 2) } } },
}
