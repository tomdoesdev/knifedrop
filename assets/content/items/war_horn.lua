-- Equipment for breaking moves. Whoever you stop is easier to hurt, and then so is whoever's next to them.

item {
  id = "war_horn", name = "War Horn",
  auras = { dread = 2 },
  stars = { { auras = { dread = 4 } }, { auras = { terror = 4 } } },
}

-- Two turns is the rest of this one, and all of your next one.
effect {
  id = "dread", name = "Dread",
  text = "breaking a move gives that enemy Vulnerability {n} until your next turn ends",
  on_break = { apply("vulnerability", n, 2) },
}
aura { id = "dread", name = "Dread", max_stacks = 99, effects = { dread = 1 } }

effect {
  id = "terror", name = "Terror",
  text = "breaking a move gives that enemy, and any next to it, Vulnerability {n} until your next turn ends",
  on_break = { apply("vulnerability", n, 2), apply("vulnerability", n, 2, { target = "neighbours" }) },
}
aura { id = "terror", name = "Terror", max_stacks = 99, effects = { terror = 1 } }
