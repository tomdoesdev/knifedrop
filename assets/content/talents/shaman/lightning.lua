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
  description = "Strike a spot for {damage} {timing}.",
  on_strike = { damage(10) },
}

-- The majors about strikes, and about lightning spreading.

talent { id = "chain", name = "Chain", effects = { chaining = 50 } }
effect {
  id = "chaining", name = "Chaining",
  text = "{n}% of what you do to one enemy reaches the ones beside them",
  on_hit = { damage_beside(n) },
}

talent {
  id = "gathering_storm", name = "Gathering storm",
  cards = { "lightning" },
  effects = { gathering = 3 },
}
effect {
  id = "gathering", name = "Gathering",
  text = "each strike that lands makes later ones do {n} more damage",
  on_strike = { gain("charged", n) },
}
effect {
  id = "charge", name = "Charge",
  text = "strikes do {n} more damage",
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
  text = "you can take in a strike yourself, to lower your exertion by up to {n}",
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
  text = "what's still in the line after a fight is there in the next one",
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
  text = "strikes land straight away",
  before_waiting = { stop() },
  signs = { "no later" },
}
