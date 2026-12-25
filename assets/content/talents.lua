-- What you can remember, and the cards it puts in your deck. "cards" are yours for the
-- rest of the run, and "effects" are what a talent does in every fight, like an aura
-- that never ends. A card's "range" is the first and last rank it's super effective in, and
-- "in_range" is what else it does to someone there. A "chain" is cards that earn you another when you play them in order.
-- docs/content.md explains them all. All names and numbers are examples.

-- Everyone has this from the start. It isn't in a tree.
talent {
  id = "bare_hands", name = "Bare hands",
  cards = { "punch", "punch", "punch", "roundhouse", "headbutt", "brace", "brace", "guard", "hunker", "feint", "lunge" },
}
card { id = "punch",      name = "Punch",      cost = 2, on_use = { damage(6) }, range = { 1, 2 }, in_range = { block(2) } }
card { id = "roundhouse", name = "Roundhouse", cost = 4, on_use = { sweep(7) } }
card { id = "headbutt",   name = "Headbutt",   cost = 1, on_use = { damage(3), delay(), block(3) } }
card { id = "brace",      name = "Brace",      cost = 1, on_use = { block(4) } }
card { id = "guard",      name = "Guard",      cost = 2, on_use = { block(7) } }
card { id = "hunker",     name = "Hunker",     cost = 3, on_use = { block(11) } }
card { id = "feint",      name = "Feint",      cost = 1, on_use = { delay() } }
card { id = "lunge",      name = "Lunge",      cost = 2, on_use = { damage(5) }, range = { 3, 4 }, in_range = { apply("off_balance") } }

-- The Brawler bends exertion: the more tired you are, the more dangerous you get.
--
-- A tree's "keystones" are who you could be, and you choose one as you start. Its "majors"
-- are the first it offers, and its "paths" are what each of those leads to. The "minors"
-- are for anyone in the tree.

tree {
  id = "brawler", name = "Brawler", text = "The more tired you are, the more dangerous you get",
  keystones = { "striker", "heavy_hands", "grappler" },
  minors = { "warmed_up", "grudge", "stubborn", "shake_it_off", "openings", "follow_through", "pile_up", "cover_up" },
}

-- The striker takes on one enemy at a time. Their attacks are how you win: break the slow
-- ones, slip whatever's about to land, and dodge the rest for as long as you've breath to.
talent {
  id = "striker", name = "Striker",
  swaps = { punch = "jab", brace = "slip", guard = "sidestep", feint = "fake_out", headbutt = "dazing_headbutt", roundhouse = "weave", lunge = "breather" },
  loses = { "hunker" },
  cards = { "flurry_of_blows", "flurry_of_blows", "push_kick" },
  effects = { fleet_footwork = true, relentless = 2 },
  majors = { "worked_up", "second_wind", "combination" },
  paths = {
    worked_up   = { "toe_to_toe", "never_still", "keep_going" },
    second_wind = { "toe_to_toe", "never_still", "pain_is_fuel" },
    combination = { "never_still", "keep_going", "pain_is_fuel" },

    toe_to_toe   = { "knockout", "tireless", "whos_next" },
    never_still  = { "knockout", "untouchable", "whos_next" },
    keep_going   = { "untouchable", "tireless", "whos_next" },
    pain_is_fuel = { "knockout", "tireless", "whos_next" },
  },
}
card { id = "jab",             name = "Jab",             cost = 2, on_use = { damage(4), draw_bonus(1) }, range = { 1, 2 }, in_range = { apply("off_balance") } }
card { id = "flurry_of_blows", name = "Flurry of Blows", cost = 1, on_use = { damage(1, 3) } }
card { id = "slip",            name = "Slip",            cost = 1, on_use = { apply("off_target") } }
card { id = "sidestep",        name = "Sidestep",        cost = 1, on_use = { step_past() } }
card { id = "fake_out",        name = "Fake Out",        cost = 1, on_use = { set_up(1) } }
card { id = "dazing_headbutt", name = "Dazing Headbutt", cost = 1, on_use = { damage(3), apply("dazed") } }
card { id = "push_kick",       name = "Push Kick",       cost = 1, on_use = { damage(2), push() }, range = { 1, 2 }, in_range = { block(3) } }
card { id = "weave",           name = "Weave",           cost = 1, on_use = { gain("weaving") } }
card { id = "breather",        name = "Breather",        cost = 0, on_use = { recover(4), end_turn() } }
card { id = "uppercut",        name = "Uppercut",        cost = 0, on_use = { damage(10) } }
chain { id = "one_two", name = "One-two", cards = { "jab", "flurry_of_blows" }, earns = "uppercut" }

talent { id = "combination", name = "Combination", effects = { combination = true } }
talent { id = "toe_to_toe",  name = "Toe to toe",  effects = { toe_to_toe = true } }
talent { id = "never_still", name = "Never still", effects = { never_still = true } }
talent { id = "keep_going",  name = "Keep going",  effects = { keep_going = true } }
talent { id = "knockout",    name = "Knockout",    effects = { knockout = true } }
talent { id = "untouchable", name = "Untouchable", effects = { untouchable = true } }
talent { id = "whos_next",   name = "Who's next?", effects = { whos_next = 4 } }

-- These two don't have a rule of their own yet, only cards.

talent {
  id = "heavy_hands", name = "Heavy hands", cards = { "haymaker", "haymaker", "hammer_fist" },
  majors = { "worked_up", "second_wind", "patience" },
  paths = {
    worked_up = { "bad_habits", "all_in", "pain_is_fuel" }, second_wind = { "bad_habits", "all_in", "pain_is_fuel" }, patience = { "bad_habits", "all_in", "pain_is_fuel" },
    bad_habits = { "tireless", "avalanche", "titan" }, all_in = { "tireless", "avalanche", "titan" }, pain_is_fuel = { "tireless", "avalanche", "titan" },
  },
}
card { id = "haymaker",    name = "Haymaker",    cost = 4, loud = true, on_use = { damage(13) }, range = { 1, 2 }, in_range = { apply("off_balance") } }
card { id = "hammer_fist", name = "Hammer fist", cost = 3, on_use = { damage(7), apply("off_balance") }, range = { 1, 2 }, in_range = { draw(1) } }

talent {
  id = "grappler", name = "Grappler", cards = { "throw", "throw", "shove", "haul" },
  majors = { "worked_up", "second_wind", "patience" },
  paths = {
    worked_up = { "bad_habits", "all_in", "pain_is_fuel" }, second_wind = { "bad_habits", "all_in", "pain_is_fuel" }, patience = { "bad_habits", "all_in", "pain_is_fuel" },
    bad_habits = { "tireless", "avalanche", "titan" }, all_in = { "tireless", "avalanche", "titan" }, pain_is_fuel = { "tireless", "avalanche", "titan" },
  },
}
card { id = "throw", name = "Throw", cost = 2, on_use = { damage(4), push() }, range = { 1, 2 }, in_range = { apply("off_balance") } }
card { id = "shove", name = "Shove", cost = 2, on_use = { damage(3), push(), block(3) } }
card { id = "haul",  name = "Haul",  cost = 1, on_use = { damage(2), drag() }, range = { 4, 6 }, in_range = { apply("off_balance") } }

-- More majors that any of them can lead to.

talent { id = "worked_up",   name = "Worked up",   effects = { worked_up = 1 } }
talent { id = "second_wind", name = "Second wind", effects = { second_wind = 4 } }
talent { id = "patience",    name = "Patience",    effects = { patient = 2 } }

talent { id = "bad_habits",   name = "Bad habits",   effects = { bad_habits = 7 } }
talent { id = "all_in",       name = "All in",       effects = { all_in = true } }
talent { id = "pain_is_fuel", name = "Pain is fuel", effects = { fuelled = 2 } }

talent { id = "tireless",  name = "Tireless",  effects = { tireless = true } }
talent { id = "avalanche", name = "Avalanche", effects = { avalanche = 1 } }
talent { id = "titan",     name = "Titan",     effects = { titan = 5 } }

-- The Brawler's minors.

talent { id = "warmed_up",      name = "Warmed up",      effects = { warmed_up = 4 } }
talent { id = "grudge",         name = "Grudge",         effects = { grudge = true } }
talent { id = "stubborn",       name = "Stubborn",       effects = { stubborn = true } }
talent { id = "shake_it_off",   name = "Shake it off",   effects = { shake_off = true } }
talent { id = "openings",       name = "Openings",       effects = { openings = true } }
talent { id = "follow_through", name = "Follow through", effects = { follow_through = true } }
talent { id = "pile_up",        name = "Pile-up",        effects = { pile_up = 3 } }
talent { id = "cover_up",       name = "Cover up",       effects = { cover_up = 6 } }

-- The Shaman bends where everyone stands: you claim the ground, then put them on it.
-- "on_strike" lands on a rank next turn, and "on_turn" is for something that stands in an empty one. Each major
-- brings another card to use it with, whoever you are. None of these has a rule of its own
-- yet, and there are no minors.

tree {
  id = "shaman", name = "Shaman", text = "You claim the ground, then put them on it",
  keystones = { "lightning", "totem", "rain" },
}

talent {
  id = "lightning", name = "Lightning", cards = { "lightning", "lightning", "lightning" },
  majors = { "chain", "shifting_ground", "gathering_storm" },
  paths = {
    chain = { "rooted", "grounded", "eye_of_the_storm" }, shifting_ground = { "rooted", "grounded", "eye_of_the_storm" }, gathering_storm = { "rooted", "grounded", "eye_of_the_storm" },
    rooted = { "endless_storm", "circle", "thunderhead" }, grounded = { "endless_storm", "circle", "thunderhead" }, eye_of_the_storm = { "endless_storm", "circle", "thunderhead" },
  },
}
card { id = "lightning", name = "Lightning", cost = 2, on_strike = { damage(10) } }

talent {
  id = "totem", name = "Totem", cards = { "totem", "totem" },
  majors = { "chain", "shifting_ground", "gathering_storm" },
  paths = {
    chain = { "rooted", "grounded", "eye_of_the_storm" }, shifting_ground = { "rooted", "grounded", "eye_of_the_storm" }, gathering_storm = { "rooted", "grounded", "eye_of_the_storm" },
    rooted = { "endless_storm", "circle", "thunderhead" }, grounded = { "endless_storm", "circle", "thunderhead" }, eye_of_the_storm = { "endless_storm", "circle", "thunderhead" },
  },
}
card { id = "totem", name = "Totem", cost = 2, on_turn = { damage(3) } }

talent {
  id = "rain", name = "Rain", cards = { "rain", "rain" },
  majors = { "chain", "shifting_ground", "gathering_storm" },
  paths = {
    chain = { "rooted", "grounded", "eye_of_the_storm" }, shifting_ground = { "rooted", "grounded", "eye_of_the_storm" }, gathering_storm = { "rooted", "grounded", "eye_of_the_storm" },
    rooted = { "endless_storm", "circle", "thunderhead" }, grounded = { "endless_storm", "circle", "thunderhead" }, eye_of_the_storm = { "endless_storm", "circle", "thunderhead" },
  },
}
card { id = "rain", name = "Rain", cost = 1, on_use = { heal(3), apply_all("drenched") } }

talent { id = "chain",           name = "Chain",           effects = { chaining = 50 } }
talent { id = "shifting_ground", name = "Shifting ground", cards = { "totem" }, effects = { shifting = true } }
talent { id = "gathering_storm", name = "Gathering storm", cards = { "lightning" }, effects = { gathering = 3 } }

talent { id = "rooted",           name = "Rooted",           cards = { "totem" }, effects = { rooted = true } }
talent { id = "grounded",         name = "Grounded",         cards = { "totem" }, effects = { grounded = true } }
talent { id = "eye_of_the_storm", name = "Eye of the storm", cards = { "lightning" }, effects = { eye_of_storm = 5 } }

talent { id = "endless_storm", name = "Endless storm", cards = { "lightning" }, effects = { endless = true } }
talent { id = "circle",        name = "Circle",        cards = { "totem" }, effects = { circle = true } }
talent { id = "thunderhead",   name = "Thunderhead",   cards = { "lightning" }, effects = { thunderhead = true } }
