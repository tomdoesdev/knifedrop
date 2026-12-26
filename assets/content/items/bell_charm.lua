-- Equipment for breaking attacks. docs/content.md#fields has every field, and docs/items.md says when each passive
-- happens. All names and numbers are examples.

item {
  id = "bell_charm", name = "Bell Charm", cost = 1, hands = 0, charges = 1,
  first_break = 3,
  on_use = { draw_bonus(1) },
}
