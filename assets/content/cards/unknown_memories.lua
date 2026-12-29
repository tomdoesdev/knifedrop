-- Cards you can find in an unknown memory. They're somebody else's, so they don't belong to
-- any class. All names and numbers are examples.
--
-- "suits" is how likely you are to be offered one, and it's told about you. 2 is usual, and
-- more is for a card that would help with the deck you have. At least one of the cards
-- you're offered is always better suited to you than most. Put "suits" on any other card of
-- yours to have it turn up here too.

card {
  id = "steady_breath", name = "Steady Breath", cost = 0,
  description = "Recover {recover}. Gain Alacrity {alacrity} for 2 turns.",
  on_use = { recover(1), gain("alacrity", 1, 2) },
  suits = function(you) return 2 + you.strains end,
}

card {
  id = "quick_thinking", name = "Quick Thinking", cost = 1,
  description = "Draw {draw}.",
  on_use = { draw(2) },
  suits = function(you) if you.cards > 14 then return 4 end return 2 end,
}

card {
  id = "wild_swing", name = "Wild Swing", cost = 5,
  description = "Deal {damage}.",
  on_use = { damage(17) },
  suits = function(you) if you.attacks < 6 then return 5 end return 2 end,
}

card {
  id = "wide_kick", name = "Wide Kick", cost = 2,
  description = "Deal {damage} to the target and the enemies next to it.",
  on_use = { sweep(4) },
  suits = function(you) if you:count("roundhouse") == 0 then return 4 end return 2 end,
}

card {
  id = "shoulder_barge", name = "Shoulder Barge", cost = 2,
  description = "Deal {damage}. Push it back {push}.",
  critical = "Gain {block}.",
  on_use = { damage(4), push() },
  range = { 1, 2 }, in_range = { block(3) },
  suits = function() return 2 end,
}

card {
  id = "kick_dirt", name = "Kick Dirt", cost = 1,
  description = "Apply Vulnerability {vulnerability}.",
  on_use = { apply("vulnerability", 3, "hit") },
  suits = function(you) if you.attacks > 8 then return 4 end return 2 end,
}

card {
  id = "trip", name = "Trip", cost = 2,
  description = "Deal {damage}.\nStun the target.",
  on_use = { damage(2), apply("stunned") },
  suits = function() return 2 end,
}

card {
  id = "grit", name = "Grit", cost = 2,
  description = "Gain {block}.\nGain Protection {protection} for 2 turns.",
  on_use = { block(5), gain("protection", 3, 2) },
  suits = function(you) if you.health * 2 < you.max_health then return 6 end return 2 end,
}

card {
  id = "fury", name = "Fury", cost = 1,
  description = "Gain {fierce} Fierce",
  on_use = { gain("fierce", 3, 2) },
  suits = function() return 2 end,
}

card {
  id = "weave", name = "Weave", cost = 0,
  description = "Gain Protection {protection}.",
  on_use = { gain("protection", 4, 2) },
  suits = function() return 2 end,
}

card {
  id = "fake_out", name = "Fake Out", cost = 0,
  description = "Draw {bonus}. If it’s an attack, it costs {discount} less.",
  on_use = { set_up(1) },
  suits = function() return 2 end,
}

card {
  id = "breather", name = "Breather", cost = 0,
  description = "Recover {recover}. Gain Alacrity {alacrity} for 2 turns.\nEnd your turn.",
  on_use = { recover(4), gain("alacrity", 1, 2), end_turn() },
  suits = function() return 2 end,
}

card {
  id = "push_kick", name = "Push Kick", cost = 1,
  description = "Deal {damage}.\nPush it back {push}.",
  on_use = { damage(2), push() },
  suits = function() return 2 end,
}

card {
  id = "evoke_the_spirits", name = "Evoke The Spirits", cost = 2,
  description = "Call Bear, Hawk and Wolf. Wake every dormant spirit.",
  role = "neutral",
  on_use = { gain("bear"), gain("hawk"), gain("wolf") }, while_used = { effects = { waking = true } },
  suits = function() return 2 end,
  stars = {
    { on_use = { gain("bear", 2), gain("hawk", 2), gain("wolf", 2) } },
    { on_use = { gain("bear", 3), gain("hawk", 3), gain("wolf", 3) } },
  },
}
