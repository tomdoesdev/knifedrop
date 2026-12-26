-- Equipment for pulling people closer.

item {
  id = "hookblade", name = "Hookblade", cost = 1, hands = 1, charges = 2,
  first_moved = 3,
  on_use = { pull_one() },
}
