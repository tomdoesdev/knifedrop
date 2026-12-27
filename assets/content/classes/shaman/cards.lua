-- The Shaman's cards. "on_strike" lands on a rank next turn. "on_turn" is what something you've put
-- in the line does each turn, from an empty rank. All names and numbers are examples.

card {
  id = "lightning", class = "shaman", name = "Lightning", cost = 2,
  description = "Deal {damage} to a rank {timing}.",
  on_strike = { damage(10) },
}

card {
  id = "totem", class = "shaman", name = "Totem", cost = 2,
  description = "Each turn, deal {damage} to the enemy on each side.",
  on_turn = { damage(3) },
}

card {
  id = "rain", class = "shaman", name = "Rain", cost = 1,
  description = "Heal {heal}.\nApply Vulnerability {vulnerability} to all enemies.",
  on_use = { heal(3), apply_all("vulnerability", 2, 2) },
}
