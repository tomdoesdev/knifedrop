-- Equipment for pushing people back.

item {
  id = "iron_boots", name = "Iron Boots", cost = 1, hands = 0, charges = 2,
  auras = { stomping = 3 },
  on_use = { push_one() },
}

effect {
  id = "stomping", name = "Stomping", text = "the first enemy you push each turn takes {n} damage",
  on_push = { damage(n) }, once_a_turn = true,
}
aura { id = "stomping", name = "Stomping", max_stacks = 99, effects = { stomping = 1 } }
