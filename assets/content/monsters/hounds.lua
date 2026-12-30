-- The Keeper's Hound card, and who's in it. What it does for the other kinds is in their files.

delve_card {
  id = "hound", name = "Keeper's Hound", kind = "monster", becomes = "collar", on_held = { grow() },
  -- Stair teams at low, rising and high alert. The first two also form a mixed side.
  teams = {
    { "hound", "whelp", "whelp" },
    { "hound", "stalker", "whelp" },
    { "hound", "stalker", "hound" },
  },
  gains = { { apply_one("calling") }, { apply("harrying") } },
}

enemy {
  id = "hound", name = "Keeper's Hound", health = 19,
  plan = { { damage = 7, front = true }, { damage = 5, front = true, on_hurting = { gain("bleeding") } } },
}

enemy { id = "whelp", name = "Whelp", health = 8, plan = { { damage = 4, front = true } } }

-- This one thinks.
enemy {
  id = "stalker", name = "Stalker", health = 23,
  plan = {
    { name = "pounce", damage = 16, front = true, on_hurting = { gain("torment", 1, 2) } },
    { name = "circle", damage = 5 },
  },
  choose = function(game, me)
    if game.overexerted then return "pounce" end
    return "circle"
  end,
}
