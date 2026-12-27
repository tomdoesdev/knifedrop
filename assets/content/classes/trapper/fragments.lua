-- What a Trapper elite can teach you: bleed them, move them, and wait for the right moment.
--
-- A fragment only works while you use the card it's in. Leave out "fits" if it works on any card.
-- All names and numbers are examples.

fragment {
  id = "serrated", class = "trapper", name = "Serrated", fits = "attack",
  text = "each hit gives the enemy Bleeding 1",
  on_blow = { apply("bleeding", 1) },
}

fragment {
  id = "venom", class = "trapper", name = "Venom", fits = "attack",
  text = "each hit gives the enemy Poison 1",
  on_blow = { apply("poison", 1) },
}

fragment {
  id = "drive_back", class = "trapper", name = "Drive Back", fits = "attack",
  text = "push the target back. If it hits another enemy, both take 5 damage",
  on_attack = { push() }, on_collide = { damage(5) },
}

fragment {
  id = "weak_spot", class = "trapper", name = "Weak Spot", fits = "attack",
  text = "after this card, the target takes 4 more damage from the next hit",
  on_attack = { apply("vulnerability", 4, "hit") },
}

fragment {
  id = "patience", class = "trapper", name = "Patience", fits = "attack", keywords = { "retain" },
  text = "each hit does 1 more damage", signs = { "+1 damage" },
  before_attack = function() return 1 end,
}

fragment {
  id = "snare", class = "trapper", name = "Snare", fits = "attack",
  text = "when this card breaks an attack, draw 2 cards",
  on_break = { draw(2) },
}
