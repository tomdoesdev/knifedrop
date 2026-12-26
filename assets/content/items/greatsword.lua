-- Equipment that takes both hands.

item {
  id = "greatsword", name = "Greatsword", cost = 2, hands = 2, charges = 1,
  first_front = 3,
  grants = "wide_swing",
}

-- Its quick action puts this in your hand.
card {
  id = "wide_swing", name = "Wide Swing", cost = 2, temporary = true,
  description = "Deal {damage} to ranks 1 and 2.",
  on_use = { wide_swing(6) },
}
