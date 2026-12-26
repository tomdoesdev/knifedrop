delve_card {
  id = "loose_floor", name = "Loose Floor", kind = "terrain",
  on_held = { grow() },
  on_won = { grow() },
  on_fight = { gain("on_loose_floor", { 1, 1, 2 }) },
}

aura {
  id = "on_loose_floor", name = "Loose floor", max_stacks = 7,
  cards = { "loose_board", "loose_board", "trapdoor" },
}

-- The bad one, and then the good one. spike_trap.lua says how they work.
card {
  id = "loose_board", name = "Loose Board", ground = true, cost = 1, on_play = { use_up() },
  description = "If held at turn end, gain Vulnerability {vulnerability}.",
  on_caught = { gain("vulnerability", 3, "hit") },
}

card {
  id = "trapdoor", name = "Trapdoor", ground = true, cost = 1, on_play = { use_up() },
  description = "Apply Vulnerability {vulnerability} or trap for {trap_damage} and Stun.",
  on_use = { apply("vulnerability", 3, "hit") },
  on_spring = { damage(4), apply("stunned") },
}
