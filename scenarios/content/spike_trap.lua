aura {
  id = "on_spikes", name = "Spike trap", max_stacks = 7,
  before_fight = { shuffle_in("spike", 2), shuffle_in("spike_pit") },
}

-- The bad one. "on_caught" is what happens if you're still holding it when your turn ends.
-- Play it, and you've stepped around it.
card {
  id = "spike", name = "Spike", ground = true, cost = 1, keywords = { "expend" },
  description = "If you hold this at the end of your turn, take {hurt}.",
  on_caught = { hurt(4) },
}

-- The good one. Play it on an enemy, or set it in an empty rank. "on_spring" is what happens
-- to whoever you push or drag there.
card {
  id = "spike_pit", name = "Spike Pit", ground = true, cost = 1, keywords = { "expend" },
  description = "Deal {damage}, or set a trap: {trap_damage}.",
  on_use = { damage(4) },
  on_spring = { damage(12) },
}
