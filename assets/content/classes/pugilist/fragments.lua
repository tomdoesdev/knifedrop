-- What a Pugilist elite can teach you: hit harder, hit faster, and stay on your feet.
--
-- A fragment only works while you use the card it's in. Leave out "fits" if it works on any card.
-- All names and numbers are examples.

fragment {
  id = "loaded_fist", class = "pugilist", name = "Loaded Fist", fits = "attack",
  text = "each hit does 2 more damage", signs = { "+2 damage" },
  before_attack = 2,
}

fragment {
  id = "light_feet", class = "pugilist", name = "Light Feet",
  text = "this card takes a die that shows 1 less, or 1 less charge", signs = { "-1 die" },
  before_cost = 1,
}

fragment {
  id = "high_guard", class = "pugilist", name = "High Guard",
  text = "when you play this card, gain 4 block",
  on_play = { block(4) },
}

fragment {
  id = "follow_through", class = "pugilist", name = "Follow-Through", fits = "attack",
  text = "when this card defeats an enemy, up to 12 leftover damage hits the next enemy behind it",
  on_kill = { spill(12) },
}

fragment {
  id = "counterpunch", class = "pugilist", name = "Counterpunch", fits = "attack",
  text = "when this card breaks an attack, the enemy takes the damage it would have done to you",
  on_break = { damage(size) },
}

fragment {
  id = "combination", class = "pugilist", name = "Combination", fits = "attack",
  text = "when you play this card, draw 1 card",
  on_play = { draw(1) },
}
