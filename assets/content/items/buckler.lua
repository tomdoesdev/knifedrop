-- Equipment, for when an attack misses you.

item {
  id = "buckler", name = "Buckler", cost = 1, hands = 1, charges = 2,
  first_miss = 3,
  on_use = { block(5) },
}
