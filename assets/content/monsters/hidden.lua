-- Fights that could be anyone, until you see them. dungeons.lua says who it could be, for each level.
-- "on_past" is what you get for beating whoever that is.

delve_card { id = "fight", name = "Fight", kind = "monster", hidden = true }

delve_card {
  id = "elite", name = "Elite", kind = "monster", hidden = true, elite = true,
  on_past = { imbue_slot(1), offer_fragments(3) },
}
