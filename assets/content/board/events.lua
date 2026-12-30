delve_card {
  id = "quiet_corner", name = "Quiet Corner", kind = "event", from_row = 3,
  on_descend = { grow() },
  on_reach = { heal_lost(15), catch_breath() },
}
