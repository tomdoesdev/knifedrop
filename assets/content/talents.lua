-- What you can remember, and the cards it puts in your deck. "cards" are yours for the
-- rest of the run, and "effects" are what a talent does in every fight, like an aura
-- that never ends. A "chain" is cards that earn you another when you play them in order.
-- docs/content.md explains them all. All names and numbers are examples.

-- Everyone has this from the start. It isn't in a tree.
talent {
  id = "bare_hands", name = "Bare hands",
  cards = { "punch", "punch", "punch", "roundhouse", "headbutt", "brace", "brace", "guard", "hunker", "feint", "lunge" },
}
card { id = "punch",      name = "Punch",      cost = 2, damage = 6 }
card { id = "roundhouse", name = "Roundhouse", cost = 4, damage = 7, sweeps = true }
card { id = "headbutt",   name = "Headbutt",   cost = 1, damage = 3, block = 3, delay = true }
card { id = "brace",      name = "Brace",      cost = 1, block = 4 }
card { id = "guard",      name = "Guard",      cost = 2, block = 7 }
card { id = "hunker",     name = "Hunker",     cost = 3, block = 11 }
card { id = "feint",      name = "Feint",      cost = 1, delay = true }
card { id = "lunge",      name = "Lunge",      cost = 2, damage = 5, long_reach = true }

-- The Brawler bends exertion: the more tired you are, the more dangerous you get.

tree {
  id = "brawler", name = "Brawler", text = "The more tired you are, the more dangerous you get",
  steps = {
    { "heavy_hands", "flurry", "grappler" },
    { "worked_up", "second_wind", "patience" },
    { "bad_habits", "all_in", "pain_is_fuel" },
    { "tireless", "avalanche", "titan" },
  },
}

talent { id = "heavy_hands", name = "Heavy hands", cards = { "haymaker", "haymaker", "hammer_fist" } }
card { id = "haymaker",    name = "Haymaker",    cost = 4, damage = 13, loud = true }
card { id = "hammer_fist", name = "Hammer fist", cost = 3, damage = 7, aura = "off_balance" }

talent { id = "flurry", name = "Flurry", cards = { "one", "one", "one_two", "one_two" } }
card { id = "one",           name = "One",           cost = 1, damage = 4 }
card { id = "one_two",       name = "One-two",       cost = 1, damage = 3, draw = 1 }
card { id = "one_two_three", name = "One-two-three", cost = 0, damage = 8, long_reach = true } -- so it's always free
chain { id = "flurry", name = "Flurry", cards = { "one", "one_two" }, earns = "one_two_three" }

talent { id = "grappler", name = "Grappler", cards = { "throw", "throw", "shove", "haul" } }
card { id = "throw", name = "Throw", cost = 2, damage = 4, push = true }
card { id = "shove", name = "Shove", cost = 2, damage = 3, push = true, block = 3 }
card { id = "haul",  name = "Haul",  cost = 1, damage = 2, drag = true, long_reach = true }

talent { id = "worked_up",   name = "Worked up",   effects = { worked_up = 1 } }
talent { id = "second_wind", name = "Second wind", effects = { second_wind = 4 } }
talent { id = "patience",    name = "Patience",    effects = { patient = 2 } }

talent { id = "bad_habits",   name = "Bad habits",   effects = { bad_habits = 7 } }
talent { id = "all_in",       name = "All in",       effects = { all_in = true } }
talent { id = "pain_is_fuel", name = "Pain is fuel", effects = { fuelled = 2 } }

talent { id = "tireless",  name = "Tireless",  effects = { tireless = true } }
talent { id = "avalanche", name = "Avalanche", effects = { avalanche = 1 } }
talent { id = "titan",     name = "Titan",     effects = { titan = 5 } }

-- The Shaman bends where everyone stands: you claim the ground, then put them on it.
-- "strikes" lands on a rank next turn, and "stands" stays in an empty one. After the
-- first step, each talent brings another card to use it with, whatever you chose first.

tree {
  id = "shaman", name = "Shaman", text = "You claim the ground, then put them on it",
  steps = {
    { "lightning", "totem", "rain" },
    { "chain", "shifting_ground", "gathering_storm" },
    { "rooted", "grounded", "eye_of_the_storm" },
    { "endless_storm", "circle", "thunderhead" },
  },
}

talent { id = "lightning", name = "Lightning", cards = { "lightning", "lightning", "lightning" } }
card { id = "lightning", name = "Lightning", cost = 2, strikes = { damage = 10 } }

talent { id = "totem", name = "Totem", cards = { "totem", "totem" } }
card { id = "totem", name = "Totem", cost = 2, stands = { damage = 3 } }

talent { id = "rain", name = "Rain", cards = { "rain", "rain" } }
card { id = "rain", name = "Rain", cost = 1, heal = 3, aura = "drenched", everyone = true }

talent { id = "chain",           name = "Chain",           effects = { chaining = 50 } }
talent { id = "shifting_ground", name = "Shifting ground", cards = { "totem" }, effects = { shifting = true } }
talent { id = "gathering_storm", name = "Gathering storm", cards = { "lightning" }, effects = { gathering = 3 } }

talent { id = "rooted",           name = "Rooted",           cards = { "totem" }, effects = { rooted = true } }
talent { id = "grounded",         name = "Grounded",         cards = { "totem" }, effects = { grounded = true } }
talent { id = "eye_of_the_storm", name = "Eye of the storm", cards = { "lightning" }, effects = { eye_of_storm = 5 } }

talent { id = "endless_storm", name = "Endless storm", cards = { "lightning" }, effects = { endless = true } }
talent { id = "circle",        name = "Circle",        cards = { "totem" }, effects = { circle = true } }
talent { id = "thunderhead",   name = "Thunderhead",   cards = { "lightning" }, effects = { thunderhead = true } }
