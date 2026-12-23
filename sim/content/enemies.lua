-- Who you fight. All names and numbers are examples.

enemy {
  id = "skeleton", name = "Skeleton", health = 18,
  plan = {
    { damage = 8, front = true },
    { damage = 8, front = true },
    { damage = 5, front = true, card = "daze" },
  },
}

enemy {
  id = "archer", name = "Archer", health = 12,
  plan = {
    { damage = 5 },
    { prepare = "takes aim" },
    { damage = 12 },
  },
}

enemy {
  id = "cutthroat", name = "Cutthroat", health = 14,
  plan = { { damage = 7, front = true, retreat = true, aura = "bleeding" } },
}

enemy {
  id = "ogre", name = "Ogre", health = 46, fixed_start = true,
  plan = {
    { prepare = "raises its club" },
    { damage = 18, front = true },
  },
}

-- These come later in a run, and in the dungeon.

-- Every other enemy hits harder, for as long as this one lives.
enemy {
  id = "drummer", name = "Drummer", health = 12, fixed_start = true,
  plan = {
    { prepare = "beats a drum", aura = "inspired" },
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
    if game.winded then return "pounce" end
    return "circle"
  end,
}

-- Leave this one alone and there's always another Skeleton.
enemy {
  id = "gravedigger", name = "Gravedigger", health = 16, fixed_start = true,
  plan = {
    { prepare = "digs up a grave", text = "a Skeleton joins", act = function(game) game:summon("skeleton") end },
    { damage = 5, aura = "hexed" },
  },
}

-- Block it, or it undoes your work.
enemy {
  id = "ghoul", name = "Ghoul", health = 22, fixed_start = true,
  plan = {
    { damage = 7, front = true, text = "heals for what gets through", act = function(game, me, through) game:mend(me, through) end },
    { damage = 4, front = true, card = "fumble" },
  },
}

-- These are only in the row.

enemy { id = "rat", name = "Rat", health = 6, plan = { { damage = 3, front = true } } }

enemy {
  id = "hound", name = "Keeper's Hound", health = 13,
  plan = { { damage = 6, front = true }, { damage = 4, front = true, aura = "bleeding" } },
}

-- The Keepers. Each is a different kind of problem.

enemy {
  id = "bone_king", name = "Bone King", health = 60, fixed_start = true,
  plan = {
    { prepare = "raises his sceptre", text = "a Skeleton joins", act = function(game) game:summon("skeleton") end },
    { damage = 12 },
    { damage = 8, card = "daze" },
  },
}

enemy {
  id = "abbess", name = "Drowned Abbess", health = 55, fixed_start = true,
  plan = {
    { damage = 8, aura = "hexed" },
    { prepare = "lets the water rise", text = "a Strain for your deck", act = function(game) game:add_card("strain") end },
    { damage = 11 },
  },
}

enemy {
  id = "furnace", name = "Furnace", health = 75, fixed_start = true,
  plan = {
    { prepare = "draws a breath" },
    { prepare = "glows white" },
    { damage = 32 },
  },
}
