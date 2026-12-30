delve_card {
  id = "quiet_corner", name = "Quiet Corner", kind = "event", from_row = 3,
  on_descend = { grow() },
  on_reach = { heal_lost(15), catch_breath() },
  -- No departure health exists on a stack. Heal a share of maximum health instead.
  on_stack = { heal_part(15), catch_breath() },
}
