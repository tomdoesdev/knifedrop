-- Equipment for moving enemies around. It makes your cards that do that better, and never moves anyone
-- itself.

item {
  id = "shepherds_crook", name = "Shepherd's Crook",
  auras = { herding = 1 },
  stars = {
    { auras = { herding = 2 } },
    { charges = 1, on_use = { gain("round_up") } },
  },
}

-- It's once a turn, or cards that push would keep paying for each other.
effect {
  id = "herding", name = "Herding",
  text = "the first card to move an enemy each turn rolls more dice ({n})", once_a_turn = true,
  on_moved = { roll(n) },
}
aura { id = "herding", name = "Herding", max_stacks = 99, effects = { herding = 1 } }

-- It waits for a card that really does move someone, so you can't waste it.
effect {
  id = "round_up", name = "Round-up",
  text = "your next card that moves an enemy also Stuns every enemy it moves",
  on_moved = { apply("stunned", 1, { target = "moved" }), use_up() },
}
aura { id = "round_up", name = "Round-up", effects = { round_up = true } }
