-- Traps are terrain that puts cards in your deck for each fight it touches, some good and
-- some bad. They're only there for that fight, and each works once. All names and numbers are
-- examples.
--
-- Each file has the card on the board, then the aura that says how many of each card you get,
-- then the cards.

delve_card {
  id = "spike_trap", name = "Spike Trap", kind = "terrain",
  on_held = { grow() },
  on_won = { grow() },
  on_fight = { gain("on_spikes", { 1, 1, 2 }) },
}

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
