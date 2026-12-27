-- The Striker as a Boxer: Jabs, and what they build up to. A "chain" is cards that earn you
-- another when you play them in order.

card {
  id = "jab", name = "Jab", cost = 2,
  description = "Deal {damage}. Gain Fierce {fierce}.",
  critical = "Draw {bonus}.",
  on_use = { damage(5), gain("fierce", 1, 1) },
  range = { 1, 2 }, in_range = { draw_bonus(1) },
}

card {
  id = "uppercut", name = "Uppercut", cost = 0,
  description = "Deal {damage}. End your turn.",
  on_use = { damage(6), end_turn() },
}

chain {
  id = "one_two", name = "One-two", consecutive = true,
  cards = { "jab", "jab" },
  earns = "uppercut",
}

-- The major that starts it off.
talent {
  id = "combination", name = "Boxer",
  swaps = { flurry_of_blows = "jab" },
  effects = { combination = true },
}
effect {
  id = "combination", name = "Combination", once_a_turn = true,
  text = "play 2 Jabs in a row to earn an Uppercut. Your first chain each turn also draws a card",
  on_chain = { draw(1) },
}

-- What it leads to.

talent {
  id = "keep_going", name = "Keep going",
  effects = { keep_going = true },
}
effect {
  id = "keep_going", name = "Keep going",
  text = "when you play Uppercut, your next turn starts as if you had already played 1 Jab",
  on_finisher = { gain("rhythm") },
}
effect {
  id = "in_rhythm", name = "In rhythm",
  text = "your next turn starts as if you had already played 1 Jab",
  signs = { "later > chain" },
  on_turn = { start_chains() },
}
aura { id = "rhythm", name = "Rhythm", lasts = 1, effects = { in_rhythm = true } }

talent {
  id = "whos_next", name = "Who's next?",
  replace_with = "hammer_fist",
  effects = { whos_next = 2 },
}
effect {
  id = "whos_next", name = "Who's next?", once_a_turn = true,
  text = "the first time you defeat an enemy each turn, recover {n} exertion",
  on_kill = { recover(n) },
}

-- A Monk can have this one too. It could kill them, so it goes after anything else that comes
-- of breaking an attack.
talent { id = "knockout", name = "Knockout", effects = { knockout = true } }
effect {
  id = "knockout", name = "Knockout",
  text = "when you break an attack, the enemy takes the damage it would have done to you",
  on_break = { damage(size) },
  after = { "second_wind", "openings" },
}
