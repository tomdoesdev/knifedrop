-- Equipment for when you're tired. The more of your bar you've used, the more it protects you.
--
-- It gives you its block after you can last do anything. So the third star keeps whatever block is
-- left when your next turn starts, and not what you have when you use it.

item {
  id = "ragged_cloak", name = "Ragged Cloak",
  auras = { weathered = 50 },
  stars = {
    { auras = { weathered = 100 } },
    { charges = 1, on_use = { gain("steadfast") } },
  },
}

-- Its strength is a percentage.
effect {
  id = "weathered", name = "Weathered",
  text = "when your turn ends, gain block equal to {n}% of your exertion", signs = { "end_turn > block" },
  on_wait = function(game, me, turn) game:gain_block(math.ceil(game.exertion * turn.amount / 100)) end,
}
aura { id = "weathered", name = "Weathered", max_stacks = 100, effects = { weathered = 1 } }

effect {
  id = "steadfast", name = "Steadfast",
  text = "when your next turn starts, the block you have left becomes permanent", signs = { "later > held block" },
  before_fade = { stop() },
}
aura { id = "steadfast", name = "Steadfast", lasts = 1, effects = { steadfast = true } }
