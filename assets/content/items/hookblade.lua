-- Equipment for pulling people closer.

item {
  id = "hookblade", name = "Hookblade", cost = 1, charges = 2,
  auras = { snagging = 3 },
  on_use = { pull_one() },
}

effect {
  id = "snagging", name = "Snagging", text = "each turn, your first hit on an enemy you moved does {n} more damage", signs = { "drag > +n damage" },
  only_if = function(game, me, hit) return hit.moved end,
  before_blow = function(game, me, hit) return hit.amount end, once_a_turn = true,
}
aura { id = "snagging", name = "Snagging", max_stacks = 99, effects = { snagging = 1 } }
