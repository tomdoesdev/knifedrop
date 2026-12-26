-- Equipment, for when an attack misses you.

item {
  id = "buckler", name = "Buckler", cost = 1, charges = 2,
  auras = { deflecting = 3 },
  on_use = { block(5) },
}

effect {
  id = "deflection", name = "Deflection", text = "the first time an attack misses you each turn, gain {n} block",
  on_dodge = { block(n) }, once_a_turn = true,
}
aura { id = "deflecting", name = "Deflecting", max_stacks = 99, effects = { deflection = 1 } }
