-- Where the paths on a level's map lead. What's in "on_arrive" happens when you get there,
-- and "on_open" is only if you choose to open it. "guard" waits in the last place of
-- the board before it.
--
-- "on_met" and "on_unmet" have something for each floor, from the top. "on_met" is what you
-- get for every floor that had what it asked for, once you've walked the board. "on_unmet" is
-- what everyone on the last floor starts with, for every one that didn't.

delve_stop {
  id = "camp", name = "Camp",
  on_met = { heal(5), clear_strain(1), experience(2) },
  on_arrive = { make_camp() },
}

delve_stop {
  id = "vault", name = "Vault",
  on_met = { experience(2), experience(2), offer_memory(3) },
  on_open = { items { 2, 3, 3 }, threat { 10, 14, 18 } },
}

delve_stop {
  id = "crypt", name = "Crypt", guard = "ogre", on_arrive = { items { 2, 3, 3 } },
  on_unmet = { apply("fierce", { 2, 3, 3 }), apply("mending", 2), apply("harrying") },
}

delve_stop {
  id = "stairs", name = "Stairs",
  on_met = { heal(6), clear_strain(1), heal(6) },
  on_arrive = { go_down() },
}
