-- The Keepers are each a different kind of problem, and none of them is ever alone. What one
-- has in "on_unmet" makes more of how he already fights, and every one of the three asks
-- something different of you. This one has the skeletons, in monsters/skeletons.lua.

-- Beat everyone at once, don't let the axe land, and don't get hit.
delve_card {
  id = "bone_king", name = "The Bone King", kind = "keeper", tags = { "undead" }, enemies = { { "bone_king", "skeleton_warrior", "archer" } },
  on_unmet = { apply("undying"), apply("looming", 6), apply("crushing") },
}

enemy {
  id = "bone_king", name = "Bone King", health = 65, fixed_start = true,
  plan = {
    { prepare = "raises his sceptre", on_land = { summon("skeleton") } },
    { damage = 24, turns = 2, breaks = 31, winds_up = "lifts his axe" },
    { damage = 10, on_hurting = { add_card("daze") } },
  },
}
