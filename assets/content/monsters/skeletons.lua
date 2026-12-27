-- The Skeletons card, and who's in it.

delve_card {
  id = "skeletons", name = "Skeletons", kind = "monster", tags = { "undead" }, on_held = { grow() },
  -- Stair teams at low, rising and high alert. The first two also form a mixed side.
  teams = {
    { "skeleton_warrior", "archer", "skeleton_warrior" },
    { "skeleton_warrior", "skeleton_mage", "skeleton_brute" },
    { "skeleton_brute", "drummer", "archer" },
  },
  enemies = {
    { "skeleton_warrior", "skeleton_brute", "skeleton_mage", "skeleton_warrior", "archer" },
    { "skeleton_warrior", "skeleton_warrior", "archer", "skeleton_brute", "skeleton_mage" },
    { "skeleton_warrior", "archer", "skeleton_mage", "skeleton_warrior", "drummer" },
    { "skeleton_warrior", "skeleton_warrior", "drummer", "archer", "skeleton_brute" },
    { "skeleton_warrior", "archer", "gravedigger", "skeleton_warrior", "skeleton_brute" },
  },
  gains = { { apply("mending", 2) }, { apply("undying") } },
  merged = { "Skeleton Patrol", "Skeleton Legion" },
}

-- What fighting them beside another kind does to them.
delve_pair {
  id = "rats_bones", name = "The rats drag the bones back",
  cards = { "rats", "skeletons" },
  on = "skeletons",
  gives = { apply("mending", 2) },
}

delve_pair {
  id = "hound_bones", name = "The Hound leads the pack",
  cards = { "hound", "skeletons" },
  on = "skeletons",
  gives = { apply("fierce", 2) },
}

-- This one's what the Bone King raises.
enemy {
  id = "skeleton", name = "Skeleton", health = 25,
  plan = {
    { damage = 9, front = true },
    { damage = 17, front = true, turns = 2, breaks = 20, winds_up = "draws back its sword" },
    { damage = 6, front = true, on_hurting = { add_card("daze") } },
  },
}

-- These are the ones who've been dead for a while, and each has a job: two to hold the front,
-- and two worth getting to at the back.

-- Get past it, or get rid of it, to hurt whoever's behind.
enemy {
  id = "skeleton_warrior", name = "Skeleton Warrior", health = 15, auras = { "taunting" },
  plan = {
    { damage = 6, front = true },
    { damage = 11, front = true, turns = 2, breaks = 12, winds_up = "raises its sword" },
  },
}

-- Nobody can protect anyone while they're off balance or losing a turn. So break its move or Stun it,
-- and you open up everyone behind.
effect {
  id = "sheltering", name = "Sheltering",
  text = "hits on anyone behind it do {n}% less damage, unless it's off balance or Stunned",
  before_hit_behind = function(game, me, hit) return math.floor(hit.size * hit.amount / 100) end,
  signs = { "others > block" },
}
aura { id = "taunting", name = "Taunting", effects = { sheltering = 75 } }

enemy {
  id = "skeleton_brute", name = "Skeleton Brute", health = 24,
  plan = {
    { damage = 17, front = true, turns = 3, breaks = 19, winds_up = "lifts its heavy hammer" },
    { damage = 7, front = true },
  },
}

-- Break it, or everyone else gets put back together.
enemy {
  id = "skeleton_mage", name = "Skeleton Mage", health = 11,
  plan = {
    { prepare = "chants over the bones", back = true, turns = 2, breaks = 10, winds_up = "gathers a cold light", on_land = { apply_others("mending", 3, 2) } },
    { damage = 5, back = true, on_hurting = { gain("vulnerability", 3, "hit") } },
  },
}

enemy {
  id = "archer", name = "Skeleton Archer", health = 16,
  plan = {
    { damage = 6, back = true },
    { damage = 14, back = true, turns = 2, breaks = 13, winds_up = "takes aim" },
  },
}

-- Every other enemy hits harder, for as long as this one lives. Break its drumming or Stun it, and
-- they lose that until it recovers. When it stops for good, it throws them off.
enemy {
  id = "drummer", name = "Drummer", health = 16, fixed_start = true, on_death = { apply_others("vulnerability", 3, "hit") },
  plan = {
    { prepare = "beats a drum", turns = 2, breaks = 10, winds_up = "raises its drumsticks", on_land = { apply_others("fierce", 2, "death") } },
    { damage = 5 },
  },
}

-- Leave this one alone, and there's always another Skeleton Warrior.
enemy {
  id = "gravedigger", name = "Gravedigger", health = 22, fixed_start = true,
  plan = {
    { prepare = "digs up a grave", turns = 2, breaks = 17, winds_up = "starts digging", on_land = { summon("skeleton_warrior") } },
    { damage = 6, on_hurting = { gain("vulnerability", 1, "rest") } },
  },
}
