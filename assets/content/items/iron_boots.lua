-- Equipment for pushing people back.

item {
  id = "iron_boots", name = "Iron Boots", cost = 1, charges = 2,
  auras = { stomping = 3 },
  on_use = { push_one() },
}

effect {
  id = "stomping", name = "Stomping", text = "each turn, the first enemy you push takes {n} damage",
  on_push = { damage(n) }, once_a_turn = true,
}
aura { id = "stomping", name = "Stomping", max_stacks = 99, effects = { stomping = 1 } }
