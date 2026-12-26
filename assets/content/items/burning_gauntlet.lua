-- Equipment that makes every hit harder, and burns whoever's in front. It has no quick action:
-- everything it does is an aura you have while you wear it.

item {
  id = "burning_gauntlet", name = "Burning Gauntlet", cost = 2, hands = 1,
  auras = { fierce = 1, kindled = 1 },
}

-- One stack for each Gauntlet you're wearing.
effect {
  id = "kindling", name = "Kindling",
  text = "each turn starts with {n} Flamethrower in hand, for that turn",
  on_turn = { add_to_hand("flamethrower", n) },
}
aura { id = "kindled", name = "Kindled", max_stacks = 2, effects = { kindling = 1 } }

-- "on_wait" is what happens if you're still holding it when your turn ends. This isn't
-- discarded, so it never gets into your deck.
card {
  id = "flamethrower", name = "Flamethrower", cost = 2,
  description = "Apply Burning {burning} to ranks 1–3 for 2 turns. Gone at turn end.",
  on_use = { burn_front("burning", 2, 2) },
  on_play = { use_up() },
  on_wait = { vanish() },
}
