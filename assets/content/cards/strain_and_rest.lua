-- What overexerting does to your deck, and what resting does. The rules name "strain",
-- "exhausted", and "well_rested" themselves.

-- Overexerting puts one of these in your deck. It's "stuck", so nothing clears it in a fight.
-- Only resting does, or something you use in the board. But you only hold it for one turn at a time.
card {
  id = "strain", name = "Strain", lasts = true, stuck = true,
  description = "Discarded at turn end. Rest to remove.",
  on_wait = { discard() },
  text = "takes up room until your turn ends, then it's discarded. Only resting removes it",
}

-- What too much Strain turns into. Nothing takes it away until the run is over.
effect {
  id = "frail", name = "Frail", bad = true,
  text = "{n}% less maximum health",
  adds = "max_health_lost",
}
aura {
  id = "exhausted", name = "Exhausted", max_stacks = 5, ends = "run", effects = { frail = 20 },
  card = "worn_out", text = "a Worn Out card in your deck",
}

-- Exhaustion puts these in your deck. Holding one stops you catching your breath.
card {
  id = "worn_out", name = "Worn Out", no_breath = true,
  description = "No recovery from held cards. Discard 2 to clear.",
  clear = { cards = 2 },
  text = "you recover nothing from unplayed cards. Discard 2 cards to clear it",
}

-- This one's good. The first rest at each camp puts one in your deck, and it works once.
card {
  id = "well_rested", name = "Well Rested", cost = 0, lasts = true,
  description = "Find {find} or heal {heal}.",
  choose = { find = 2, heal = 8 },
}
