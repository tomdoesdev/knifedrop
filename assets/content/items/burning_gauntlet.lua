-- Equipment that makes every hit harder, and burns whoever's in front. It has no quick action:
-- everything it does is an aura you have while you wear it.

item {
  id = "burning_gauntlet", name = "Burning Gauntlet", cost = 2,
  auras = { fierce = 1, kindled = 1 },
}

-- One stack for each Gauntlet you're wearing.
effect {
  id = "kindling", name = "Kindling",
  text = "each turn, gain {n} Flamethrower for that turn",
  on_turn = { add_to_hand("flamethrower", n) },
}
aura { id = "kindled", name = "Kindled", max_stacks = 2, effects = { kindling = 1 } }

-- "ethereal" is for if you don't play it, and "expend" is for if you do. Either way it isn't
-- discarded, so it never gets into your deck.
card {
  id = "flamethrower", name = "Flamethrower", cost = 1, keywords = { "ethereal", "expend" },
  description = "Apply Burning {burning} to ranks 1 to 3. Apply Vulnerability {vulnerability} to ranks 1 to 3.",
  on_use = { apply_ranks(1, 3, "burning", 1, 1), apply_ranks(1, 3, "vulnerability", 2) },
}
