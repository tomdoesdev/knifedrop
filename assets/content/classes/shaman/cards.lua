-- The Shaman's cards that don't send a spirit out. hexes.lua has the ones that do. You can be offered any of these after a
-- fight. Only the ones in the starting deck have costs of their own so far. All names and numbers are examples.
--
-- Snap, Shelter, Swoop, Stand Together and Keen Eye spent spirits that waited beside you, so they're gone until they have a
-- new design. docs/shaman.md says what they did.

card {
  id = "thick_hide", class = "shaman", name = "Thick Hide", cost = "1-3", role = "defensive",
  description = "Gain {block}.",
  on_use = { block(8) },
  stars = {
    { on_use = { block(12) } },
    { keywords = { "retain" }, on_use = { block(16) } },
  },
}

-- Every spirit you charge it with helps in its own way. The Wolves add to its damage when you play it. A Bear or a Hawk
-- helps as you put it in.
card {
  id = "wild_hunt", class = "shaman", name = "Wild Hunt", cost = "charge 10",
  description = "Deal {damage}. Each Wolf you charge it with adds to this.",
  on_use = { damage(14) },
}

-- It interrupts everyone before it hits, so nobody's guarding whoever you aim it at.
card {
  id = "hawks_cry", class = "shaman", name = "Hawk’s Cry", cost = "1-6",
  description = "Interrupt every enemy, so they can’t guard each other. Then deal {damage}.",
  on_use = { apply_all("interrupted"), damage(4) },
}

-- The older cards, from before the Shaman had spirits. You don't start with them, but you can be offered them.
-- "on_strike" lands on a rank next turn. "on_turn" is what something you've put in the line does each turn, from an
-- empty rank.

card {
  id = "lightning", class = "shaman", name = "Lightning", cost = "1-6",
  description = "Deal {damage} to a rank {timing}.",
  on_strike = { damage(10) },
}

card {
  id = "totem", class = "shaman", name = "Totem", cost = "1-6",
  description = "Each turn, deal {damage} to the enemy on each side.",
  on_turn = { damage(3) },
}

card {
  id = "rain", class = "shaman", name = "Rain", cost = "1-6",
  description = "Heal {heal}.\nApply Vulnerability {vulnerability} to all enemies.",
  on_use = { heal(3), apply_all("vulnerability", 2, 2) },
}
