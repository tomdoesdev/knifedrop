-- Equipment for hitting whoever is behind the front.

item {
  id = "greatsword", name = "Greatsword", cost = 2, charges = 1,
  auras = { cleaving = 3 },
  on_use = { add_to_hand("wide_swing") },
}

-- It has to be right behind them. If nobody's there, nothing happens.
effect {
  id = "cleaving", name = "Cleaving", text = "each turn, your first hit on rank 1 or 2 also does {n} to the enemy behind", signs = { "damage > n damage step" },
  only_if = function(game, me, hit) return hit.in_front end,
  on_blow = function(game, me, hit) game:damage(hit.behind, hit.amount) end, once_a_turn = true,
}
aura { id = "cleaving", name = "Cleaving", max_stacks = 99, effects = { cleaving = 1 } }

-- Its quick action puts this in your hand.
card {
  id = "wide_swing", name = "Wide Swing", cost = 2, keywords = { "expend" },
  description = "Deal {damage} to ranks 1 and 2.",
  on_use = { damage_ranks(1, 2, 6) },
}
