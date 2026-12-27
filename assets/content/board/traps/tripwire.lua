delve_card {
  id = "tripwire", name = "Tripwire", kind = "terrain",
  on_held = { grow() },
  on_won = { grow() },
  on_fight = { gain("on_tripwire", { 1, 1, 2 }) },
}

aura {
  id = "on_tripwire", name = "Tripwire", max_stacks = 7,
  before_fight = { shuffle_in("trip_line", 2), shuffle_in("snare") },
}

-- The bad one, and then the good one. spike_trap.lua says how they work.
card {
  id = "trip_line", name = "Trip Line", ground = true, cost = 1, keywords = { "expend" },
  description = "If you hold this at the end of your turn, gain {threat}.",
  on_caught = { threat(3) },
}

card {
  id = "snare", name = "Snare", ground = true, cost = 1, keywords = { "expend" },
  description = "Delay an attack, or set a trap: {trap_damage} and Vulnerability {vulnerability}.",
  on_use = { delay() },
  on_spring = { damage(6), apply("vulnerability", 3, "hit") },
}
