-- Strikes. "on_strike" lands on a rank next turn.

-- What each major leads to is the same, whichever you take.
local second = { "rooted", "grounded", "eye_of_the_storm" }
local third = { "endless_storm", "circle", "thunderhead" }

talent {
  id = "lightning", name = "Lightning", cards = { "lightning", "lightning", "lightning" },
  majors = { "chain", "shifting_ground", "gathering_storm" },
  paths = {
    chain = second, shifting_ground = second, gathering_storm = second,
    rooted = third, grounded = third, eye_of_the_storm = third,
  },
}
card {
  id = "lightning", name = "Lightning", cost = 2,
  description = "Deal {damage} to a rank {timing}.",
  on_strike = { damage(10) },
}

-- The majors about strikes, and about lightning spreading.

talent { id = "chain", name = "Chain", effects = { chaining = 50 } }
effect {
  id = "chaining", name = "Chaining",
  text = "{n}% of the damage you do to an enemy also hits the enemies next to it",
  on_hit = { damage_beside(n) },
}

talent {
  id = "gathering_storm", name = "Gathering storm",
  cards = { "lightning" },
  effects = { gathering = 3 },
}
effect {
  id = "gathering", name = "Gathering",
  text = "each Lightning that lands makes your later Lightning do {n} more damage",
  on_strike = { gain("charged", n) },
}
effect {
  id = "charge", name = "Charge",
  text = "Lightning does {n} more damage",
  before_strike = function(game, me, strike) return strike.amount end, signs = { "later > +n damage" },
}
aura { id = "charged", name = "Charged", max_stacks = 30, effects = { charge = 1 } }

talent {
  id = "eye_of_the_storm", name = "Eye of the storm",
  cards = { "lightning" },
  effects = { eye_of_storm = 5 },
}
effect {
  id = "eye_of_storm", name = "Eye of the storm",
  text = "you can use Lightning on yourself to recover up to {n} exertion",
  before_absorb = function(game, me, strike) return strike.amount end,
  signs = { "later > n breath" },
}

talent {
  id = "endless_storm", name = "Endless storm",
  cards = { "lightning" },
  effects = { endless = true },
}
effect {
  id = "endless", name = "Endless",
  text = "Totems and Lightning you have placed stay for the next fight",
  on_fight_end = { keep_line() },
  signs = { "death > held" },
}

talent {
  id = "thunderhead", name = "Thunderhead",
  cards = { "lightning" },
  effects = { thunderhead = true },
}
effect {
  id = "thunderhead", name = "Thunderhead",
  text = "Lightning lands at once",
  before_waiting = { stop() },
  signs = { "no later" },
}
