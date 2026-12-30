-- Equipment for busy turns. The more dice you've used, the more it protects you.
--
-- It gives you its block after you can last do anything. So the third star keeps whatever block is
-- left when your next turn starts, and not what you have when you use it.

item {
  id = "ragged_cloak", name = "Ragged Cloak",
  auras = { weathered = 1 },
  stars = {
    { auras = { weathered = 2 } },
    { charges = 1, on_use = { gain("steadfast") } },
  },
}

effect {
  id = "weathered", name = "Weathered",
  text = "when your turn ends, gain {n} block for each die you used this turn", signs = { "end_turn > block" },
  on_wait = function(game, me, turn) game:gain_block(game.dice_used * turn.amount) end,
}
aura { id = "weathered", name = "Weathered", max_stacks = 9, effects = { weathered = 1 } }

effect {
  id = "steadfast", name = "Steadfast",
  text = "when your next turn starts, the block you have left becomes permanent", signs = { "later > held block" },
  before_fade = { stop() },
}
aura { id = "steadfast", name = "Steadfast", lasts = 1, effects = { steadfast = true } }
