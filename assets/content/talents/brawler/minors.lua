-- The Brawler's minors, which anyone in the tree can have. A new one has to be listed in
-- tree.lua too.

talent { id = "warmed_up", name = "Warmed up", effects = { warmed_up = 4 } }
effect {
  id = "warmed_up", name = "Warmed up",
  text = "start each fight with {n} exertion already used, and 1 extra card",
  on_fight_start = { tire(n), draw(1) },
}

talent { id = "grudge", name = "Grudge", effects = { grudge = true } }
effect {
  id = "grudge", name = "Grudge",
  text = "if an attack lands before you break it, your damage still counts towards breaking the next one",
  on_landing = { carry_over() },
  signs = { "break > each_turn" },
}

talent { id = "stubborn", name = "Stubborn", effects = { stubborn = true } }
effect {
  id = "stubborn", name = "Stubborn", once_a_turn = true,
  text = "the first time an attack hurts you each turn, draw a card",
  on_hurt = { draw(1) },
}

talent { id = "shake_it_off", name = "Shake it off", effects = { shake_off = true } }
effect {
  id = "shake_off", name = "Shake it off",
  text = "when you clear a negative card, draw a card",
  on_clear = { draw(1) },
}

talent { id = "openings", name = "Openings", effects = { openings = true } }
effect {
  id = "openings", name = "Openings", once_a_turn = true,
  text = "the first time each turn that you break an attack, or an attack misses you, draw a card",
  on_break = { draw(1) },
  on_dodge = { draw(1) },
}

-- It could kill someone else, so it goes after anything else that comes of a kill.
talent { id = "follow_through", name = "Follow through", effects = { follow_through = 3 } }
effect {
  id = "follow_through", name = "Follow through",
  text = "when you defeat an enemy, up to {n} leftover damage hits the next enemy behind it",
  on_kill = { spill(n) },
  after = { "bloodlust", "whos_next" },
}

talent { id = "pile_up", name = "Pile-up", effects = { pile_up = 3 } }
effect {
  id = "pile_up", name = "Pile-up",
  text = "when you push one enemy into another, both take {n} damage",
  on_collide = { damage(n) },
}

talent { id = "cover_up", name = "Cover up", effects = { cover_up = 6 } }
effect {
  id = "cover_up", name = "Cover up",
  text = "when you overexert, gain {n} block",
  on_overexert = { block(n) },
}
