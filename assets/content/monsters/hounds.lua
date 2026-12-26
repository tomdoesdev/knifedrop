-- The Keeper's Hound card, and who's in it. What it does for the other kinds is in their files.

delve_card {
  id = "hound", name = "Keeper's Hound", kind = "monster", becomes = "collar", on_held = { grow() },
  -- Stair teams at low, rising and high alert. The first two also form a mixed side.
  teams = {
    { "hound", "whelp", "whelp" },
    { "hound", "stalker", "whelp" },
    { "hound", "stalker", "hound" },
  },
  enemies = {
    { "hound", "whelp", "whelp", "hound", "stalker" },
    { "hound", "stalker", "whelp", "whelp", "hound" },
    { "hound", "hound", "whelp", "stalker", "whelp" },
  },
  gains = { { apply_one("calling") }, { apply("harrying") } },
  merged = { "Hunting Hounds", "The Wild Hunt" },
}

enemy {
  id = "hound", name = "Keeper's Hound", health = 13,
  plan = { { damage = 6, front = true }, { damage = 4, front = true, on_hurting = { gain("bleeding") } } },
}

enemy { id = "whelp", name = "Whelp", health = 7, plan = { { damage = 3, front = true } } }

-- This one thinks.
enemy {
  id = "stalker", name = "Stalker", health = 16,
  plan = {
    { name = "pounce", damage = 14, front = true, on_hurting = { gain("torment", 1, 2) } },
    { name = "circle", damage = 4 },
  },
  choose = function(game, me)
    if game.locked > 0 then return "pounce" end
    return "circle"
  end,
}
