-- Shared monster abilities. on_hurting runs when a hit gets past block.

effect {
  id = "gnawing", name = "Gnawing",
  text = "if its attack gets past your block, you get Bleeding {n}",
  on_hurting = { gain("bleeding", n) },
}
aura { id = "gnawing", name = "Gnawing", max_stacks = 9, effects = { gnawing = 1 } }

effect {
  id = "crushing", name = "Crushing",
  text = "if its attack gets past your block, you get Vulnerability {n} until the next hit",
  on_hurting = { gain("vulnerability", n, "hit") },
}
aura { id = "crushing", name = "Crushing", max_stacks = 9, effects = { crushing = 3 } }

effect {
  id = "tiring", name = "Tiring",
  text = "if its attack gets past your block, you roll fewer dice next turn (dice lost: {n})",
  on_hurting = { roll_fewer(n) },
}
aura { id = "harrying", name = "Harrying", max_stacks = 2, effects = { tiring = 1 } }

aura {
  id = "grasping", name = "Grasping", text = "the first time its attack gets past your block, you get a Fumble",
  on_hurting = { add_card("fumble"), use_up() },
}

effect {
  id = "rising", name = "Rising",
  text = "gets back up once, with half its health. To stop this, defeat every enemy that can get back up in the same turn",
  on_death = { get_up() },
}
aura { id = "undying", name = "Undying", effects = { rising = true } }

effect { id = "howling", name = "Howling", text = "adds {n} threat each turn", on_turn = { threat(n) } }
aura { id = "calling", name = "Calling", effects = { howling = 1 } }
