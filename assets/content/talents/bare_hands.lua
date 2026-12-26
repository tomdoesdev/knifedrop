-- What everyone has from the start, whichever tree they're in. All names and numbers are
-- examples.
--
-- A card's "range" is the first and last rank it's super effective in, and "in_range" is what
-- else it does to someone there.

talent {
  id = "bare_hands", name = "Bare hands",
  cards = { "punch", "punch", "punch", "roundhouse", "headbutt", "brace", "brace", "guard", "hunker", "feint", "lunge" },
}

card {
  id = "punch", name = "Punch", cost = 2,
  description = "Deal {damage}.",
  critical = "Gain {block}.",
  on_use = { damage(6) },
  range = { 1, 2 }, in_range = { block(2) },
}

card {
  id = "roundhouse", name = "Roundhouse", cost = 4,
  description = "Deal {damage} to the target and the enemies next to it.",
  on_use = { sweep(7) },
}

card {
  id = "headbutt", name = "Headbutt", cost = 1,
  description = "Deal {damage}. Delay the target's attack. Gain {block}.",
  on_use = { damage(3), delay(), block(3) },
}

card {
  id = "brace", name = "Brace", cost = 1,
  description = "Gain {block}.",
  on_use = { block(4) },
}

card {
  id = "guard", name = "Guard", cost = 2,
  description = "Gain {block}.",
  on_use = { block(7) },
}

card {
  id = "hunker", name = "Hunker", cost = 3,
  description = "Gain {block}.",
  on_use = { block(11) },
}

card {
  id = "feint", name = "Feint", cost = 1,
  description = "Delay the target's attack by 1 turn.",
  on_use = { delay() },
}

card {
  id = "lunge", name = "Lunge", cost = 2,
  description = "Deal {damage}.",
  critical = "Apply Vulnerability {vulnerability}.",
  on_use = { damage(5) },
  range = { 3, 4 }, in_range = { apply("vulnerability", 3, "hit") },
}
