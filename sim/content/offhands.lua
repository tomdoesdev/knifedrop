-- What you hold in your other hand. All names and numbers are examples.

gear {
  id = "shield", name = "Shield", slot = "offhand",
  cards = { "block", "block", "bash" },
}
card { id = "block", name = "Block", cost = 2, block = 7 }
card { id = "bash",  name = "Bash",  cost = 1, damage = 3, block = 3, aura = "off_balance" }

gear {
  id = "torch", name = "Torch", slot = "offhand",
  cards = { "jab", "jab", "sweep" },
}
card { id = "jab",   name = "Jab",   cost = 1, damage = 4 }
card { id = "sweep", name = "Sweep", cost = 3, damage = 3, row = true, loud = true, aura = "burning" }
