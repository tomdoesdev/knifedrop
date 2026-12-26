-- Equipment, for when an attack misses you.

item {
  id = "buckler", name = "Buckler", cost = 1, hands = 1, charges = 2,
  auras = { deflecting = 3 },
  on_use = { block(5) },
}

effect {
  id = "deflection", name = "Deflection", text = "gain {n} block the first time you're missed each turn",
  on_dodge = { block(n) }, once_a_turn = true,
}
aura { id = "deflecting", name = "Deflecting", max_stacks = 99, effects = { deflection = 1 } }
