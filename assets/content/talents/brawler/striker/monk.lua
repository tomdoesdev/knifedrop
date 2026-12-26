-- The Striker as a Monk: a lot of small blows, and the Poison they leave behind.

card {
  id = "flurry_of_blows", name = "Flurry of Blows", cost = 1,
  description = "Deal {damage}.",
  on_use = { damage(1, 3) },
}

-- The major that starts it off, and one that gives you more of the same.
--
-- Poison acts after the enemy gets to. Multiple sources stack on the same target, and what
-- it does itself can't Poison them any more.
talent {
  id = "monk", name = "Monk",
  swaps = { jab = "flurry_of_blows" },
  effects = { death_touch = 1 },
}

talent { id = "wither", name = "Wither", loses = { "push_kick" }, effects = { death_touch = 1 } }
effect {
  id = "death_touch", name = "Death touch",
  text = "each hit gives the enemy Poison {n} for 1 turn, up to 12",
  on_blow = { apply("poison", n) },
}

talent {
  id = "toe_to_toe", name = "Toe to toe",
  replace_with = "dazing_headbutt",
  effects = { toe_to_toe = true },
}
effect {
  id = "toe_to_toe", name = "Toe to toe",
  text = "you can also break quick attacks. Do as much damage as the attack would do to you",
  before_unbreakable = function(game, me, attack) return attack.size end,
  signs = { "end_turn damage > break" },
}
