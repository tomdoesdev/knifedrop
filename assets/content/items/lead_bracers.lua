-- Equipment for big, slow attacks. Cheap ones get nothing from it.

-- What an attack has to cost before it counts. It's the cost it usually has, so making it cheaper for a
-- while doesn't matter.
local heavy = 3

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
  text = "attacks that usually cost " .. heavy .. " or more do {n}% more damage", signs = { heavy .. " exertion attack_card > n grow" },
  rule = {
    when = "before_scale", action = "percent", value = "strength", times = 1, divide = 1, cap = 1000,
    conditions = { { value = "printed_cost", op = ">=", number = heavy } },
  },
}
aura { id = "weighty", name = "Weighty", max_stacks = 100, effects = { weighty = 1 } }
