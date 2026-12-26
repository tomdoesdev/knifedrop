-- Events are something to stop for. Only one that lets you catch your breath counts as a
-- gap between fights.

delve_card {
  id = "quiet_corner", name = "Quiet Corner", kind = "event",
  on_descend = { grow() },
  on_reach = { clear_strain { 2, 3, 4 }, heal { 6, 9, 12 }, catch_breath() },
}

-- "gamble" is something you can try when you get there, or walk past. One of its four marks
-- starts good, and everything it "likes" that it touches turns another. "likes" is "empty"
-- for an empty place, or a kind, a tag, or an ID.
delve_card {
  id = "coffin", name = "Sealed Coffin", kind = "event",
  gamble = { likes = "empty", on_well = { items { 2, 3, 3 } }, on_badly = { follow("ghoul") } },
}

-- "on_given" means you can leave a card with it. It's what happens to that card before you
-- get it back, as the next round starts.
delve_card { id = "prisoner", name = "Another Prisoner", kind = "event", on_given = { grow() } }
