-- Who you fight. All names and numbers are examples.
--
-- "turns" is how long a step takes to land, or one if it's left out. A slow one
-- also says how much damage "breaks" it, and what it looks like as it "winds_up".
--
-- "on_hurting" is what else happens if any damage gets past your block, and "on_land" is
-- what happens either way. "auras" are ones it always has. docs/content.md has everything that can go in those lists.

enemy {
  id = "skeleton", name = "Skeleton", health = 18,
  plan = {
    { damage = 8, front = true },
    { damage = 14, front = true, turns = 2, breaks = 14, winds_up = "draws back its sword" },
    { damage = 5, front = true, on_hurting = { add_card("daze") } },
  },
}

-- That one's what gets raised. These are the ones who've been dead for a while, and each has
-- a job: two to hold the front, and two worth getting to at the back.

enemy {
  id = "skeleton_warrior", name = "Skeleton Warrior", health = 10, auras = { "taunting" },
  plan = {
    { damage = 5, front = true },
    { damage = 9, front = true, turns = 2, breaks = 8, winds_up = "raises its sword" },
  },
}

enemy {
  id = "skeleton_brute", name = "Skeleton Brute", health = 16,
  plan = {
    { damage = 14, front = true, turns = 3, breaks = 13, winds_up = "hefts its maul" },
    { damage = 6, front = true },
  },
}

-- Break it, or everyone else gets put back together.
enemy {
  id = "skeleton_mage", name = "Skeleton Mage", health = 8,
  plan = {
    { prepare = "mutters over the bones", turns = 2, breaks = 7, winds_up = "gathers a cold light", on_land = { apply_others("mended") } },
    { damage = 4, on_hurting = { gain("off_balance") } },
  },
}

enemy {
  id = "archer", name = "Skeleton Archer", health = 12,
  plan = {
    { damage = 5 },
    { damage = 12, turns = 2, breaks = 9, winds_up = "takes aim" },
  },
}

enemy {
  id = "cutthroat", name = "Cutthroat", health = 14,
  plan = { { damage = 7, front = true, on_hurting = { gain("bleeding") }, on_land = { retreat() } } },
}

enemy {
  id = "ogre", name = "Ogre", health = 46, fixed_start = true,
  plan = {
    { damage = 24, front = true, turns = 3, breaks = 30, winds_up = "raises its club" },
  },
}

-- The ones who follow an Ogre about, for what it drops.

enemy {
  id = "goblin", name = "Goblin", health = 8,
  plan = { { damage = 4, front = true }, { damage = 3, front = true, on_land = { retreat() } } },
}

enemy {
  id = "goblin_slinger", name = "Goblin Slinger", health = 7,
  plan = { { damage = 3 }, { damage = 7, turns = 2, breaks = 6, winds_up = "whirls its sling" } },
}

-- Every other enemy hits harder, for as long as this one lives.
enemy {
  id = "drummer", name = "Drummer", health = 12, fixed_start = true,
  plan = {
    { prepare = "beats a drum", on_land = { apply_others("inspired") } },
    { damage = 4 },
  },
}

-- This one thinks.
enemy {
  id = "stalker", name = "Stalker", health = 16,
  plan = {
    { name = "pounce", damage = 14, front = true },
    { name = "circle", damage = 4 },
  },
  choose = function(game, me)
    if game.locked > 0 then return "pounce" end
    return "circle"
  end,
}

-- Leave this one alone, and there's always another Skeleton Warrior.
enemy {
  id = "gravedigger", name = "Gravedigger", health = 16, fixed_start = true,
  plan = {
    { prepare = "digs up a grave", turns = 2, breaks = 12, winds_up = "starts digging", on_land = { summon("skeleton_warrior") } },
    { damage = 5, on_hurting = { gain("hexed") } },
  },
}

-- Block it, or it undoes your work.
enemy {
  id = "ghoul", name = "Ghoul", health = 22, fixed_start = true,
  plan = {
    { damage = 7, front = true, on_hurting = { mend(size) } },
    { damage = 4, front = true, on_hurting = { add_card("fumble") } },
  },
}

-- Only a hand, but it won't let go.
enemy { id = "crawler", name = "Crawling Hand", health = 6, plan = { { damage = 2, front = true, on_hurting = { add_card("fumble") } } } }

enemy { id = "rat", name = "Rat", health = 6, plan = { { damage = 3, front = true } } }

enemy {
  id = "giant_rat", name = "Giant Rat", health = 12,
  plan = { { damage = 5, front = true }, { damage = 4, front = true, on_hurting = { gain("bleeding") } } },
}
enemy { id = "plague_rat", name = "Plague Rat", health = 5, plan = { { damage = 2, front = true, on_hurting = { gain("off_balance") } } } }

-- It stays at the back, and there are always more on the way.
enemy {
  id = "brood_rat", name = "Brood Rat", health = 8, fixed_start = true,
  plan = {
    { prepare = "calls its litter", turns = 2, breaks = 7, winds_up = "starts to squeal", on_land = { summon("rat") } },
    { damage = 2 },
  },
}

enemy {
  id = "hound", name = "Keeper's Hound", health = 13,
  plan = { { damage = 6, front = true }, { damage = 4, front = true, on_hurting = { gain("bleeding") } } },
}

enemy { id = "whelp", name = "Whelp", health = 7, plan = { { damage = 3, front = true } } }

-- The Keepers. Each is a different kind of problem, and none of them is ever alone. The
-- Bone King has the skeletons.

enemy { id = "drowned", name = "Drowned Sister", health = 7, plan = { { damage = 3, front = true }, { damage = 2, front = true, on_hurting = { add_card("daze") } } } }
enemy { id = "cinder", name = "Cinder", health = 6, plan = { { damage = 3, front = true, on_hurting = { gain("burning") } } } }

enemy {
  id = "bone_king", name = "Bone King", health = 45, fixed_start = true,
  plan = {
    { prepare = "raises his sceptre", on_land = { summon("skeleton") } },
    { damage = 20, turns = 2, breaks = 22, winds_up = "lifts his axe" },
    { damage = 8, on_hurting = { add_card("daze") } },
  },
}

enemy {
  id = "abbess", name = "Drowned Abbess", health = 42, fixed_start = true,
  plan = {
    { damage = 8, on_hurting = { gain("hexed") } },
    { prepare = "lets the water rise", turns = 2, breaks = 20, winds_up = "calls to the water", on_land = { add_card("strain") } },
    { damage = 13 },
  },
}

enemy {
  id = "furnace", name = "Furnace", health = 63, fixed_start = true,
  plan = {
    { damage = 32, turns = 3, breaks = 38, winds_up = "draws a breath" },
  },
}
