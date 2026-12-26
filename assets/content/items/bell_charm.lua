-- Equipment for breaking attacks. docs/content.md#fields has every field. All names and numbers are examples.

item {
  id = "bell_charm", name = "Bell Charm", cost = 1, charges = 1,
  auras = { resounding = 3 },
  on_use = { draw_bonus(1) },
}

effect {
  id = "resounding", name = "Resounding", text = "the first time you break an attack each turn, gain {n} block",
  on_break = { block(n) }, once_a_turn = true,
}
aura { id = "resounding", name = "Resounding", max_stacks = 99, effects = { resounding = 1 } }
