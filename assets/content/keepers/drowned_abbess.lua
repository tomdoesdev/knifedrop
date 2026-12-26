-- Finish it quickly, hit harder than she heals, and don't get hit.
delve_card {
  id = "abbess", name = "The Drowned Abbess", kind = "keeper", tags = { "undead" }, enemies = { { "abbess", "drowned", "drowned" } },
  on_unmet = { apply("on_edge"), apply("mending", 3), apply("grasping") },
}

enemy {
  id = "abbess", name = "Drowned Abbess", health = 42, fixed_start = true,
  plan = {
    { damage = 8, on_hurting = { gain("vulnerability", 1, "rest") } },
    { prepare = "lets the water rise", turns = 2, breaks = 20, winds_up = "calls to the water", on_land = { add_card("strain"), apply_others("aegis") } },
    { damage = 13 },
  },
}

enemy {
  id = "drowned", name = "Drowned Sister", health = 7,
  plan = { { damage = 3, front = true }, { damage = 2, front = true, on_hurting = { add_card("daze") } } },
}
