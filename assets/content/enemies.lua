-- Who you fight. All names and numbers are examples.
--
-- "turns" is how long a step takes to land, or one if it's left out. A slow one
-- also says how much damage "breaks" it, and what it looks like as it "winds_up".
--
-- "on_hurting" is what else happens if any damage gets past your block, and "on_land" is
-- what happens either way. docs/content.md has everything that can go in those lists.

enemy {
  id = "skeleton", name = "Skeleton", health = 18,
  plan = {
    { damage = 8, front = true },
    { damage = 14, front = true, turns = 2, breaks = 14, winds_up = "draws back its sword" },
    { damage = 5, front = true, on_hurting = { add_card("daze") } },
  },
}

enemy {
  id = "archer", name = "Archer", health = 12,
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

-- Nothing in the board brings these four yet, but they show what enemies can do.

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

-- Leave this one alone and there's always another Skeleton.
enemy {
  id = "gravedigger", name = "Gravedigger", health = 16, fixed_start = true,
  plan = {
    { prepare = "digs up a grave", on_land = { summon("skeleton") } },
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

enemy { id = "rat", name = "Rat", health = 6, plan = { { damage = 3, front = true } } }

enemy {
  id = "hound", name = "Keeper's Hound", health = 13,
  plan = { { damage = 6, front = true }, { damage = 4, front = true, on_hurting = { gain("bleeding") } } },
}

-- The Keepers. Each is a different kind of problem.

enemy {
  id = "bone_king", name = "Bone King", health = 60, fixed_start = true,
  plan = {
    { prepare = "raises his sceptre", on_land = { summon("skeleton") } },
    { damage = 20, turns = 2, breaks = 22, winds_up = "lifts his axe" },
    { damage = 8, on_hurting = { add_card("daze") } },
  },
}

enemy {
  id = "abbess", name = "Drowned Abbess", health = 55, fixed_start = true,
  plan = {
    { damage = 8, on_hurting = { gain("hexed") } },
    { prepare = "lets the water rise", turns = 2, breaks = 20, winds_up = "calls to the water", on_land = { add_card("strain") } },
    { damage = 13 },
  },
}

enemy {
  id = "furnace", name = "Furnace", health = 75, fixed_start = true,
  plan = {
    { damage = 32, turns = 3, breaks = 38, winds_up = "draws a breath" },
  },
}
