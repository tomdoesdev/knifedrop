-- Heavy hands hits hard. It doesn't have a rule of its own yet, only cards.

-- What each major leads to is the same, whichever you take. They're in majors.lua.
local second = { "bad_habits", "all_in", "pain_is_fuel" }
local third = { "tireless", "avalanche", "titan" }

talent {
  id = "heavy_hands", name = "Heavy hands", cards = { "haymaker", "haymaker", "hammer_fist" },
  majors = { "worked_up", "second_wind", "patience" },
  paths = {
    worked_up = second, second_wind = second, patience = second,
    bad_habits = third, all_in = third, pain_is_fuel = third,
  },
}

card {
  id = "haymaker", name = "Haymaker", cost = 4,
  description = "Deal {damage}.",
  critical = "Apply Vulnerability {vulnerability}.",
  on_use = { damage(13) },
  on_play = { threat(1) },
  range = { 1, 2 }, in_range = { apply("vulnerability", 3, "hit") },
}

card {
  id = "hammer_fist", name = "Hammer fist", cost = 3,
  description = "Deal {damage}. Apply Vulnerability {vulnerability}.",
  critical = "Draw {draw}.",
  on_use = { damage(7), apply("vulnerability", 3, "hit") },
  range = { 1, 2 }, in_range = { draw(1) },
}
