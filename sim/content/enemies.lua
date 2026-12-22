-- Who you fight. All names and numbers are examples.

enemy {
  id = "skeleton", name = "Skeleton", health = 18,
  plan = {
    { damage = 8, front = true },
    { damage = 8, front = true },
    { damage = 5, front = true, daze = true },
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

-- These two aren't in any of the five fights yet.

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
