-- Fights that don't say who's there until you reach them. dungeons.lua says who it could be, for each level.
-- "on_past" is what you get for beating whoever that is.

delve_card { id = "fight", name = "Fight", kind = "monster", hidden = true, on_held = { grow() } }

delve_card {
  id = "elite", name = "Elite", kind = "monster", hidden = true, elite = true, from_row = 3,
  on_past = { imbue_slot(1), offer_fragments(3) },
}
