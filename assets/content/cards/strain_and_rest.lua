-- What overexerting does to your deck. The rules name "strain" and "exhausted" themselves.

-- Overexerting puts one of these in your deck. It doesn't have "clear", so nothing
-- gets rid of it in a fight.
-- Only sleeping at a camp does, or something you find on the way. But you discard it with the rest of your hand.
card {
  id = "strain", name = "Strain",
  description = "This takes the place of a better card. Sleep to remove it.",
  on_fight_end = { keep() },
  text = "this takes the place of a better card. Only sleeping at a camp removes it from your deck",
}

-- What too much Strain turns into. Nothing takes it away until the run is over.
effect {
  id = "frail", name = "Frail", bad = true,
  text = "your maximum health is {n}% lower",
  adds = "max_health_lost",
}
aura {
  id = "exhausted", name = "Exhausted", max_stacks = 5, ends = "run", effects = { frail = 20 },
  before_fight = { shuffle_in("worn_out") },
  text = "you have a Worn Out card in your deck",
}

-- Exhaustion puts these in your deck. Holding one stops you catching your breath,
-- and you keep it until you clear it.
card {
  id = "worn_out", name = "Worn Out", keywords = { "retain" },
  description = "Unplayed cards don't help you recover. Discard 2 cards to clear this.",
  clear = { cards = 2 },
  before_breath = function() return 0 end, signs = { "no breath" },
  text = "unplayed cards don't help you recover exertion. Discard 2 cards to clear this",
}
