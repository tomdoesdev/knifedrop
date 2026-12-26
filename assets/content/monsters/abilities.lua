-- What monsters gain as their level goes up, or from a floor of a room that didn't get what
-- it asked for. Several kinds share each of these, and most only give you a condition when a
-- hit gets through. "on_hurting" is when one gets an attack past your block.

effect {
  id = "gnawing", name = "Gnawing",
  text = "if an attack gets through, you get Bleeding {n}",
  on_hurting = { gain("bleeding", n) },
}
aura { id = "gnawing", name = "Gnawing", max_stacks = 9, effects = { gnawing = 1 } }

effect {
  id = "scorching", name = "Scorching",
  text = "if an attack gets through, you get Burning {n}",
  on_hurting = { gain("burning", n) },
}
aura { id = "scorching", name = "Scorching", max_stacks = 9, effects = { scorching = 2 } }

effect {
  id = "crushing", name = "Crushing",
  text = "if an attack gets through, you get Vulnerability {n} until the next hit",
  on_hurting = { gain("vulnerability", n, "hit") },
}
aura { id = "crushing", name = "Crushing", max_stacks = 9, effects = { crushing = 3 } }

effect {
  id = "tiring", name = "Tiring",
  text = "if an attack gets through, your exertion goes up by {n}",
  on_hurting = { tire(n) },
}
aura { id = "harrying", name = "Harrying", max_stacks = 2, effects = { tiring = 1 } }

aura {
  id = "grasping", name = "Grasping", text = "if an attack gets through, you get a Fumble, but only the first time",
  on_hurting = { add_card("fumble"), use_up() },
}

effect {
  id = "rising", name = "Rising", marker = true,
  text = "gets back up once with half its health, unless you beat them all in the same turn",
  signs = { "death > start" },
}
aura { id = "undying", name = "Undying", effects = { rising = true } }

effect { id = "howling", name = "Howling", text = "{n} threat a turn", on_turn = { threat(n) } }
aura { id = "calling", name = "Calling", effects = { howling = 1 } }
