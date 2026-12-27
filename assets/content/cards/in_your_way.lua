-- Cards that get in your way. "retain" keeps them in your hand until you clear them, and "clear"
-- is what you discard to be rid of one. All names and numbers are examples.

card {
  id = "fumble", name = "Fumble", keywords = { "retain" },
  description = "Discard 1 attack to clear this. Clearing it breaks your chain.",
  clear = { attacks = 1 },
  on_clear = { break_chains() },
  text = "discard an attack to clear this. Clearing it breaks your chain",
}

card {
  id = "daze", name = "Daze", keywords = { "retain" },
  description = "Discard 1 card to clear this.",
  clear = { cards = 1 },
  text = "discard a card to clear this",
}
