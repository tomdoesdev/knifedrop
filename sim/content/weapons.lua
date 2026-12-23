-- Weapons, and the cards they put in your deck. All names and numbers are examples.

gear {
  id = "rusty_sword", name = "Rusty sword", slot = "weapon",
  type = "sword", signature = "cleave", makes_way = "slash",
  cards = { "slash", "slash", "cleave", "fumble" },
}
card { id = "slash",  name = "Slash",  cost = 2, damage = 6 }
card { id = "cleave", name = "Cleave", cost = 4, damage = 7, row = true }

gear {
  id = "hammer", name = "Hammer", slot = "weapon",
  type = "hammer", signature = "smash", makes_way = "smash",
  cards = { "smash", "smash", "crush", "barge" },
}
card { id = "smash", name = "Smash", cost = 4, damage = 12, loud = true }
card { id = "crush", name = "Crush", cost = 3, damage = 8 }
card { id = "barge", name = "Barge", cost = 2, damage = 4, push = true }

gear {
  id = "longsword", name = "Longsword", slot = "weapon", found = true,
  type = "sword", signature = "cleave", makes_way = "slash",
  cards = { "slash", "slash", "cleave", "thrust" },
}
card { id = "thrust", name = "Thrust", cost = 2, damage = 5, long_reach = true }
