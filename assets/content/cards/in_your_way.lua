-- Cards that get in your way. "retain" keeps them in your hand until you clear them, and "clear"
-- is what you discard to be rid of one. All names and numbers are examples.

card {
  id = "fumble", name = "Fumble", keywords = { "retain" },
  description = "Discard 1 attack to clear this. Clearing it breaks your chain.",
  clear = { attacks = 1 },
  on_clear = { break_chains() },
}

card {
  id = "daze", name = "Daze", keywords = { "retain" },
  description = "Discard 1 card to clear this.",
  clear = { cards = 1 },
}

-- It doesn't have "clear", so nothing gets rid of it until the fight ends. But you discard it with the rest of
-- your hand.
card {
  id = "strain", name = "Strain",
  description = "This takes the place of a better card until the fight ends.",
  text = "this takes the place of a better card. It leaves your deck when the fight ends",
}
