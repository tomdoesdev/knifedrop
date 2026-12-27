delve_card {
  id = "quiet_corner", name = "Quiet Corner", kind = "event",
  on_descend = { grow() },
  on_reach = { clear_strain { 2, 3, 4 }, heal_lost(15), catch_breath() },
}
