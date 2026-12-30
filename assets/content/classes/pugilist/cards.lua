-- The Pugilist's own cards. The first ones are in the deck you start with. Some are strong from the
-- start, so they have fewer stars or none.
-- You can be offered any of these after a fight. All names and numbers are examples.
--
-- A card's "range" is the first and last rank it's super effective in, and "in_range" is what
-- else it does to someone there. "stars" is what changes with the second star, and then the third.

card {
  id = "pocket_sand", class = "pugilist", name = "Pocket Sand", cost = "1-6",
  description = "Blind an enemy that attacks this turn.",
  on_use = { apply("blinded", 1, 1) },
  stars = {
    { cost = "free" },
    { description = "Blind every enemy that attacks this turn.", on_use = { apply_all("blinded", 1, 1) } },
  },
}

card {
  id = "sidestep", class = "pugilist", name = "Sidestep", cost = "1-6", keywords = { "movement" }, role = "defensive",
  description = "Swap the target with the front enemy even if Immobilized. Apply Immobilized.",
  on_use = { step_past("allow_immobilized"), apply("immobilized", { target = "selected" }) },
  stars = {
    { cost = "free" },
  },
}

card {
  id = "dazing_headbutt", class = "pugilist", name = "Dazing Headbutt", cost = "1-6", role = "defensive",
  description = "Only {only_ranks}. Push it back {push}. Apply Vulnerability {vulnerability} and Weaken {weaken}.",
  only_ranks = { 1, 2 },
  on_use = { push(), apply("vulnerability", 4, "attack", { target = "selected" }), apply("weaken", 4, { target = "selected" }) },
}

card {
  id = "flurry_of_blows", class = "pugilist", name = "Flurry of Blows", cost = "1-6", role = "offensive",
  description = "Deal {damage}.",
  on_use = { damage(5, 2) },
  stars = {
    { on_use = { damage(6, 2) } },
    { description = "Deal {damage}. Each hit gives you Fierce 1 this turn.",
      while_used = { text = "each hit gives you Fierce 1 this turn", on_blow = { gain("fierce", 1, 1) } }, on_use = { damage(6, 3) } },
  },
}

card {
  id = "jab", class = "pugilist", name = "Jab", cost = "1-6",
  description = "Deal {damage}. Gain Fierce {fierce}.",
  critical = "Draw {bonus}.",
  on_use = { damage(8), gain("fierce", 2, 1) },
  range = { 1, 2 }, in_range = { draw_bonus(1) },
  stars = {
    { on_use = { damage(8), gain("fierce", 4, 1) } },
    { description = "Deal {damage}. Gain Fierce {fierce}. This turn, repeat your next attack.",
      on_use = { damage(8), gain("fierce", 4, 1), gain("one_two") } },
  },
}

card {
  id = "punch", class = "pugilist", name = "Punch", cost = "1-6",
  description = "Deal {damage}.",
  critical = "Gain {block}.",
  on_use = { damage(6) },
  range = { 1, 2 }, in_range = { block(2) },
  stars = {
    { on_use = { damage(9) } },
    { description = "Deal {damage}. If this defeats an enemy, draw 1 and roll a die.",
      while_used = { text = "if this defeats an enemy, draw 1 and roll a die", on_kill = { draw(1), roll(1) } } },
  },
}

card {
  id = "guard", class = "pugilist", name = "Guard", cost = "1-6",
  description = "Gain {block}.",
  on_use = { block(7) },
  stars = {
    { on_use = { block(10) } },
    { description = "Gain {block}. Your next attack gets Fierce {fierce}.", on_use = { block(10), gain("fierce", 4, "attack") } },
  },
}

-- The third star of a Jab.
effect {
  id = "twice", name = "Twice",
  text = "your attack happens twice",
  before_repeat = 1,
  signs = { "twice" },
}
aura { id = "one_two", name = "One-two", lasts = 1, ends = "attack", effects = { twice = true } }

-- These are only rewards, for now.

card {
  id = "roundhouse", class = "pugilist", name = "Roundhouse", cost = "1-6",
  description = "Deal {damage} to the target and the enemies next to it.",
  on_use = { sweep(7) },
}

card {
  id = "headbutt", class = "pugilist", name = "Headbutt", cost = "1-6",
  description = "Deal {damage}. Delay the target's attack. Gain {block}.",
  on_use = { damage(3), delay(), block(3) },
}

card {
  id = "brace", class = "pugilist", name = "Brace", cost = "1-6",
  description = "Gain {block}.",
  on_use = { block(4) },
}

card {
  id = "hunker", class = "pugilist", name = "Hunker", cost = "1-6",
  description = "Gain {block}.",
  on_use = { block(11) },
}

card {
  id = "feint", class = "pugilist", name = "Feint", cost = "1-6",
  description = "Delay the target's attack by 1 turn.",
  on_use = { delay() },
}

card {
  id = "lunge", class = "pugilist", name = "Lunge", cost = "1-6",
  description = "Deal {damage}.",
  critical = "Apply Vulnerability {vulnerability}.",
  on_use = { damage(5) },
  range = { 3, 4 }, in_range = { apply("vulnerability", 3, "hit") },
}

card {
  id = "haymaker", class = "pugilist", name = "Haymaker", cost = "1-6",
  description = "Deal {damage} (true).",
  on_use = { damage(16, 1, "true") },
  on_play = { threat(1) },
  stars = {
    { on_use = { damage(23, 1, "true") } },
    { on_use = { damage(30, 1, "true") } },
  },
}

card {
  id = "hammer_fist", class = "pugilist", name = "Hammer fist", cost = "1-6",
  description = "Deal {damage}. Apply Vulnerability {vulnerability}.",
  critical = "Draw {draw}.",
  on_use = { damage(7), apply("vulnerability", 3, "hit") },
  range = { 1, 2 }, in_range = { draw(1) },
}

card {
  id = "throw", class = "pugilist", name = "Throw", cost = "1-6",
  description = "Deal {damage}. Push it back {push}.",
  critical = "Apply Vulnerability {vulnerability}.",
  on_use = { damage(4), push() },
  range = { 1, 2 }, in_range = { apply("vulnerability", 3, "hit") },
}

card {
  id = "shove", class = "pugilist", name = "Shove", cost = "1-6",
  description = "Deal {damage}. Push it back {push}. Gain {block}.",
  on_use = { damage(3), push(), block(3) },
}

card {
  id = "haul", class = "pugilist", name = "Haul", cost = "1-6",
  description = "Deal {damage}. Pull it to rank 1.",
  critical = "Apply Vulnerability {vulnerability}.",
  on_use = { damage(2), drag() },
  range = { 4, 6 }, in_range = { apply("vulnerability", 3, "hit") },
}
