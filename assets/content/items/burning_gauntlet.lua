-- Equipment that hurts more with every blow.

item {
  id = "burning_gauntlet", name = "Burning Gauntlet", cost = 2, hands = 1, charges = 2,
  per_blow = 1,
  grants = "flamethrower",
}

-- Its quick action puts this in your hand.
card {
  id = "flamethrower", name = "Flamethrower", cost = 2, temporary = true,
  description = "Apply Burning {burning} to ranks 1–3 for 2 turns.",
  on_use = { burn_front("burning", 2, 2) },
}
