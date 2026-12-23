-- What you hold in your other hand. All names and numbers are examples.

gear {
  id = "shield", name = "Shield", slot = "offhand",
  type = "shield", signature = "bash", makes_way = "block",
  cards = { "block", "block", "bash" },
}
card { id = "block", name = "Block", cost = 2, block = 7 }
card { id = "bash",  name = "Bash",  cost = 1, damage = 3, block = 3, aura = "off_balance" }

gear {
  id = "torch", name = "Torch", slot = "offhand",
  type = "torch", signature = "sweep", makes_way = "jab",
  cards = { "jab", "jab", "sweep" },
}
card { id = "jab",   name = "Jab",   cost = 1, damage = 4 }
card { id = "sweep", name = "Sweep", cost = 3, damage = 3, row = true, loud = true, aura = "burning" }

gear {
  id = "buckler", name = "Buckler", slot = "offhand", found = true,
  type = "shield", signature = "bash", makes_way = "parry",
  cards = { "parry", "parry", "bash" },
}
card { id = "parry", name = "Parry", cost = 1, block = 5 }
