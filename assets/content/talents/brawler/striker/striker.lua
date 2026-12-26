-- The Striker takes on one enemy at a time. Their attacks are how you win: break the slow
-- ones, Blind whoever's about to hit you, and dodge the rest for as long as you've breath to.
--
-- This is the keystone, and the cards that don't belong to anything more particular.
--
-- footwork.lua   dodging, Blinding, and moving past people
-- boxing.lua     Jabs, the chain that earns an Uppercut, and the majors about them
-- monk.lua       many small blows, Poison, and the majors about them

talent {
  id = "striker", name = "Striker",
  swaps = {
    punch = "jab", brace = "pocket_sand", guard = "sidestep", feint = "fake_out",
    headbutt = "dazing_headbutt", roundhouse = "weave", lunge = "breather",
  },
  loses = { "hunker" },
  cards = { "flurry_of_blows", "flurry_of_blows", "push_kick" },
  effects = { fleet_footwork = true, relentless = 2 },
  -- Try both attacks, then spend your first major on one fighting style.
  majors = { "combination", "monk" },
  paths = {
    combination = { "keep_going", "never_still" },
    monk        = { "toe_to_toe", "wither" },

    keep_going  = { "untouchable", "whos_next" },
    never_still = { "untouchable", "knockout" },
    toe_to_toe  = { "knockout", "tireless" },
    wither      = { "knockout", "tireless" },
  },
}

-- Every blow counts for more towards breaking an attack.
effect {
  id = "relentless", name = "Relentless",
  text = "each of your hits counts as {n} more damage towards breaking an attack",
  before_break = function(game, me, blow) return blow.amount end, signs = { "+n break" },
}

card {
  id = "fake_out", name = "Fake Out", cost = 1,
  description = "Draw {bonus}. If it’s an attack, it costs {discount} less.",
  on_use = { set_up(1) },
}

card {
  id = "dazing_headbutt", name = "Dazing Headbutt", cost = 2,
  description = "Deal {damage}.\nStun the target.",
  on_use = { damage(3), apply("stunned") },
}

card {
  id = "push_kick", name = "Push Kick", cost = 1,
  description = "Deal {damage}.\nPush it back {push}.",
  on_use = { damage(2), push() },
}

card {
  id = "breather", name = "Breather", cost = 0,
  description = "Recover {recover}. Gain Alacrity {alacrity} for 2 turns.\nEnd your turn.",
  on_use = { recover(4), gain("alacrity", 1, 2), end_turn() },
}
