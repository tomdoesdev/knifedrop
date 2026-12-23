-- Armour and charms. Everyone wears the same ones for now. All names and
-- numbers are examples.

gear {
  id = "leather_armour", name = "Leather armour", slot = "armour",
  cards = { "brace", "brace", "hunker" },
}
card { id = "brace",  name = "Brace",  cost = 1, block = 4 }
card { id = "hunker", name = "Hunker", cost = 3, block = 11 }

gear {
  id = "duellists_ring", name = "Duellist's ring", slot = "charm",
  cards = { "feint", "lunge" },
}
card { id = "feint", name = "Feint", cost = 1, delay = true }
card { id = "lunge", name = "Lunge", cost = 2, damage = 5, long_reach = true }

-- Eating a ration while you rest puts these in your deck. Each works once.
card { id = "well_rested", name = "Well Rested", cost = 0, lasts = true, choose = { find = 2, clear = 1, heal = 8 } }
