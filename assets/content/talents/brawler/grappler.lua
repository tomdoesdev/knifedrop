-- The Grappler moves people about. It doesn't have a rule of its own yet, only cards.

-- What each major leads to is the same, whichever you take. They're in majors.lua.
local second = { "bad_habits", "all_in", "pain_is_fuel" }
local third = { "tireless", "avalanche", "titan" }

talent {
  id = "grappler", name = "Grappler", cards = { "throw", "throw", "shove", "haul" },
  majors = { "worked_up", "second_wind", "patience" },
  paths = {
    worked_up = second, second_wind = second, patience = second,
    bad_habits = third, all_in = third, pain_is_fuel = third,
  },
}

card {
  id = "throw", name = "Throw", cost = 2,
  description = "Deal {damage}. Push it back {push}.",
  critical = "Apply Vulnerability {vulnerability}.",
  on_use = { damage(4), push() },
  range = { 1, 2 }, in_range = { apply("vulnerability", 3, "hit") },
}

card {
  id = "shove", name = "Shove", cost = 2,
  description = "Deal {damage}. Push it back {push}. Gain {block}.",
  on_use = { damage(3), push(), block(3) },
}

card {
  id = "haul", name = "Haul", cost = 1,
  description = "Deal {damage}. Pull it to rank 1.",
  critical = "Apply Vulnerability {vulnerability}.",
  on_use = { damage(2), drag() },
  range = { 4, 6 }, in_range = { apply("vulnerability", 3, "hit") },
}
