-- Each copy is a combat card. Only its quick action spends charges.
item { id = "burning_gauntlet", name = "Burning Gauntlet", cost = 2, hands = 1, charges = 2,
  per_blow = 1, grants = "flamethrower" }
item { id = "hookblade", name = "Hookblade", cost = 1, hands = 1, charges = 2,
  first_moved = 3, on_use = { pull_one() } }
item { id = "buckler", name = "Buckler", cost = 1, hands = 1, charges = 2,
  first_miss = 3, on_use = { block(5) } }
item { id = "greatsword", name = "Greatsword", cost = 2, hands = 2, charges = 1,
  first_front = 3, grants = "wide_swing" }
item { id = "iron_boots", name = "Iron Boots", cost = 1, hands = 0, charges = 2,
  first_push = 3, on_use = { push_one() } }
item { id = "bell_charm", name = "Bell Charm", cost = 1, hands = 0, charges = 1,
  first_break = 3, on_use = { draw_bonus(1) } }

card { id = "flamethrower", name = "Flamethrower", cost = 2, temporary = true,
  description = "Apply Burning {burning} to ranks 1–3 for 2 turns.",
  on_use = { burn_front("burning", 2, 2) } }
card { id = "wide_swing", name = "Wide Swing", cost = 2, temporary = true,
  description = "Deal {damage} to ranks 1 and 2.", on_use = { wide_swing(6) } }
