-- The Striker as a Boxer: Jabs, and what they build up to. A "chain" is cards that earn you
-- another when you play them in order.

card {
  id = "jab", name = "Jab", cost = 2,
  description = "Deal {damage}.",
  critical = "Draw {bonus}.",
  on_use = { damage(4) },
  range = { 1, 2 }, in_range = { draw_bonus(1) },
}

card {
  id = "uppercut", name = "Uppercut", cost = 0,
  description = "Deal {damage}.\nEnd your turn.",
  on_use = { damage(10), end_turn() },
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
  text = "two Jabs in a row earn Uppercut. Your first chain each turn also draws a card",
  on_chain = { draw(1) },
}

-- What it leads to.

talent {
  id = "keep_going", name = "Keep going",
  loses = { "breather" },
  effects = { keep_going = true },
}
effect {
  id = "keep_going", name = "Keep going",
  text = "finish with Uppercut to start next turn one Jab into the chain",
  on_finisher = { gain("rhythm") },
}
effect {
  id = "in_rhythm", name = "In rhythm",
  text = "start next turn one Jab into the chain",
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
  text = "your first kill each turn lowers your exertion by {n}",
  on_kill = { recover(n) },
}

-- A Monk can have this one too. It could kill them, so it goes after anything else that comes
-- of breaking an attack.
talent { id = "knockout", name = "Knockout", effects = { knockout = true } }
effect {
  id = "knockout", name = "Knockout",
  text = "breaking an attack hurts them as much as it would have hurt you",
  on_break = { damage(size) },
  after = { "second_wind", "openings" },
}
