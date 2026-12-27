delve_card {
  id = "bone_king", name = "The Bone King", kind = "keeper", tags = { "undead" }, enemies = { { "bone_king", "skeleton_warrior", "archer" } },
}

enemy {
  id = "bone_king", name = "Bone King", health = 65, fixed_start = true,
  plan = {
    { prepare = "raises his sceptre", on_land = { summon("skeleton") } },
    { damage = 24, turns = 2, breaks = 31, winds_up = "lifts his axe" },
    { damage = 10, on_hurting = { add_card("daze") } },
  },
}
