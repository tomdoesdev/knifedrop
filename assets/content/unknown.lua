-- Cards you can find in an unknown memory. No talent gives you these. They're somebody
-- else's, so they don't belong to any tree. All names and numbers are examples.
--
-- "suits" is how likely you are to be offered one, and it's told about you. 2 is usual, and
-- more is for a card that would help with the deck you have. At least one of the cards
-- you're offered is always better suited to you than most. Put "suits" on any other card of
-- yours to have it turn up here too.

card {
  id = "steady_breath", name = "Steady Breath", description = "Recover {recover}. Gain Alacrity {alacrity} for 2 turns.", cost = 0, on_use = { recover(1), gain("alacrity", 1, 2) },
  suits = function(you) return 2 + you.strains end,
}
card {
  id = "quick_thinking", name = "Quick Thinking", description = "Draw {draw}.", cost = 1, on_use = { draw(2) },
  suits = function(you) if you.cards > 14 then return 4 end return 2 end,
}
card {
  id = "wild_swing", name = "Wild Swing", description = "Deal {damage}.", cost = 5, on_use = { damage(17) },
  suits = function(you) if you.attacks < 6 then return 5 end return 2 end,
}
card {
  id = "wide_kick", name = "Wide Kick", description = "Deal {damage} to target and neighbors.", cost = 3, on_use = { sweep(5) },
  suits = function(you) if you:count("roundhouse") == 0 then return 4 end return 2 end,
}
card {
  id = "shoulder_barge", name = "Shoulder Barge", description = "Deal {damage}. Push {push}.", critical = "Gain {block}.", cost = 2, on_use = { damage(5), push() }, range = { 1, 2 }, in_range = { block(3) },
  suits = function(you) if you:knows("grappler") or you:knows("pile_up") then return 5 end return 2 end,
}
card {
  id = "kick_dirt", name = "Kick Dirt", description = "Apply Vulnerability {vulnerability}.", cost = 1, on_use = { apply("vulnerability", 3, "hit") },
  suits = function(you) if you.attacks > 8 then return 4 end return 2 end,
}
card {
  id = "trip", name = "Trip", description = "Deal {damage}.\nStun target.", cost = 2, on_use = { damage(2), apply("stunned") },
  suits = function(you) if you:knows("heavy_hands") then return 5 end return 2 end,
}
card {
  id = "grit", name = "Grit", description = "Gain {block}.\nGain Protection {protection} for 2 turns.", cost = 2, on_use = { block(5), gain("protection", 1, 2) },
  suits = function(you) if you.health * 2 < you.max_health then return 6 end return 2 end,
}
