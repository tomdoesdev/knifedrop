-- Things that stand in the line. "on_turn" is what one does each turn, from an empty rank.

-- What each major leads to is the same, whichever you take.
local second = { "rooted", "grounded", "eye_of_the_storm" }
local third = { "endless_storm", "circle", "thunderhead" }

talent {
  id = "totem", name = "Totem", cards = { "totem", "totem" },
  majors = { "chain", "shifting_ground", "gathering_storm" },
  paths = {
    chain = second, shifting_ground = second, gathering_storm = second,
    rooted = third, grounded = third, eye_of_the_storm = third,
  },
}
card {
  id = "totem", name = "Totem", cost = 2,
  description = "Deal {damage} to both neighbors each turn.",
  on_turn = { damage(3) },
}

-- The majors about standing things.

talent {
  id = "shifting_ground", name = "Shifting ground",
  cards = { "totem" },
  effects = { shifting = true },
}
effect {
  id = "shifting", name = "Shifting",
  text = "you can use your quick action to move something you've put in the line",
  before_shift = function() return 5 end,
  signs = { "quick > step" },
}

-- What you left standing in a fight is on the board after it. "stands_for" says which card
-- it was. Only this talent puts one there.
talent { id = "rooted", name = "Rooted", cards = { "totem" }, effects = { rooted = true } }
effect {
  id = "rooted", name = "Rooted",
  text = "a surviving Totem lets you catch your breath and gives enemies 2 Vulnerability in the next fight",
  on_fight_end = { leave_standing() },
  signs = { "later > held" },
}

delve_card {
  id = "standing_totem", name = "Totem", kind = "event", stands_for = "totem",
  on_reach = { catch_breath() },
  beside = { monster = { apply("vulnerability", 2) } },
}

talent { id = "grounded", name = "Grounded", cards = { "totem" }, effects = { grounded = true } }
effect {
  id = "grounded", name = "Grounded",
  text = "enemies can't step into a rank where you've put something",
  before_trampled = { stop() },
  signs = { "them > no step" },
}

talent { id = "circle", name = "Circle", cards = { "totem" }, effects = { circle = true } }
effect {
  id = "circle", name = "Circle",
  text = "when one thing you've put in the line acts, they all do",
  on_act = { others_act() },
  signs = { "later > twice" },
}
