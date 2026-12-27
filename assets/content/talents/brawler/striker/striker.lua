-- The Striker takes on one enemy at a time. Their attacks are how you win: break the slow
-- ones, Blind whoever's about to hit you, and keep hitting, because it makes you hard to hurt.
--
-- This is the keystone, and the cards that don't belong to anything more particular.
--
-- footwork.lua   getting tougher as you attack, Blinding, and moving past people
-- boxing.lua     Jabs, the chain that earns an Uppercut, and the majors about them
-- monk.lua       many small blows, Poison, and the majors about them

talent {
  id = "striker", name = "Striker",
  swaps = {
    brace = "pocket_sand", guard = "sidestep",
    headbutt = "dazing_headbutt",
  },
  loses = { "hunker", "feint", "roundhouse", "lunge", "punch" },
  cards = { "flurry_of_blows", "flurry_of_blows", "jab", "jab", "dazing_headbutt", "flurry_of_blows" },
  effects = { hard_to_hurt = 2, relentless = 2 },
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
  id = "dazing_headbutt", name = "Dazing Headbutt", cost = 2,
  description = "Deal {damage}.\nGain Protection {protection}.",
  on_use = { damage(3), gain("protection", 4, 1) },
}
