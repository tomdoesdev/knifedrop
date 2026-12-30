-- Equipment for one big attack each turn.

item {
  id = "lead_bracers", name = "Lead Bracers",
  auras = { weighty = 25 },
  stars = {
    { auras = { weighty = 50 } },
    { charges = 1, on_use = { gain("one_two") } },
  },
}

-- Its strength is a percentage. It counts your own bonuses, such as Fierce.
effect {
  id = "weighty", name = "Weighty",
  text = "your first attack each turn does {n}% more damage", signs = { "attack_card > n grow" },
  rule = {
    when = "before_scale", action = "percent", value = "strength", times = 1, divide = 1, cap = 1000,
    conditions = { { value = "attacks", op = "=", number = 0 } },
  },
}
aura { id = "weighty", name = "Weighty", max_stacks = 100, effects = { weighty = 1 } }
